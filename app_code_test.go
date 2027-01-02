package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func codeRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\nfunc Old() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	return root
}

func codeApp(t *testing.T) *App {
	t.Helper()
	app := &App{}
	t.Cleanup(app.code.Close)
	return app
}

func picking(path string) func() (string, error) {
	return func() (string, error) { return path, nil }
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil || err.Error() != code {
		t.Fatalf("error = %v, want %q", err, code)
	}
}

func TestCodeSelectionSurvivesACancelledDialogAndAFailedChoice(t *testing.T) {
	app := codeApp(t)
	if got := app.CodeSelection(); got.ID != 0 || got.Root != "" {
		t.Fatalf("selection before choosing = %+v", got)
	}
	first, err := app.selectCodeRepository(picking(codeRepo(t)))
	if err != nil || first.ID == 0 || first.Root == "" {
		t.Fatalf("selection = %+v, %v", first, err)
	}
	if got, err := app.selectCodeRepository(picking("")); err != nil || got != first {
		t.Fatalf("cancelled dialog = %+v, %v", got, err)
	}
	// Errors from opening hold absolute paths; none may reach the UI.
	for _, path := range []string{filepath.Join(t.TempDir(), "missing"), t.TempDir()} {
		_, err := app.selectCodeRepository(picking(path))
		wantCode(t, err, "not_repository")
	}
	if home, err := os.UserHomeDir(); err == nil {
		_, err := app.selectCodeRepository(picking(home))
		wantCode(t, err, "root_forbidden")
	}
	_, err = app.selectCodeRepository(func() (string, error) { return "", errors.New("dialog /secret/path") })
	wantCode(t, err, "failed")
	if got := app.CodeSelection(); got != first {
		t.Fatalf("a failed choice replaced the selection: %+v", got)
	}
}

func TestCodeQueriesUseTheSelectionAndRefuseAbsolutePaths(t *testing.T) {
	app := codeApp(t)
	root := codeRepo(t)
	selected, err := app.selectCodeRepository(picking(root))
	if err != nil {
		t.Fatal(err)
	}
	id := selected.ID
	if status, err := app.CodeStatus(id); err != nil || status.Files != 1 {
		t.Fatalf("status = %+v, %v", status, err)
	}
	found, err := app.CodeSearch(id, "Old")
	if err != nil || len(found.Declarations) != 1 {
		t.Fatalf("search = %+v, %v", found, err)
	}
	declaration := found.Declarations[0].Declaration
	if detail, err := app.CodeDeclaration(id, declaration); err != nil || detail.Declaration.Name != "Old" {
		t.Fatalf("detail = %+v, %v", detail, err)
	}

	absolute := filepath.Join(root, "a.go")
	_, err = app.CodeFiles(id, root)
	wantCode(t, err, "invalid_request")
	_, err = app.CodeOutline(id, absolute)
	wantCode(t, err, "invalid_request")
	declaration.Path = absolute
	_, err = app.CodeDeclaration(id, declaration)
	wantCode(t, err, "declaration_changed")

	_, err = app.CodeSearch(id, strings.Repeat("x", 5000))
	wantCode(t, err, "invalid_request")
	_, err = app.CodeSearch(id+1, "Old")
	wantCode(t, err, "repository_changed")
}

func TestCodeErrorNamesCancellationAndIndexFailures(t *testing.T) {
	app := codeApp(t)
	root := codeRepo(t)
	selected, err := app.selectCodeRepository(picking(root))
	if err != nil {
		t.Fatal(err)
	}
	app.CodeCancel()
	if _, err := app.CodeStatus(selected.ID); err != nil {
		t.Fatalf("query after cancel: %v", err)
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	// The last snapshot is still answered, as stale.
	if status, err := app.CodeStatus(selected.ID); err == nil && !status.Stale {
		t.Fatalf("status of a removed repository = %+v", status)
	} else if err != nil {
		wantCode(t, err, "index_failed")
	}
	app.code.Close()
	_, err = app.CodeStatus(selected.ID)
	wantCode(t, err, "repository_changed")
}
