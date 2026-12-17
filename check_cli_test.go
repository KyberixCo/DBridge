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
)

func newCheckFixture(t *testing.T) (string, *hardening.Store, func(...string)) {
	t.Helper()
	if testing.Short() {
		t.Skip("requires local Git")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is unavailable")
	}
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(git, args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	run("init", "-q", "--template=")
	s, err := hardening.Open(filepath.Join(base, "hardening.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return root, s, run
}

func checkWrite(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func checkRule(t *testing.T, s *hardening.Store, title, severity, key, path string, check *hardening.RuleCheck) hardening.Rule {
	t.Helper()
	scope := hardening.ScopeGlobal
	if path != "" {
		scope = hardening.ScopePath
	}
	r, err := s.SaveRule(hardening.Rule{
		Scope: scope, Path: path, Key: key, Title: title, Content: title, Severity: severity, Enabled: true, Check: check,
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCheckCLIEvaluatesChanges(t *testing.T) {
	root, s, git := newCheckFixture(t)
	checkRule(t, s, "No staged DEBUG", hardening.SeverityMust, "debug", "", &hardening.RuleCheck{Kind: hardening.CheckForbiddenDiff, Regex: "DEBUG"})
	checkRule(t, s, "Generated path", hardening.SeverityShould, "", "", &hardening.RuleCheck{Kind: hardening.CheckForbiddenPath, Glob: "**/generated/*.go"})
	checkRule(t, s, "Override outside current changes", hardening.SeverityMust, "debug", filepath.Join(root, "exceptions"), nil)
	checkRule(t, s, "Newline path", hardening.SeverityShould, "", "", &hardening.RuleCheck{Kind: hardening.CheckForbiddenDiff, Regex: "STAGED"})
	checkWrite(t, root, "src/generated/code.go", "STAGED\nDEBUG\n")
	checkWrite(t, root, "exceptions/allow.txt", "DEBUG\n")
	git("add", "--all")
	checkWrite(t, root, "src/generated/code.go", "only working changes\n")

	invoke := func(args []string, want int, contains, absent []string) {
		t.Helper()
		var out, errs bytes.Buffer
		got := runCheckCLI(context.Background(), args, nil, &out, &errs, func() (*hardening.Store, error) {
			return hardening.Open(filepath.Join(filepath.Dir(root), "hardening.db"))
		})
		if got != want {
			t.Errorf("check %v exit %d, want %d; stderr: %s", args, got, want, &errs)
		}
		all := out.String() + errs.String()
		for _, item := range contains {
			if !strings.Contains(all, item) {
				t.Errorf("%q missing in %q", item, all)
			}
		}
		for _, item := range absent {
			if strings.Contains(all, item) {
				t.Errorf("unexpected %q in %q", item, all)
			}
		}
	}
	invoke([]string{"--staged", "--path", root}, 1, []string{"MUST", "No staged DEBUG", "SHOULD", "Generated path", "Newline path", "src/generated/code.go"}, []string{"exceptions/allow.txt"})
	invoke([]string{"--path", root}, 0, []string{"SHOULD", "Generated path"}, []string{"No staged DEBUG", "Newline path"})
	invoke([]string{"--path", t.TempDir()}, 2, []string{"repository"}, nil)
	invoke([]string{"--help"}, 0, []string{"--staged", "--path"}, nil)
}

func TestCheckCLIOnlyScansAddedText(t *testing.T) {
	root, s, git := newCheckFixture(t)
	checkRule(t, s, "No debug", hardening.SeverityMust, "", "", &hardening.RuleCheck{Kind: hardening.CheckForbiddenDiff, Regex: "DEBUG"})
	checkWrite(t, root, "tracked.txt", "DEBUG\nbase\n")
	git("add", "--all")
	git("-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-qm", "baseline")
	checkWrite(t, root, "tracked.txt", "base\nadded\n")
	git("add", "--all")
	var out bytes.Buffer
	if code := runCheckCLI(context.Background(), []string{"--staged", "--path", root}, nil, &out, &out, func() (*hardening.Store, error) {
		return hardening.Open(filepath.Join(filepath.Dir(root), "hardening.db"))
	}); code != 0 {
		t.Fatalf("removed text triggered code %d: %s", code, &out)
	}
	checkWrite(t, root, "tracked.txt", "base\n+++ DEBUG\n")
	git("add", "--all")
	out.Reset()
	if code := runCheckCLI(context.Background(), []string{"--staged", "--path", root}, nil, &out, &out, func() (*hardening.Store, error) {
		return hardening.Open(filepath.Join(filepath.Dir(root), "hardening.db"))
	}); code != 1 {
		t.Fatalf("added text beginning with plus signs was not detected: %d: %s", code, &out)
	}
}

func TestCheckCLIDoesNotRunGitFilters(t *testing.T) {
	root, s, git := newCheckFixture(t)
	checkRule(t, s, "No debug", hardening.SeverityMust, "", "", &hardening.RuleCheck{Kind: hardening.CheckForbiddenDiff, Regex: "DEBUG"})
	checkWrite(t, root, ".gitattributes", "*.txt filter=sentinel\n")
	checkWrite(t, root, "sample.txt", "prepare\n")
	git("add", "--all")
	git("config", "filter.sentinel.clean", "echo invoked > filter-ran; cat")
	git("config", "filter.sentinel.required", "true")
	checkWrite(t, root, "sample.txt", "untracked edit DEBUG\n")
	open := func() (*hardening.Store, error) {
		return hardening.Open(filepath.Join(filepath.Dir(root), "hardening.db"))
	}
	var out bytes.Buffer
	if got := runCheckCLI(context.Background(), []string{"--path", root}, nil, &out, &out, open); got != 1 {
		t.Fatalf("expected MUST violation with filters disabled: exit %d, %s", got, &out)
	}
	if _, err := os.Lstat(filepath.Join(root, "filter-ran")); !os.IsNotExist(err) {
		t.Fatalf("static checking invoked a Git filter: %v", err)
	}
}

func TestCheckCLIRepositorySemantics(t *testing.T) {
	for _, name := range []string{"alternate-index", "staged-directory-replaced-with-symlink", "staged-file-replaced-with-symlink", "git-binary", "nul-binary", "rename", "rename-path", "staged-file-stable", "removed-line-config", "filter"} {
		t.Run(name, func(t *testing.T) {
			root, store, git := newCheckFixture(t)
			if name == "git-binary" {
				checkWrite(t, root, ".gitattributes", "*.txt -diff\n")
			}
			if name == "filter" {
				checkWrite(t, root, ".gitattributes", "*.txt filter=probe\n")
			}
			initial := "unchanged\n"
			if (name == "rename" || name == "rename-path") || name == "removed-line-config" {
				initial = "FLAGGED\n"
			}
			checkWrite(t, root, "scope/a.txt", initial)
			git("add", "--all")
			git("-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-qm", "baseline")
			var rulePath string
			want := 1
			staged := true
			p := filepath.Join(root, "scope", "a.txt")
			switch name {
			case "alternate-index":
				t.Setenv("GIT_INDEX_FILE", filepath.Join(filepath.Dir(root), "alternate"))
				git("read-tree", "HEAD")
				checkWrite(t, root, "scope/a.txt", "FLAGGED\n")
				git("add", "--all")
				checkWrite(t, root, "scope/a.txt", "safe\n")
			case "staged-directory-replaced-with-symlink", "staged-file-replaced-with-symlink":
				rulePath = p
				if name == "staged-directory-replaced-with-symlink" {
					rulePath = filepath.Dir(p)
				}
			case "staged-file-stable":
				rulePath = p
			case "git-binary":
				checkWrite(t, root, "scope/a.txt", "FLAGGED\n")
				git("add", "--all")
				want = 0
			case "nul-binary":
				checkWrite(t, root, "scope/a.txt", "FLAGGED\x00\n")
				git("add", "--all")
				want = 0
			case "rename-path":
				git("mv", "scope/a.txt", "scope/b.txt")
			case "rename":
				git("mv", "scope/a.txt", "scope/b.txt")
				want = 0
			case "removed-line-config":
				git("config", "diff.outputIndicatorOld", "+")
				checkWrite(t, root, "scope/a.txt", "safe\n")
				git("add", "--all")
				want = 0
			case "filter":
				git("config", "filter.probe.process", "touch "+filepath.Join(root, "filter-ran"))
				checkWrite(t, root, "scope/a.txt", "FLAGGED\n")
				staged = false
			}
			rule := &hardening.RuleCheck{Kind: hardening.CheckForbiddenDiff, Regex: "FLAGGED"}
			if name == "rename-path" {
				rule = &hardening.RuleCheck{Kind: hardening.CheckForbiddenPath, Glob: "scope/b.txt"}
			}
			checkRule(t, store, "Marker forbidden", hardening.SeverityMust, "", rulePath, rule)
			if rulePath != "" {
				checkWrite(t, root, "scope/a.txt", "FLAGGED\n")
				git("add", "--all")
				if name != "staged-file-stable" {
					if err := os.Rename(rulePath, rulePath+"-renamed"); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(t.TempDir(), rulePath); err != nil {
						t.Skipf("symlinks unavailable: %v", err)
					}
				}
			}
			args := []string{"--path", root}
			if staged {
				args = append(args, "--staged")
			}
			var out, stderr bytes.Buffer
			status := runCheckCLI(context.Background(), args, nil, &out, &stderr, func() (*hardening.Store, error) {
				return hardening.Open(filepath.Join(filepath.Dir(root), "hardening.db"))
			})
			if name == "filter" {
				if _, err := os.Stat(filepath.Join(root, "filter-ran")); !os.IsNotExist(err) {
					t.Fatalf("filter side effect: %v", err)
				}
			}
			if status != want {
				t.Fatalf("status=%d want=%d stdout=%q stderr=%q", status, want, &out, &stderr)
			}
		})
	}
}
