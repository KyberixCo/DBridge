package codeintel

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type blockingSourceFS struct {
	fs.FS
	block       atomic.Bool
	readStarted chan struct{}
	releaseRead chan struct{}
	once        sync.Once
}

func (f *blockingSourceFS) Open(name string) (fs.File, error) {
	if name == "z.go" && f.block.Load() {
		f.once.Do(func() { close(f.readStarted) })
		<-f.releaseRead
		return nil, fs.ErrPermission
	}
	return f.FS.Open(name)
}

func TestRefreshIsolatesRepositoriesWhileAnotherFails(t *testing.T) {
	rootA, rootB := t.TempDir(), t.TempDir()
	write := func(root, path, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, path), []byte("package demo\nfunc "+name+"() { helper() }\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(rootA, "a.go", "Alpha")
	write(rootA, "z.go", "Stable")
	write(rootB, "a.go", "Other")
	root := &blockingSourceFS{FS: os.DirFS(rootA), readStarted: make(chan struct{}), releaseRead: make(chan struct{})}
	var parsingAlpha atomic.Int32
	owner := newRepositoryIndex(root, func(path string) extract {
		parse := parserFor(path)
		if path != "a.go" || parse == nil {
			return parse
		}
		return func(name string, content []byte) ([]Symbol, []Reference, error) {
			parsingAlpha.Add(1)
			return parse(name, content)
		}
	})
	old, err := owner.Refresh(context.Background())
	if err != nil || len(old.Calls("Alpha")) != 1 {
		t.Fatalf("warm refresh: %v, %v", old, err)
	}
	write(rootA, "a.go", "Edited")
	root.block.Store(true)
	released := false
	defer func() {
		if !released {
			close(root.releaseRead)
		}
	}()
	type outcome struct {
		index *Index
		err   error
	}
	failed := make(chan outcome, 1)
	go func() { i, err := owner.Refresh(context.Background()); failed <- outcome{i, err} }()
	select {
	case <-root.readStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("refresh never reached the blocked read")
	}
	if got := parsingAlpha.Load(); got != 2 {
		t.Fatalf("refresh did not parse edit before becoming blocked: %d", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	waiting := make(chan outcome, 1)
	go func() { i, err := owner.Refresh(ctx); waiting <- outcome{i, err} }()
	select {
	case got := <-waiting:
		if !errors.Is(got.err, context.DeadlineExceeded) || got.index != nil {
			t.Fatalf("waiting refresh = %+v, want deadline error and no index", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("waiting refresh did not honor cancellation")
	}
	isolated := make(chan outcome, 1)
	go func() {
		i, err := NewRepositoryIndex(os.DirFS(rootB)).Refresh(context.Background())
		isolated <- outcome{i, err}
	}()
	select {
	case got := <-isolated:
		if got.err != nil || len(got.index.Calls("Other")) != 1 || len(got.index.Calls("Edited")) != 0 {
			t.Fatalf("separate repository not isolated: %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("separate repository refresh blocked")
	}
	close(root.releaseRead)
	released = true
	got := <-failed
	if got.index != nil || !errors.Is(got.err, fs.ErrPermission) {
		t.Fatalf("failed refresh = %+v, want permission error and no index", got)
	}
	root.block.Store(false)
	write(rootA, "a.go", "Alpha")
	if _, err := owner.Refresh(context.Background()); err != nil || parsingAlpha.Load() != 2 {
		t.Fatalf("failed refresh altered prior cache: parses=%d error=%v", parsingAlpha.Load(), err)
	}
	if err := os.Rename(filepath.Join(rootA, "a.go"), filepath.Join(rootA, "renamed.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(rootA, "z.go")); err != nil {
		t.Fatal(err)
	}
	fresh, err := owner.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	calls := fresh.Calls("Alpha")
	if len(calls) != 1 || calls[0].Path != "renamed.go" || len(fresh.Symbols("Stable")) != 0 || len(fresh.Calls("Edited")) != 0 {
		t.Fatalf("wrong current snapshot after rename/delete: calls=%+v snapshot=%+v", calls, fresh)
	}
	calls = old.Calls("Alpha")
	if len(calls) != 1 || calls[0].Path != "a.go" || len(old.Symbols("Stable")) != 1 {
		t.Fatalf("earlier snapshot mutated: calls=%+v snapshot=%+v", calls, old)
	}
}
