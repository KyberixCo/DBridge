package repocheck

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// pinIndex copies the effective index once. Git may pass a special index for
// partial commits; rev-parse resolves that path rather than assuming .git/index.
func (r Repository) pinIndex(ctx context.Context) (Repository, func(), error) {
	raw, err := r.run(ctx, nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return r, nil, err
	}
	index := strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	dir, err := os.MkdirTemp("", "dbridge-index-*")
	if err != nil {
		return r, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	r.index = filepath.Join(dir, "index")
	in, err := os.Open(index)
	if os.IsNotExist(err) {
		return r, cleanup, nil
	}
	if err != nil {
		cleanup()
		return r, nil, err
	}
	defer in.Close()
	f, err := os.OpenFile(r.index, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		cleanup()
		return r, nil, err
	}
	n, err := io.Copy(f, io.LimitReader(in, maxGitOutput+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || n > maxGitOutput {
		cleanup()
		return r, nil, errors.New("could not make a bounded copy of the Git index")
	}
	return r, cleanup, nil
}

func (r Repository) materializeIndex(ctx context.Context, dir string) error {
	raw, err := r.run(ctx, nil, "ls-files", "--stage", "-z")
	if err != nil {
		return err
	}
	// ls-files includes intent-to-add placeholders even though Git would not
	// commit them. Use Git's cached diff with and without those entries.
	intentDiff := func(flag string) ([]byte, error) {
		return r.run(ctx, nil, "diff", "--cached", "--no-renames", "--no-ext-diff", "--no-textconv",
			"--diff-filter=ACMT", "--name-only", "-z", flag)
	}
	visible, err := intentDiff("--ita-visible-in-index")
	if err != nil {
		return err
	}
	invisible, err := intentDiff("--ita-invisible-in-index")
	if err != nil {
		return err
	}
	intent := make(map[string]bool)
	for name := range strings.SplitSeq(string(visible), "\x00") {
		intent[name] = true
	}
	for name := range strings.SplitSeq(string(invisible), "\x00") {
		delete(intent, name)
	}
	total, count := 0, 0
	for entry := range strings.SplitSeq(string(raw), "\x00") {
		if entry == "" {
			continue
		}
		meta, name, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		rel := filepath.FromSlash(name)
		if !ok || len(fields) != 3 || fields[2] != "0" || !filepath.IsLocal(rel) {
			return errors.New("invalid staged snapshot path or unresolved index entry")
		}
		for part := range strings.SplitSeq(name, "/") {
			if part == "" || part == "." || part == ".." || strings.EqualFold(part, ".git") {
				return errors.New("unsafe path in staged snapshot")
			}
		}
		if intent[name] {
			continue
		}
		mode := os.FileMode(0600)
		switch fields[0] {
		case "100644":
		case "100755":
			mode = 0700
		default:
			return errors.New("staged command snapshots do not support symlinks or submodules")
		}
		count++
		if count > 5000 {
			return errors.New("staged command snapshot exceeds 5000 files")
		}
		data, err := r.run(ctx, nil, "cat-file", "blob", fields[1])
		if err != nil {
			return err
		}
		total += len(data)
		if total > 128<<20 {
			return errors.New("staged command snapshot exceeds 128 MiB")
		}
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			return err
		}
		_, writeErr := out.Write(data)
		closeErr := out.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			return err
		}
	}
	return nil
}
