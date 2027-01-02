package coderepo

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	cmd := exec.Command("git", "-C", root, "init", "-q", "--template=")
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	for name, body := range files {
		write(t, root, name, body)
	}
	return root
}

func write(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func names(t *testing.T, s *Session, id uint64, name string) int {
	t.Helper()
	var count int
	err := s.Do(context.Background(), id, func(ctx context.Context, r *Repository) error {
		index, err := r.Refresh(ctx)
		if err == nil {
			count = len(index.Symbols(name))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func TestSessionKeepsRepositoriesApart(t *testing.T) {
	a := gitRepo(t, map[string]string{"a.go": "package a\nfunc OnlyA() {}\n"})
	b := gitRepo(t, map[string]string{"b.go": "package b\nfunc OnlyB() {}\n"})
	var s Session
	defer s.Close()

	first, err := s.Select(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if names(t, &s, first, "OnlyA") != 1 || names(t, &s, first, "OnlyB") != 0 {
		t.Fatal("repository A is not isolated")
	}
	second, err := s.Select(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	if names(t, &s, second, "OnlyB") != 1 || names(t, &s, second, "OnlyA") != 0 {
		t.Fatal("repository B is not isolated")
	}
	err = s.Do(context.Background(), first, func(context.Context, *Repository) error {
		t.Fatal("a query for the replaced repository ran")
		return nil
	})
	if !errors.Is(err, ErrRepositoryChanged) {
		t.Fatalf("stale session id: %v", err)
	}
}

func TestSessionKeepsCurrentRepositoryWhenSelectionFails(t *testing.T) {
	var s Session
	defer s.Close()
	id, err := s.Select(context.Background(), gitRepo(t, map[string]string{"a.go": "package a\nfunc OnlyA() {}\n"}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Select(context.Background(), t.TempDir()); err == nil {
		t.Fatal("a folder without Git was accepted")
	}
	if names(t, &s, id, "OnlyA") != 1 {
		t.Fatal("failed selection replaced the repository")
	}
}

func TestLinksAndPathsCannotLeaveTheRoot(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "secret.go", "package a\nfunc Secret() {}\n")
	root := gitRepo(t, map[string]string{"a.go": "package a\nfunc Inside() {}\n"})
	if err := os.Symlink(filepath.Join(outside, "secret.go"), filepath.Join(root, "file.go")); err != nil {
		t.Skip(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "dir")); err != nil {
		t.Skip(err)
	}
	repo, err := Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	index, err := repo.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := index.Symbols("Secret"); len(got) != 0 {
		t.Fatalf("linked source was indexed: %+v", got)
	}
	// A forged location must not be read.
	forged := index.Symbols("Inside")[0]
	forged.Path = "../" + filepath.Base(outside) + "/secret.go"
	if text, _, ok := repo.Source(index, forged, 1<<10); ok || text != "" {
		t.Fatalf("read outside the root: %q", text)
	}
}

func TestSessionCancelsAndInvalidatesRunningQueries(t *testing.T) {
	a, b := gitRepo(t, nil), gitRepo(t, nil)
	for _, tc := range []struct {
		name      string
		interrupt func(*Session)
		want      error
	}{
		{"switch", func(s *Session) { _, _ = s.Select(context.Background(), b) }, ErrRepositoryChanged},
		{"close", func(s *Session) { s.Close() }, ErrRepositoryChanged},
		{"cancel", func(s *Session) { s.Cancel() }, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s Session
			defer s.Close()
			id, err := s.Select(context.Background(), a)
			if err != nil {
				t.Fatal(err)
			}
			started, done := make(chan struct{}), make(chan error, 1)
			go func() {
				done <- s.Do(context.Background(), id, func(ctx context.Context, _ *Repository) error {
					close(started)
					<-ctx.Done()
					return nil // A late success must still be discarded.
				})
			}()
			<-started
			tc.interrupt(&s)
			if err := <-done; !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSessionDiscardsSupersededSelections(t *testing.T) {
	a, b := gitRepo(t, nil), gitRepo(t, nil)
	canonicalB, err := filepath.EvalSymlinks(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		meanwhile func(*Session)
		want      string
	}{
		{"newer selection", func(s *Session) { _, _ = s.Select(context.Background(), b) }, canonicalB},
		{"close", func(s *Session) { s.Close() }, ""},
		{"cancel", func(s *Session) { s.Cancel() }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			s := Session{open: func(ctx context.Context, path string) (*Repository, error) {
				if path == a {
					close(started)
					<-release
				}
				return Open(ctx, path)
			}}
			defer s.Close()
			done := make(chan error, 1)
			go func() {
				_, err := s.Select(context.Background(), a)
				done <- err
			}()
			<-started
			tc.meanwhile(&s)
			close(release)
			if err := <-done; !errors.Is(err, ErrRepositoryChanged) {
				t.Fatalf("superseded selection: %v", err)
			}
			if _, path, _ := s.Current(); path != tc.want {
				t.Fatalf("selected %q, want %q", path, tc.want)
			}
		})
	}
}
