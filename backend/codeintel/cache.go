package codeintel

import (
	"context"
	"crypto/sha256"
	"io/fs"
)

type cachedSource struct {
	digest  [sha256.Size]byte
	symbols []Symbol
	refs    []Reference
}

// RepositoryIndex refreshes snapshots for one confined filesystem. It retains
// only successful extraction metadata and content fingerprints, never source.
type RepositoryIndex struct {
	repository fs.FS
	parserFor  func(string) extract

	// Refresh owns the cache while holding gate. Waiting is cancellable.
	gate  chan struct{}
	files map[string]cachedSource
}

// NewRepositoryIndex binds a cache to the supplied repository filesystem.
func NewRepositoryIndex(repository fs.FS) *RepositoryIndex {
	return newRepositoryIndex(repository, parserFor)
}

func newRepositoryIndex(repository fs.FS, parser func(string) extract) *RepositoryIndex {
	return &RepositoryIndex{repository: repository, parserFor: parser, gate: make(chan struct{}, 1)}
}

// Refresh scans the current worktree and returns a new immutable snapshot.
// Unchanged files reuse their extraction; changed files are parsed from the
// same bytes used to compute the fingerprint. Deleted files are dropped.
func (c *RepositoryIndex) Refresh(ctx context.Context) (*Index, error) {
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	next := make(map[string]cachedSource, len(c.files))
	index, err := build(ctx, c.repository, func(path string) extract {
		parse := c.parserFor(path)
		if parse == nil {
			return nil
		}
		return func(name string, source []byte) ([]Symbol, []Reference, error) {
			digest := sha256.Sum256(source)
			if existing, ok := c.files[name]; ok && existing.digest == digest {
				next[name] = existing
				return existing.symbols, existing.refs, nil
			}
			symbols, refs, err := parse(name, source)
			if err == nil {
				next[name] = cachedSource{digest: digest, symbols: symbols, refs: refs}
			}
			return symbols, refs, err
		}
	})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Publish only completed refreshes, so a fatal read, parser error or
	// cancellation cannot replace the last successful metadata.
	c.files = next
	return index, nil
}
