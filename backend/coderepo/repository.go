// Package coderepo owns one operator-selected local Git repository and the code
// index over it. The STDIO MCP server and the desktop app both use it.
package coderepo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"oramcp/backend/codeintel"
	"oramcp/backend/repocheck"
)

// Repository is a pinned Git worktree root. Every read stays inside it.
type Repository struct {
	path  string
	root  *os.Root
	index *codeintel.RepositoryIndex
	files *codeFS
	scan  chan struct{} // Serializes reading ignore rules with the walk.

	mu   sync.Mutex
	last Snapshot // Newest successful refresh.
}

// Open validates and pins an absolute Git worktree root.
func Open(ctx context.Context, path string) (*Repository, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("code root must be an absolute Git repository path")
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, fmt.Errorf("resolve code root: %w", err)
	}
	home, _ := os.UserHomeDir()
	home, _ = filepath.EvalSymlinks(home)
	if canonical == filepath.Dir(canonical) || (home != "" && strings.EqualFold(canonical, home)) {
		return nil, fmt.Errorf("code root must not be a home or filesystem root")
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, fmt.Errorf("open code root: %w", err)
	}
	marker, err := root.Lstat(".git")
	if err != nil || (!marker.IsDir() && !marker.Mode().IsRegular()) {
		root.Close()
		return nil, fmt.Errorf("code root must be the root of a Git repository or worktree")
	}
	// A marker alone is not a Git repository. Use the existing local
	// no-fetch Git resolution, then require an exact match (not an ancestor).
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	repo, err := repocheck.OpenRepository(ctx, canonical)
	if err != nil {
		root.Close()
		return nil, fmt.Errorf("validate code root (local Git required): %w", err)
	}
	if repo.Root != canonical && !(runtime.GOOS == "windows" && strings.EqualFold(repo.Root, canonical)) {
		root.Close()
		return nil, fmt.Errorf("code root must match the Git worktree root")
	}
	pinned, pinErr := root.Stat(".")
	current, pathErr := os.Stat(canonical)
	if pinErr != nil || pathErr != nil || !os.SameFile(pinned, current) {
		root.Close()
		return nil, fmt.Errorf("code root changed during validation")
	}
	files := &codeFS{FS: root.FS(), repo: repo}
	return &Repository{
		path: canonical, root: root, files: files,
		index: codeintel.NewRepositoryIndex(files), scan: make(chan struct{}, 1),
	}, nil
}

// Path is the canonical root that was selected.
func (r *Repository) Path() string { return r.path }

// Refresh scans the worktree under the current ignore rules.
func (r *Repository) Refresh(ctx context.Context) (*codeintel.Index, error) {
	select {
	case r.scan <- struct{}{}:
		defer func() { <-r.scan }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	started := time.Now()
	if err := r.files.reload(ctx); err != nil {
		return nil, fmt.Errorf("read ignore rules: %w", err)
	}
	index, err := r.index.Refresh(ctx)
	if err == nil {
		r.mu.Lock()
		r.last = Snapshot{Index: index, RefreshedAt: time.Now(), Duration: time.Since(started)}
		r.mu.Unlock()
	}
	return index, err
}

// Snapshot is one successful refresh.
type Snapshot struct {
	Index       *codeintel.Index
	RefreshedAt time.Time
	Duration    time.Duration
	Stale       bool // A newer refresh failed; this is the last valid one.
}

// Snapshot refreshes, and falls back to the last successful refresh marked as
// stale. It fails when there is none, or when ctx ends.
func (r *Repository) Snapshot(ctx context.Context) (Snapshot, error) {
	_, err := r.Refresh(ctx)
	if ctx.Err() != nil {
		return Snapshot{}, ctx.Err()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.last
	if err != nil {
		if out.Index == nil {
			return Snapshot{}, err
		}
		out.Stale = true
	}
	return out, nil
}

// Source returns a declaration's current lines, only while its file still
// matches the content of the snapshot.
func (r *Repository) Source(index *codeintel.Index, symbol codeintel.Symbol, max int) (string, bool, bool) {
	return index.Source(r.root.FS(), symbol, max)
}

// Close releases the root. Later reads fail.
func (r *Repository) Close() error { return r.root.Close() }
