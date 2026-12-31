package mcp

import (
	"context"
	"io/fs"
	"path"
	"slices"
	"sync/atomic"

	"oramcp/backend/repocheck"
)

// codeFS hides what Git ignores, such as build output, from the code index.
// Tracked files stay visible even when an ignore rule matches them.
type codeFS struct {
	fs.FS
	repo    repocheck.Repository
	ignored atomic.Pointer[map[string]bool]
}

// reload reads the current ignore rules. If Git fails, nothing is hidden.
func (c *codeFS) reload(ctx context.Context) {
	ignored, err := c.repo.Ignored(ctx)
	if err != nil {
		ignored = nil
	}
	c.ignored.Store(&ignored)
}

func (c *codeFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(c.FS, name)
	ignored := c.ignored.Load()
	if ignored == nil {
		return entries, err
	}
	return slices.DeleteFunc(entries, func(entry fs.DirEntry) bool {
		return (*ignored)[path.Join(name, entry.Name())]
	}), err
}
