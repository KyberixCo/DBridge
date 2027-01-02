package coderepo

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"golang.org/x/text/unicode/norm"

	"oramcp/backend/repocheck"
)

// codeFS hides what Git ignores, such as build output, from the code index.
// Tracked files stay visible even when an ignore rule matches them. Its owner
// serializes reload with the walk that follows.
type codeFS struct {
	fs.FS
	repo    repocheck.Repository
	ctx     context.Context
	ignored map[string]bool // Composed (NFC) repository-relative paths.
}

// reload reads the current ignore rules. It fails rather than hide nothing.
func (c *codeFS) reload(ctx context.Context) error {
	c.ctx, c.ignored = ctx, map[string]bool{}
	return c.ignore(c.repo, ".")
}

func (c *codeFS) ignore(repo repocheck.Repository, prefix string) error {
	ignored, err := repo.Ignored(c.ctx)
	if err != nil {
		return err
	}
	for name := range ignored {
		c.ignored[norm.NFC.String(path.Join(prefix, name))] = true
	}
	return nil
}

// Stat keeps the wrapped file system's own Stat. Without it, fs.Stat opens the
// file, which blocks on a named pipe.
func (c *codeFS) Stat(name string) (fs.FileInfo, error) { return fs.Stat(c.FS, name) }

func (c *codeFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(c.FS, name)
	if err != nil {
		return nil, err
	}
	// A nested repository or submodule has ignore rules of its own. One whose
	// rules cannot be read is left out entirely.
	nested := name != "." && slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == ".git" })
	if nested && !c.addNested(name) {
		return nil, nil
	}
	return slices.DeleteFunc(entries, func(entry fs.DirEntry) bool {
		return c.ignored[norm.NFC.String(path.Join(name, entry.Name()))]
	}), nil
}

func (c *codeFS) addNested(name string) bool {
	dir := filepath.Join(c.repo.Root, filepath.FromSlash(name))
	repo, err := repocheck.OpenRepository(c.ctx, dir)
	if err != nil {
		return false
	}
	want, wantErr := os.Stat(dir)
	got, gotErr := os.Stat(repo.Root)
	return wantErr == nil && gotErr == nil && os.SameFile(want, got) && c.ignore(repo, name) == nil
}
