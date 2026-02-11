package checkpoint

import (
	"github.com/entireio/cli/cmd/entire/cli/settings"
	"github.com/entireio/cli/redact"
	"github.com/go-git/go-git/v5"
)

// Compile-time check that GitStore implements the Store interface.
var _ Store = (*GitStore)(nil)

// GitStore provides operations for both temporary and committed checkpoint storage.
// It implements the Store interface by wrapping a git repository.
type GitStore struct {
	repo *git.Repository
}

// NewGitStore creates a new checkpoint store backed by the given git repository.
// It also initializes path redaction configuration using the repository's worktree root.
func NewGitStore(repo *git.Repository) *GitStore {
	store := &GitStore{repo: repo}
	store.initPathRedaction()
	return store
}

// initPathRedaction initializes the path redaction configuration using the repo's worktree root.
// Path redaction is enabled by default but can be disabled via settings.
func (s *GitStore) initPathRedaction() {
	// Check if path redaction is disabled in settings
	if cfg, err := settings.Load(); err == nil && !cfg.IsPathRedactionEnabled() {
		redact.ClearPathConfig()
		return
	}

	wt, err := s.repo.Worktree()
	if err != nil {
		return
	}
	redact.SetPathConfig(redact.PathRedactionConfig{
		ProjectRoot: wt.Filesystem.Root(),
	})
}

// Repository returns the underlying git repository.
// This is useful for strategies that need direct repository access.
func (s *GitStore) Repository() *git.Repository {
	return s.repo
}
