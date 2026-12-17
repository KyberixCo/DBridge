package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/hardening"
)

func TestCheckCommandApprovalUsesRuleVersionAndRepository(t *testing.T) {
	root, s, git := newCheckFixture(t)
	cmdPath, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	rule := checkRule(t, s, "Snapshot check", hardening.SeverityMust, "", "", &hardening.RuleCheck{
		Kind: hardening.CheckCommand,
		Argv: []string{cmdPath, "-test.run=^TestCheckCommandFixture$", "--", "check-fixture", "staged text"},
	})
	checkWrite(t, root, "example.txt", "staged text")
	git("add", "--all")
	checkWrite(t, root, "example.txt", "working text")
	open := func() (*hardening.Store, error) {
		return hardening.Open(filepath.Join(filepath.Dir(root), "hardening.db"))
	}
	invoke := func(path, input string, expected int, contains string, flags ...string) {
		t.Helper()
		var out bytes.Buffer
		code := runCheckCLI(context.Background(), append([]string{"--path", path}, flags...), strings.NewReader(input), &out, &out, open)
		if code != expected || !strings.Contains(out.String(), contains) {
			t.Errorf("%v: exit %d, want %d; expected %q in %s", flags, code, expected, contains, &out)
		}
	}
	invoke(root, "", 2, "not authorized", "--staged")
	invoke(root, "wrong\n", 2, "not approved", "--approve-command", rule.ID)
	invoke(root, "", 2, "not authorized", "--staged")
	invoke(root, rule.ID+"\n", 0, "Approved", "--approve-command", rule.ID)
	invoke(root, "", 0, "", "--staged")
	invoke(root, "", 1, "Snapshot check")
	other, _, otherGit := newCheckFixture(t)
	checkWrite(t, other, "example.txt", "staged text")
	otherGit("add", "--all")
	invoke(other, "", 2, "not authorized", "--staged")
	rule.Check.Argv[len(rule.Check.Argv)-1] = "different expected content"
	if _, err := s.SaveRule(rule); err != nil {
		t.Fatal(err)
	}
	invoke(root, "", 2, "not authorized", "--staged")
	invoke(root, rule.ID+"\n", 0, "Approved", "--approve-command", rule.ID)
	invoke(root, "", 1, "Snapshot check", "--staged")
	invoke(root, "", 0, "Revoked", "--revoke-command", rule.ID)
	invoke(root, "", 2, "not authorized", "--staged")
}

func TestCheckCommandFixture(t *testing.T) {
	for i, arg := range os.Args {
		if arg == "check-fixture" && i+1 < len(os.Args) {
			got, err := os.ReadFile("example.txt")
			if err != nil || string(got) != os.Args[i+1] {
				t.Fatalf("snapshot mismatch: %q, %v", got, err)
			}
		}
	}
}
func TestCheckCommandRepositoryIsolation(t *testing.T) {
	for _, name := range []string{"split-index", "alternate-index", "intent-to-add", "repo-reinitialized", "executable-replaced", "argv-env-pipe"} {
		t.Run(name, func(t *testing.T) {
			root, store, git := newCheckFixture(t)
			base := filepath.Dir(root)
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			if name == "executable-replaced" {
				content, err := os.ReadFile(exe)
				if err != nil {
					t.Fatal(err)
				}
				exe = filepath.Join(base, "fixture")
				if err := os.WriteFile(exe, content, 0700); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("DBRIDGE_FIXTURE_PRIVATE", "synthetic-token")
			rule := checkRule(t, store, "Independent checker", hardening.SeverityMust, "", "", &hardening.RuleCheck{
				Kind: hardening.CheckCommand, Argv: []string{exe, "-test.run=^TestCheckCommandIsolationFixture$", "--", "independent-fixture", "literal; touch SHOULD-NOT-EXIST", ""},
			})
			checkWrite(t, root, "evidence.txt", "base")
			git("add", "--all")
			git("-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-qm", "baseline")
			if name == "split-index" {
				git("update-index", "--split-index")
			}
			if name == "alternate-index" {
				t.Setenv("GIT_INDEX_FILE", filepath.Join(base, "alternate-index"))
				git("read-tree", "HEAD")
			}
			checkWrite(t, root, "evidence.txt", "staged")
			git("add", "evidence.txt")
			checkWrite(t, root, "evidence.txt", "working")
			if name == "intent-to-add" {
				checkWrite(t, root, "intent.txt", "not staged")
				git("add", "-N", "intent.txt")
				git("diff", "--cached", "--exit-code", "--", "intent.txt")
			}
			open := func() (*hardening.Store, error) { return hardening.Open(filepath.Join(base, "hardening.db")) }
			invoke := func(in any, want int, needle string, flags ...string) {
				t.Helper()
				var out, stderr bytes.Buffer
				args := append([]string{"--path", root}, flags...)
				input := strings.NewReader("")
				if v, ok := in.(string); ok {
					input = strings.NewReader(v)
				}
				code := 0
				if f, ok := in.(*os.File); ok {
					code = runCheckCLI(context.Background(), args, f, &out, &stderr, open)
				} else {
					code = runCheckCLI(context.Background(), args, input, &out, &stderr, open)
				}
				if code != want || !strings.Contains(out.String()+stderr.String(), needle) {
					t.Fatalf("%v: got %d want %d, stdout=%q stderr=%q", flags, code, want, &out, &stderr)
				}
			}
			invoke("", 2, "not authorized", "--staged")
			read, write, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer read.Close()
			_, _ = write.WriteString(rule.ID + "\n")
			_ = write.Close()
			invoke(read, 2, "interactive terminal required", "--approve-command", rule.ID)
			invoke("wrong\n", 2, "not approved", "--approve-command", rule.ID)
			invoke(rule.ID+"\n", 0, "Approved", "--approve-command", rule.ID)
			if name == "repo-reinitialized" {
				if err := os.Rename(filepath.Join(root, ".git"), filepath.Join(base, "previous-git")); err != nil {
					t.Fatal(err)
				}
				git("init", "-q", "--template=")
				checkWrite(t, root, "evidence.txt", "staged")
				git("add", "evidence.txt")
				invoke("", 2, "not authorized", "--staged")
			} else if name == "executable-replaced" {
				f, err := os.OpenFile(exe, os.O_APPEND|os.O_WRONLY, 0700)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.WriteString("replacement version")
				if err != nil {
					t.Fatal(err)
				}
				if err = f.Close(); err != nil {
					t.Fatal(err)
				}
				invoke("", 2, "not authorized", "--staged")
			} else {
				invoke("", 0, "", "--staged")
			}
		})
	}
}

func TestCheckCommandIsolationFixture(t *testing.T) {
	for i, arg := range os.Args {
		if arg != "independent-fixture" {
			continue
		}
		if len(os.Args) != i+3 || os.Args[i+1] != "literal; touch SHOULD-NOT-EXIST" || os.Args[i+2] != "" {
			t.Fatal("argv changed")
		}
		if os.Getenv("DBRIDGE_FIXTURE_PRIVATE") != "" {
			t.Fatal("synthetic credential inherited")
		}
		got, err := os.ReadFile("evidence.txt")
		if err != nil || string(got) != "staged" {
			t.Fatalf("wanted staged evidence: %q %v", got, err)
		}
		if _, err = os.Stat("intent.txt"); !os.IsNotExist(err) {
			t.Fatalf("unstaged intent-to-add path present: %v", err)
		}
		if _, err = os.Stat("SHOULD-NOT-EXIST"); !os.IsNotExist(err) {
			t.Fatalf("shell executed: %v", err)
		}
	}
}
