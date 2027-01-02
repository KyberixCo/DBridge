package coderepo

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func explorer(t *testing.T, files map[string]string) (*Session, uint64, string) {
	t.Helper()
	root := gitRepo(t, files)
	s := &Session{}
	t.Cleanup(s.Close)
	id, err := s.Select(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return s, id, root
}

func paths(listing Listing) string {
	var out []string
	for _, entry := range listing.Entries {
		out = append(out, entry.Path)
	}
	return strings.Join(out, ",")
}

func TestExplorerFollowsTheWorktree(t *testing.T) {
	ctx := context.Background()
	s, id, root := explorer(t, map[string]string{
		".gitignore": "ignored.go\n",
		"a.go":       "package a\nfunc Old() {}\n",
		"ignored.go": "package a\nfunc Hidden() {}\n",
		"big.go":     "package a\n" + strings.Repeat("// padding\n", 110000),
	})
	status, err := s.Status(ctx, id)
	if err != nil || status.Files != 1 || status.Declarations != 1 || status.OmittedCount != 1 ||
		status.Omissions[0].Reason != "file_size_limit" || !status.Incomplete || status.Stale || status.RefreshedAt == "" {
		t.Fatalf("status = %+v, %v", status, err)
	}
	listing, err := s.Files(ctx, id, "")
	if err != nil || paths(listing) != "a.go,big.go" {
		t.Fatalf("listing = %+v, %v", listing, err)
	}
	found, err := s.Search(ctx, id, "Old")
	if err != nil || len(found.Declarations) != 1 || !strings.Contains(found.Declarations[0].Source, "func Old") {
		t.Fatalf("search = %+v, %v", found, err)
	}
	old := found.Declarations[0].Declaration
	if none, err := s.Search(ctx, id, "Hidden"); err != nil || len(none.Declarations) != 0 || !none.Incomplete {
		t.Fatalf("ignored = %+v, %v", none, err)
	}

	// Moved: the old identity answers nothing, not another declaration.
	write(t, root, "moved/b.go", "package b\nfunc Old() {}\n")
	if err := os.Remove(filepath.Join(root, "a.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Declaration(ctx, id, old); !errors.Is(err, ErrDeclarationChanged) {
		t.Fatalf("moved declaration: %v", err)
	}
	if listing, err = s.Files(ctx, id, ""); err != nil || paths(listing) != "moved,big.go" {
		t.Fatalf("after move = %+v, %v", listing, err)
	}

	// Added and deleted.
	write(t, root, "d/c.go", "package d\nfunc Added() { Added() }\n")
	found, err = s.Search(ctx, id, "Added")
	if err != nil || len(found.Declarations) != 1 {
		t.Fatalf("added = %+v, %v", found, err)
	}
	detail, err := s.Declaration(ctx, id, found.Declarations[0].Declaration)
	if err != nil || len(detail.Callers) != 1 || detail.Callers[0].From.Name != "Added" || detail.Source == "" {
		t.Fatalf("detail = %+v, %v", detail, err)
	}
	if err := os.Remove(filepath.Join(root, "d/c.go")); err != nil {
		t.Fatal(err)
	}
	if found, err = s.Search(ctx, id, "Added"); err != nil || len(found.Declarations) != 0 {
		t.Fatalf("deleted = %+v, %v", found, err)
	}
}

func TestExplorerRejectsPathsOutsideTheRoot(t *testing.T) {
	s, id, _ := explorer(t, nil)
	for _, path := range []string{"/etc", "..", "a/../../b"} {
		if _, err := s.Files(context.Background(), id, path); err == nil {
			t.Fatalf("listed %q", path)
		}
		if _, err := s.Outline(context.Background(), id, path); err == nil {
			t.Fatalf("outlined %q", path)
		}
	}
}

func TestExplorerBoundsListings(t *testing.T) {
	files := map[string]string{}
	for n := range maxListEntries + 1 {
		files["f"+strings.Repeat("x", n%3)+string(rune('a'+n%26))+strings.Repeat("y", n/26)+".go"] = "package a\n"
	}
	s, id, _ := explorer(t, files)
	listing, err := s.Files(context.Background(), id, "")
	if err != nil || len(listing.Entries) != maxListEntries || !listing.Truncated {
		t.Fatalf("entries = %d truncated = %v, %v", len(listing.Entries), listing.Truncated, err)
	}
}

func TestExplorerMarksTheLastSnapshotStaleWhenRefreshFails(t *testing.T) {
	ctx := context.Background()
	s, id, root := explorer(t, map[string]string{"a.go": "package a\nfunc Kept() {}\n"})
	if _, err := s.Status(ctx, id); err != nil {
		t.Fatal(err)
	}
	// A broken Git directory makes the ignore rules unreadable.
	if err := os.Rename(filepath.Join(root, ".git"), filepath.Join(root, ".git-away")); err != nil {
		t.Fatal(err)
	}
	status, err := s.Status(ctx, id)
	if err != nil || !status.Stale || !status.Incomplete || status.Declarations != 1 || status.Failure == "" ||
		strings.Contains(status.Failure, root) {
		t.Fatalf("status = %+v, %v", status, err)
	}
}

func TestExplorerDoesNotSwapHomonymsAfterAnEdit(t *testing.T) {
	ctx := context.Background()
	s, id, root := explorer(t, map[string]string{"a.go": "package a\nfunc (A) Run() {}\nfunc (B) Run() {}\n"})
	found, err := s.Search(ctx, id, "Run")
	if err != nil || len(found.Declarations) != 2 {
		t.Fatalf("search = %+v, %v", found, err)
	}
	write(t, root, "a.go", "package a\nfunc (B) Run() {}\n")
	detail, err := s.Declaration(ctx, id, found.Declarations[0].Declaration)
	if !errors.Is(err, ErrDeclarationChanged) {
		t.Fatalf("returned %q, %v", detail.Source, err)
	}
}

func TestExplorerMarksPartialAnalysis(t *testing.T) {
	ctx := context.Background()
	s, id, _ := explorer(t, map[string]string{"broken.js": "function a() {}\nfunction (((\n"})
	status, err := s.Status(ctx, id)
	if err != nil || !status.Incomplete || status.PartialCount != 1 || status.OmittedCount != 0 ||
		len(status.Partial) != 1 || status.Partial[0] != "broken.js" {
		t.Fatalf("status = %+v, %v", status, err)
	}
}
