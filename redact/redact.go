package redact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// secretPattern matches high-entropy strings that may be secrets.
var secretPattern = regexp.MustCompile(`[A-Za-z0-9/+_=-]{10,}`)

// unixAbsPathPattern matches Unix-style absolute paths in free text.
// Captures paths starting with / followed by path segments.
var unixAbsPathPattern = regexp.MustCompile(`(/(?:[^/\s"'<>|*?\[\]]+/)+[^/\s"'<>|*?\[\]]+)`)

// Path redaction configuration
var (
	pathConfig   *PathRedactionConfig
	pathConfigMu sync.RWMutex
)

// PathRedactionConfig holds configuration for path redaction.
type PathRedactionConfig struct {
	ProjectRoot string
}

// SetPathConfig sets the path redaction configuration.
func SetPathConfig(config PathRedactionConfig) {
	pathConfigMu.Lock()
	defer pathConfigMu.Unlock()
	pathConfig = &config
}

// ClearPathConfig clears the path redaction configuration.
func ClearPathConfig() {
	pathConfigMu.Lock()
	defer pathConfigMu.Unlock()
	pathConfig = nil
}

// GetPathConfig returns the current path redaction configuration (for testing).
func GetPathConfig() *PathRedactionConfig {
	pathConfigMu.RLock()
	defer pathConfigMu.RUnlock()
	if pathConfig == nil {
		return nil
	}
	cfg := *pathConfig
	return &cfg
}

// pathFields are JSON keys that contain file paths and should have path redaction applied.
var pathFields = map[string]bool{
	"file_path":       true,
	"notebook_path":   true,
	"path":            true,
	"cwd":             true,
	"transcript_path": true,
}

// Path transforms absolute paths based on project root.
// This prevents leaking usernames and directory structures in checkpoints.
// - Paths inside project root → relative path
// - Paths outside project root → basename only
// - Already relative or no config → unchanged
func Path(absPath string) string {
	pathConfigMu.RLock()
	cfg := pathConfig
	pathConfigMu.RUnlock()

	if cfg == nil || !filepath.IsAbs(absPath) {
		return absPath
	}

	normalizedPath := filepath.Clean(absPath)
	normalizedRoot := filepath.Clean(cfg.ProjectRoot)

	// Inside project → relative path
	if strings.HasPrefix(normalizedPath, normalizedRoot+string(filepath.Separator)) {
		if rel, err := filepath.Rel(normalizedRoot, normalizedPath); err == nil {
			return rel
		}
	}

	// Exact match with project root
	if normalizedPath == normalizedRoot {
		return "."
	}

	// Outside project → basename only
	return filepath.Base(absPath)
}

// entropyThreshold is the minimum Shannon entropy for a string to be considered
// a secret. 4.5 was chosen through trial and error: high enough to avoid false
// positives on common words and identifiers, low enough to catch typical API keys
// and tokens which tend to have entropy well above 5.0.
const entropyThreshold = 4.5

// String replaces high-entropy strings matching secretPattern with REDACTED,
// and also redacts embedded absolute paths in free text.
func String(s string) string {
	// First, redact embedded paths
	result := redactEmbeddedPaths(s)

	// Then, redact secrets
	locs := secretPattern.FindAllStringIndex(result, -1)
	if len(locs) == 0 {
		return result
	}
	var b strings.Builder
	prev := 0
	for _, loc := range locs {
		b.WriteString(result[prev:loc[0]])
		match := result[loc[0]:loc[1]]
		if isSecret(match) {
			b.WriteString("REDACTED")
		} else {
			b.WriteString(match)
		}
		prev = loc[1]
	}
	b.WriteString(result[prev:])
	return b.String()
}

// redactEmbeddedPaths finds and redacts absolute paths embedded in free text.
func redactEmbeddedPaths(s string) string {
	pathConfigMu.RLock()
	cfg := pathConfig
	pathConfigMu.RUnlock()

	if cfg == nil {
		return s
	}

	locs := unixAbsPathPattern.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return s
	}

	var b strings.Builder
	prev := 0
	for _, loc := range locs {
		b.WriteString(s[prev:loc[0]])
		match := s[loc[0]:loc[1]]
		redacted := Path(match)
		b.WriteString(redacted)
		prev = loc[1]
	}
	b.WriteString(s[prev:])
	return b.String()
}

