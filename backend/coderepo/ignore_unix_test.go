//go:build unix

package coderepo

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// The indexer looks at a file with fs.Stat before opening it, which only
// protects it from a named pipe if looking does not itself open the file.
func TestRepositoryFilesAreStattedWithoutOpening(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "a.go"), 0o600); err != nil {
		t.Skip(err)
	}
	files := &codeFS{FS: os.DirFS(root)}
	done := make(chan fs.FileInfo, 1)
	go func() {
		info, _ := fs.Stat(files, "a.go")
		done <- info
	}()
	select {
	case info := <-done:
		if info == nil || info.Mode().IsRegular() {
			t.Fatalf("stat = %+v", info)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stat of a pipe blocked")
	}
}
