package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/hardening"
	"oramcp/backend/repocheck"
)

func probeGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v (%s)", args, err, out)
	}
	return string(out)
}

func probeRepo(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	probeGit(t, dir, "init", "-q", "--template=")
	probeGit(t, dir, "config", "user.name", "p")
	probeGit(t, dir, "config", "user.email", "p@example.test")
	return dir
}

func probeSHA(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		return "ERR:" + err.Error()
	}
	return string(b)
}

func TestPreCommitProbeQuotingAndExec(t *testing.T) {
	base := t.TempDir()
	repoDir := probeRepo(t, filepath.Join(base, "my repo 'q' $(touch pwned) \"d\""))
	binDir := filepath.Join(base, "bin dir 'x' $(touch pwnedbin) `touch pwnedbin2`")
	if err := os.MkdirAll(binDir, 0700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(binDir, "db'ridge")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > called\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo, err := repocheck.OpenRepository(ctx, repoDir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := repo.PreCommitStatus(ctx)
	if err != nil || st.State != "available" {
		t.Fatalf("initial %+v %v", st, err)
	}
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	hookPath := filepath.Join(repoDir, ".git", "hooks", "pre-commit")
	if _, err := os.Stat(filepath.Join(repoDir, "pwned")); err == nil {
		t.Fatal("command injection in repo path")
	}
	if _, err := os.Stat(filepath.Join(base, "pwned")); err == nil {
		t.Fatal("command injection in base")
	}
	if _, err := os.Stat(filepath.Join(base, "pwnedbin")); err == nil {
		t.Fatal("command injection in binary path")
	}
	if _, err := os.Stat(filepath.Join(base, "pwnedbin2")); err == nil {
		t.Fatal("backtick injection in binary path")
	}
	if _, err := os.Stat(filepath.Join(repoDir, "pwnedbin")); err == nil {
		t.Fatal("cwd injection in binary path")
	}
	if _, err := os.Stat(filepath.Join(repoDir, "pwnedbin2")); err == nil {
		t.Fatal("cwd backtick injection in binary path")
	}
	st, err = repo.PreCommitStatus(ctx)
	if err != nil || st.State != "managed" {
		t.Fatalf("after %+v %v", st, err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "f.txt"), []byte("x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probeGit(t, repoDir, "add", "--all")
	cmd := exec.Command("git", "commit", "-qm", "x")
	cmd.Dir = repoDir
	if err := cmd.Run(); err == nil {
		t.Fatal("hook did not block")
	}
	data, err := os.ReadFile(filepath.Join(repoDir, "called"))
	if err != nil || string(data) != "check\n--staged\n" {
		t.Fatalf("args %q %v", data, err)
	}
	if err := repo.RemovePreCommit(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(hookPath); !os.IsNotExist(err) {
		t.Fatalf("hook remains %v", err)
	}
}

func TestPreCommitProbeForeignAndSymlinkDir(t *testing.T) {
	base := t.TempDir()
	ctx := context.Background()
	// symlinked hooks dir
	r1 := probeRepo(t, filepath.Join(base, "r1"))
	ext := filepath.Join(base, "ext-hooks")
	if err := os.MkdirAll(ext, 0700); err != nil {
		t.Fatal(err)
	}
	userHook := "#!/bin/sh\nexit 7\n"
	if err := os.WriteFile(filepath.Join(ext, "pre-commit"), []byte(userHook), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(r1, ".git", "hooks")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ext, filepath.Join(r1, ".git", "hooks")); err != nil {
		t.Skip(err)
	}
	repo1, err := repocheck.OpenRepository(ctx, r1)
	if err != nil {
		t.Fatal(err)
	}
	st, err := repo1.PreCommitStatus(ctx)
	if err != nil || st.State != "blocked" {
		t.Fatalf("symlink hooks dir status %+v %v", st, err)
	}
	if err := repo1.InstallPreCommit(ctx, "/bin/true"); err == nil {
		t.Fatal("install through symlinked hooks dir allowed")
	}
	if err := repo1.RemovePreCommit(ctx); err == nil {
		t.Fatal("remove through symlinked hooks dir allowed")
	}
	if got := probeSHA(t, filepath.Join(ext, "pre-commit")); got != userHook {
		t.Fatalf("external hook changed %q", got)
	}
	// dangling symlink at pre-commit
	r2 := probeRepo(t, filepath.Join(base, "r2"))
	if err := os.MkdirAll(filepath.Join(r2, ".git", "hooks"), 0700); err != nil {
		t.Fatal(err)
	}
	hook2 := filepath.Join(r2, ".git", "hooks", "pre-commit")
	if err := os.Symlink("missing-target", hook2); err != nil {
		t.Skip(err)
	}
	repo2, err := repocheck.OpenRepository(ctx, r2)
	if err != nil {
		t.Fatal(err)
	}
	st, err = repo2.PreCommitStatus(ctx)
	if err != nil || (st.State != "external" && st.State != "blocked") {
		t.Fatalf("dangling symlink status %+v %v", st, err)
	}
	if err := repo2.InstallPreCommit(ctx, "/bin/true"); err == nil {
		t.Fatal("install over dangling symlink")
	}
	if err := repo2.RemovePreCommit(ctx); err == nil {
		t.Fatal("remove dangling symlink")
	}
	if target, err := os.Readlink(hook2); err != nil || target != "missing-target" {
		t.Fatalf("symlink changed %q %v", target, err)
	}
	// directory named pre-commit
	r3 := probeRepo(t, filepath.Join(base, "r3"))
	if err := os.MkdirAll(filepath.Join(r3, ".git", "hooks"), 0700); err != nil {
		t.Fatal(err)
	}
	hook3 := filepath.Join(r3, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(hook3, 0700); err != nil {
		t.Fatal(err)
	}
	repo3, err := repocheck.OpenRepository(ctx, r3)
	if err != nil {
		t.Fatal(err)
	}
	st, err = repo3.PreCommitStatus(ctx)
	if err != nil || st.State != "external" {
		t.Fatalf("dir hook status %+v %v", st, err)
	}
	if err := repo3.InstallPreCommit(ctx, "/bin/true"); err == nil {
		t.Fatal("install over dir")
	}
	if err := repo3.RemovePreCommit(ctx); err == nil {
		t.Fatal("remove dir")
	}
	// hooks directory itself is a regular file
	r4 := probeRepo(t, filepath.Join(base, "r4"))
	if err := os.WriteFile(filepath.Join(r4, ".git", "hooks"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	repo4, err := repocheck.OpenRepository(ctx, r4)
	if err != nil {
		t.Fatal(err)
	}
	st, err = repo4.PreCommitStatus(ctx)
	if err != nil || st.State != "blocked" {
		t.Fatalf("file hooks status %+v %v", st, err)
	}
	if err := repo4.InstallPreCommit(ctx, "/bin/true"); err == nil {
		t.Fatal("install with file hooks")
	}
}

func TestPreCommitProbeManagedDriftAndSwap(t *testing.T) {
	base := t.TempDir()
	ctx := context.Background()
	root := probeRepo(t, filepath.Join(base, "repo"))
	bin := filepath.Join(base, "bin")
	script := "#!/bin/sh\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	repo, err := repocheck.OpenRepository(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	orig, err := os.ReadFile(hook)
	if err != nil {
		t.Fatal(err)
	}
	// reinstall idempotent, different binary must be refused
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	bin2 := filepath.Join(base, "bin2")
	if err := os.WriteFile(bin2, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	if err := repo.InstallPreCommit(ctx, bin2); err == nil {
		t.Fatal("reinstall with new binary overwrote hook")
	}
	if got, _ := os.ReadFile(hook); !bytes.Equal(got, orig) {
		t.Fatal("hook changed by refused reinstall")
	}
	// replace hook with symlink to a copy with identical content
	copyPath := filepath.Join(base, "copy-hook")
	if err := os.WriteFile(copyPath, orig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(copyPath, hook); err != nil {
		t.Skip(err)
	}
	st, err := repo.PreCommitStatus(ctx)
	if err != nil || (st.State != "external" && st.State != "blocked") {
		t.Fatalf("symlink swap status %+v %v", st, err)
	}
	if err := repo.RemovePreCommit(ctx); err == nil {
		t.Fatal("removed symlink swap")
	}
	if err := repo.InstallPreCommit(ctx, bin); err == nil {
		t.Fatal("installed over symlink swap")
	}
	if target, err := os.Readlink(hook); err != nil || target != copyPath {
		t.Fatalf("symlink changed %q %v", target, err)
	}
	// restore regular, make hardlink swap to identical content
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(base, "other")
	if err := os.WriteFile(other, orig, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(other, hook); err != nil {
		t.Fatal(err)
	}
	st, err = repo.PreCommitStatus(ctx)
	if err != nil || st.State != "managed" {
		t.Fatalf("hardlink status %+v %v", st, err)
	}
	if err := repo.RemovePreCommit(ctx); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(other); err != nil || !bytes.Equal(b, orig) {
		t.Fatalf("hardlink target changed %v", err)
	}
	// install again, edit byte, status external, remove refuses
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	edited := append(append([]byte{}, orig...), []byte("# user line\n")...)
	if err := os.WriteFile(hook, edited, 0700); err != nil {
		t.Fatal(err)
	}
	st, err = repo.PreCommitStatus(ctx)
	if err != nil || st.State != "external" {
		t.Fatalf("edited status %+v %v", st, err)
	}
	if err := repo.RemovePreCommit(ctx); err == nil {
		t.Fatal("removed edited hook")
	}
	if got, _ := os.ReadFile(hook); !bytes.Equal(got, edited) {
		t.Fatal("edited hook changed")
	}
}

func TestPreCommitProbePostInstallModesAndMoves(t *testing.T) {
	base := t.TempDir()
	ctx := context.Background()
	root := probeRepo(t, filepath.Join(base, "repo"))
	bin := filepath.Join(base, "bin")
	script := "#!/bin/sh\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	repo, err := repocheck.OpenRepository(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	if err := os.Chmod(hook, 0644); err != nil {
		t.Fatal(err)
	}
	st, err := repo.PreCommitStatus(ctx)
	if err != nil || st.State != "inactive" {
		t.Fatalf("chmod status %+v %v", st, err)
	}
	if err := repo.RemovePreCommit(ctx); err != nil {
		t.Fatalf("remove inactive managed hook: %v", err)
	}
	// moved repository
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(base, "moved repo")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	repo2, err := repocheck.OpenRepository(ctx, moved)
	if err != nil {
		t.Fatal(err)
	}
	st, err = repo2.PreCommitStatus(ctx)
	if err != nil || st.State != "external" {
		t.Fatalf("moved status %+v %v", st, err)
	}
	if err := repo2.RemovePreCommit(ctx); err == nil {
		t.Fatal("removed moved-repo hook")
	}
	// commit in moved repo should not run stale owner's hook
	if err := os.WriteFile(filepath.Join(moved, "f"), []byte("x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probeGit(t, moved, "add", "--all")
	cmd := exec.Command("git", "commit", "-qm", "moved")
	cmd.Dir = moved
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("moved repo commit failed despite owner guard: %v %s", err, out)
	}
	if strings.Contains(string(out), "called") {
		t.Fatalf("unexpected %s", out)
	}
	// shared worktree after install: status stays managed, sibling guard inert, remove allowed
	root3 := probeRepo(t, filepath.Join(base, "r3"))
	repo3, err := repocheck.OpenRepository(ctx, root3)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo3.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root3, "f"), []byte("x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probeGit(t, root3, "add", "--all")
	probeGit(t, root3, "commit", "--no-verify", "-qm", "base")
	linked := filepath.Join(base, "linked3")
	probeGit(t, root3, "worktree", "add", "--detach", linked)
	st, err = repo3.PreCommitStatus(ctx)
	if err != nil || st.State != "managed" {
		t.Fatalf("shared-after-install status %+v %v", st, err)
	}
	if err := os.WriteFile(filepath.Join(linked, "g"), []byte("y\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("git", "-c", "user.name=p", "-c", "user.email=p@example.test", "commit", "--allow-empty", "-qm", "sibling")
	cmd.Dir = linked
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sibling worktree blocked: %v %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(linked, "called")); err == nil {
		t.Fatal("hook ran in sibling")
	}
	if err := repo3.RemovePreCommit(ctx); err != nil {
		t.Fatalf("remove after shared: %v", err)
	}
	_ = repo3
}

func TestPreCommitProbeInstallArgsValidation(t *testing.T) {
	base := t.TempDir()
	ctx := context.Background()
	root := probeRepo(t, filepath.Join(base, "repo"))
	repo, err := repocheck.OpenRepository(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"relative/bin", "/tmp/a\nb", "/tmp/a\rb", "/tmp/a\x00b"} {
		if err := repo.InstallPreCommit(ctx, bad); err == nil {
			t.Fatalf("accepted bad executable %q", bad)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
		t.Fatalf("bad executable created hook: %v", err)
	}
}

func TestPreCommitProbeRealCLIHook(t *testing.T) {
	bin := os.Getenv("PROBE_BIN")
	if bin == "" {
		t.Skip("PROBE_BIN not set")
	}
	base := t.TempDir()
	home := filepath.Join(base, "home")
	t.Setenv("HOME", home)
	if err := os.MkdirAll(home, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := hardening.Open(hardening.DefaultPath())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.SaveRule(hardening.Rule{Scope: hardening.ScopeGlobal, Key: "no-debug", Title: "No DEBUG", Content: "No DEBUG", Severity: hardening.SeverityMust, Enabled: true, Check: &hardening.RuleCheck{Kind: hardening.CheckForbiddenDiff, Regex: "DEBUG"}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	root := probeRepo(t, filepath.Join(base, "repo dir 'x'"))
	repo, err := repocheck.OpenRepository(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("DEBUG\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probeGit(t, root, "add", "a.txt")
	cmd := exec.Command("git", "commit", "-qm", "bad")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("MUST violation commit not blocked: %s", out)
	}
	if !strings.Contains(string(out), "No DEBUG") {
		t.Fatalf("missing rule output: %s", out)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("clean\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probeGit(t, root, "add", "a.txt")
	cmd = exec.Command("git", "commit", "-qm", "good")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("clean commit blocked: %v %s", err, out)
	}
	// non-executable managed hook: Git does not run it, commit succeeds
	if err := os.Chmod(filepath.Join(root, ".git", "hooks", "pre-commit"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("DEBUG2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probeGit(t, root, "add", "a.txt")
	cmd = exec.Command("git", "commit", "-qm", "inactive")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("inactive hook blocked: %v %s", err, out)
	}
}

func TestPreCommitProbeAppAuthorization(t *testing.T) {
	base := t.TempDir()
	master := filepath.Join(base, "master")
	if err := os.MkdirAll(master, 0700); err != nil {
		t.Fatal(err)
	}
	probeRepo(t, filepath.Join(master, "services", "api"))
	probeRepo(t, filepath.Join(base, "outside"))
	probeRepo(t, master)
	if err := os.MkdirAll(filepath.Join(master, "services", "api", "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Join(base, "home"))
	if err := os.MkdirAll(filepath.Join(base, "home"), 0700); err != nil {
		t.Fatal(err)
	}
	store, err := hardening.Open(filepath.Join(base, "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ws, err := store.SaveWorkspace(hardening.Workspace{Name: "p", Roots: []string{master}})
	if err != nil {
		t.Fatal(err)
	}
	app := &App{hardeningStore: store}
	statuses, err := app.HarnessPreCommitStatuses(ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 2 {
		t.Fatalf("want 2 repos, got %+v", statuses)
	}
	for _, st := range statuses {
		if st.State != "available" {
			t.Fatalf("status %+v", st)
		}
	}
	api := filepath.Join(master, "services", "api")
	for _, bad := range []string{filepath.Join(base, "outside"), filepath.Join(api, "sub"), filepath.Join(master, "services"), api + "/"} {
		if err := app.HarnessSetPreCommit(ws.ID, bad, true); err == nil {
			t.Fatalf("accepted path %q", bad)
		}
		if _, err := os.Lstat(filepath.Join(base, "outside", ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
			t.Fatal("outside hook created")
		}
	}
	if err := app.HarnessSetPreCommit(ws.ID, api, true); err != nil {
		t.Fatal(err)
	}
	statuses, err = app.HarnessPreCommitStatuses(ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	var managed int
	for _, st := range statuses {
		if st.Repository == api && st.State == "managed" {
			managed++
		}
	}
	if managed != 1 {
		t.Fatalf("want managed api, got %+v", statuses)
	}
	if err := app.HarnessSetPreCommit(ws.ID, api, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(api, ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
		t.Fatal("hook remains")
	}
}