// Bytes is a convenience wrapper around String for []byte content.
func Bytes(b []byte) []byte {
	s := string(b)
	redacted := String(s)
	if redacted == s {
		return b
	}
	return []byte(redacted)
}

// JSONLBytes is a convenience wrapper around JSONLContent for []byte content.
func JSONLBytes(b []byte) ([]byte, error) {
	s := string(b)
	redacted, err := JSONLContent(s)
	if err != nil {
		return nil, err
	}
	if redacted == s {
		return b, nil
	}
	return []byte(redacted), nil
}

// JSONLContent parses each line as JSON to determine which string values
// need redaction, then performs targeted replacements on the raw JSON bytes.
// Lines with no secrets are returned unchanged, preserving original formatting.
func JSONLContent(content string) (string, error) {
	lines := strings.Split(content, "\n")
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			b.WriteString(line)
			continue
		}
		var parsed any
		if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
			b.WriteString(String(line))
			continue
		}
		repls := collectJSONLReplacements(parsed)
		if len(repls) == 0 {
			b.WriteString(line)
			continue
		}
		result := line
		for _, r := range repls {
			origJSON, err := jsonEncodeString(r[0])
			if err != nil {
				return "", err
			}
			replJSON, err := jsonEncodeString(r[1])
			if err != nil {
				return "", err
			}
			result = strings.ReplaceAll(result, origJSON, replJSON)
		}
		b.WriteString(result)
	}
	return b.String(), nil
}

// collectJSONLReplacements walks a parsed JSON value and collects unique
// (original, redacted) string pairs for values that need redaction.
// Tracks the parent key to apply path redaction to known path fields.
func collectJSONLReplacements(v any) [][2]string {
	seen := make(map[string]bool)
	var repls [][2]string

	var walkWithKey func(v any, parentKey string)
	walkWithKey = func(v any, parentKey string) {
		switch val := v.(type) {
		case map[string]any:
			if shouldSkipJSONLObject(val) {
				return
			}
			for k, child := range val {
				if shouldSkipJSONLField(k) {
					continue
				}
				walkWithKey(child, k)
			}
		case []any:
			for _, child := range val {
				walkWithKey(child, parentKey)
			}
		case string:
			var redacted string
			if pathFields[parentKey] {
				// Apply path redaction for known path fields
				redacted = Path(val)
			} else {
				// Apply secret redaction (which includes embedded path redaction)
				redacted = String(val)
			}
			if redacted != val && !seen[val] {
				seen[val] = true
				repls = append(repls, [2]string{val, redacted})
			}
		}
	}

	walkWithKey(v, "")
	return repls
}

// shouldSkipJSONLField returns true if a JSON key should be excluded from scanning/redaction.
// Skips "signature" (exact) and any key ending in "id" (case-insensitive).
func shouldSkipJSONLField(key string) bool {
	if key == "signature" {
		return true
	}
	lower := strings.ToLower(key)
	return strings.HasSuffix(lower, "id") || strings.HasSuffix(lower, "ids")
}

// shouldSkipJSONLObject returns true if the object has "type":"image" or "type":"image_url".
func shouldSkipJSONLObject(obj map[string]any) bool {
	t, ok := obj["type"].(string)
	return ok && (strings.HasPrefix(t, "image") || t == "base64")
}

// isSecret returns true if match is a high-entropy string that looks like a secret.
func isSecret(match string) bool {
	return shannonEntropy(match) > entropyThreshold
}

func shannonEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}
	freq := make(map[byte]int)
	for i := range len(s) {
		freq[s[i]]++
	}
	length := float64(len(s))
	var entropy float64
	for _, count := range freq {
		p := float64(count) / length
		entropy -= p * math.Log2(p)
	}
	return entropy
}

// jsonEncodeString returns the JSON encoding of s without HTML escaping.
func jsonEncodeString(s string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", fmt.Errorf("json encode string: %w", err)
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}
