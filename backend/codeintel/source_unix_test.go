//go:build unix

package codeintel

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestSourceDoesNotBlockOnAFileTurnedIntoAPipe(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "a.go")
	if err := os.WriteFile(name, []byte("package a\n\nfunc F() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repository := os.DirFS(root)
	index, err := Build(context.Background(), repository)
	if err != nil {
		t.Fatal(err)
	}
	symbol := index.Symbols("F")[0]
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(name, 0o600); err != nil {
		t.Skip(err)
	}
	done := make(chan bool, 1)
	go func() {
		_, _, ok := index.Source(repository, symbol, 1<<10)
		done <- ok
	}()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("source was read from a pipe")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reading a pipe blocked")
	}
}
