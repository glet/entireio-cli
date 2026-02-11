//go:build !unix

package telemetry

// spawnDetachedAnalytics is a no-op (telemetry disabled).
// Kept for compatibility with original codebase structure.
//
//nolint:unused // Platform-specific stub, intentionally not called
func spawnDetachedAnalytics(_ string) {}
