package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"oramcp/backend/repocheck"
)

func TestPreCommitManagedLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a POSIX executable")
	}
	root, _, git := newCheckFixture(t)
	bin := filepath.Join(filepath.Dir(root), "D'Bridge fixture")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > called\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo, err := repocheck.OpenRepository(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	before, err := repo.PreCommitStatus(ctx)
	if err != nil || before.State != "available" {
		t.Fatalf("initial hook status: %+v, %v", before, err)
	}
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatal(err)
	}
	if err := repo.InstallPreCommit(ctx, bin); err != nil {
		t.Fatalf("reinstall must be idempotent: %v", err)
	}
	after, err := repo.PreCommitStatus(ctx)
	if err != nil || after.State != "managed" {
		t.Fatalf("installed hook status: %+v, %v", after, err)
	}
	checkWrite(t, root, "sample.txt", "changed\n")
	git("add", "--all")
	proc := exec.Command("git", "-c", "user.name=fixture", "-c", "user.email=fixture@example.test", "commit", "-qm", "expected rejection")
	proc.Dir = root
	if err := proc.Run(); err == nil {
		t.Fatal("pre-commit did not block Git")
	}
	data, err := os.ReadFile(filepath.Join(root, "called"))
	if err != nil || !bytes.Equal(data, []byte("check\n--staged\n")) {
		t.Fatalf("hook received %q, %v", data, err)
	}
	if err := repo.RemovePreCommit(ctx); err != nil {
		t.Fatal(err)
	}
	git("-c", "user.name=fixture", "-c", "user.email=fixture@example.test", "commit", "-qm", "accepted after uninstall")
}

func TestPreCommitNeverChangesUnmanagedHooks(t *testing.T) {
	for _, kind := range []string{"regular", "symlink", "edited", "custom"} {
		t.Run(kind, func(t *testing.T) {
			root, _, git := newCheckFixture(t)
			hook := filepath.Join(root, ".git", "hooks", "pre-commit")
			bin, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			repo, err := repocheck.OpenRepository(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "custom" {
				dir := filepath.Join(root, "custom-hooks")
				git("config", "core.hooksPath", dir)
				hook = filepath.Join(dir, "pre-commit")
			}
			user := "#!/bin/sh\nexit 17\n"
			if kind == "edited" {
				if err := repo.InstallPreCommit(ctx, bin); err != nil {
					t.Fatal(err)
				}
				b, err := os.ReadFile(hook)
				if err != nil {
					t.Fatal(err)
				}
				user = string(b) + "# edited by user\n"
			}
			checkWrite(t, filepath.Dir(hook), "pre-commit", user)
			if kind == "symlink" {
				if err := os.Rename(hook, hook+".user"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("pre-commit.user", hook); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			}
			if err := repo.InstallPreCommit(ctx, bin); err == nil {
				t.Fatal("overwriting a foreign hook was allowed")
			}
			if err := repo.RemovePreCommit(ctx); err == nil {
				t.Fatal("removing a foreign hook was allowed")
			}
			if got, err := os.ReadFile(hook); err != nil || string(got) != user {
				t.Fatalf("foreign hook changed: %q, %v", got, err)
			}
			if kind == "symlink" {
				if _, err := os.Readlink(hook); err != nil {
					t.Fatal("symlink was removed")
				}
			}
		})
	}
}

func TestPreCommitRefusesSharedWorktreeHook(t *testing.T) {
	root, _, git := newCheckFixture(t)
	checkWrite(t, root, "sample.txt", "initial\n")
	git("add", "--all")
	git("-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-qm", "baseline")
	git("worktree", "add", "--detach", filepath.Join(t.TempDir(), "linked"))
	ctx := context.Background()
	repo, err := repocheck.OpenRepository(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	status, err := repo.PreCommitStatus(ctx)
	if err != nil || status.State != "blocked" {
		t.Fatalf("expected shared hooks to be blocked: %+v, %v", status, err)
	}
	if _, err := os.Lstat(filepath.Join(root, ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
		t.Fatal("a hook was added to the shared directory")
	}
}

func TestPreCommitLifecycleDrift(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX hook fixture")
	}
	for _, name := range []string{"lost-executable-mode", "worktree-added-after-install"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			root, _, git := newCheckFixture(t)
			base := filepath.Dir(root)
			hooks := filepath.Join(root, ".git", "hooks")
			called := filepath.Join(root, "precommit-called")
			repo, err := repocheck.OpenRepository(ctx, root)
			if err != nil {
				t.Fatal(err)
			}
			bin := filepath.Join(base, "D'Bridge spaced fixture")
			fixture := "#!/bin/sh\nprintf '%s\\n' \"$@\" >precommit-called\nexit 1\n"
			if err = os.WriteFile(bin, []byte(fixture), 0700); err != nil {
				t.Fatal(err)
			}
			commit := func(cwd string, extra ...string) (string, error) {
				args := []string{"-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-qm", "fixture"}
				cmd := exec.Command("git", append(args, extra...)...)
				cmd.Dir = cwd
				out, err := cmd.CombinedOutput()
				return string(out), err
			}
			checkWrite(t, root, "sample.txt", "base\n")
			git("add", "sample.txt")
			git("-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-qm", "base")
			hook := filepath.Join(hooks, "pre-commit")
			linked := filepath.Join(base, "linked")
			if err = repo.InstallPreCommit(ctx, bin); err != nil {
				t.Fatal(err)
			}
			checkWrite(t, root, "sample.txt", "modify\n")
			git("add", "sample.txt")
			if name == "lost-executable-mode" {
				if err = os.Chmod(hook, 0644); err != nil {
					t.Fatal(err)
				}
				st, err := repo.PreCommitStatus(ctx)
				if err != nil {
					t.Fatal(err)
				}
				msg, err := commit(root)
				if err != nil || !strings.Contains(msg, "not set as executable") {
					t.Fatalf("expected Git to ignore non-executable hook: %v %s", err, msg)
				}
				if _, err = os.Stat(called); !os.IsNotExist(err) {
					t.Fatalf("non-executable hook ran: %v", err)
				}
				if st.State != "inactive" {
					t.Fatalf("want inactive hook, got %q", st.State)
				}
				return
			}
			if name == "worktree-added-after-install" {
				git("worktree", "add", "--detach", linked)
				msg, err := commit(linked, "--allow-empty")
				if err != nil {
					t.Fatalf("shared hook blocked the sibling worktree: %v (%s)", err, msg)
				}
				if _, err := os.Stat(filepath.Join(linked, "precommit-called")); !os.IsNotExist(err) {
					t.Fatalf("hook runner executed in sibling: %v", err)
				}
				if err := repo.RemovePreCommit(ctx); err != nil {
					t.Fatalf("owner could not remove the managed hook: %v", err)
				}
				return
			}
		})
	}
}
