package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"oramcp/backend/models"
)

func TestCodeToolsThroughStdio(t *testing.T) {
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	source := filepath.Join(root, "main.go")
	if err := os.WriteFile(source, []byte("package app\nfunc Run() { Store(); Store() }\nfunc Store() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.go")
	if err := os.WriteFile(outside, []byte("package app\nfunc Unapproved() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "alias.go")); err != nil && !os.IsPermission(err) {
		t.Fatal(err)
	}

	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	call := func(tool, args string) codeToolReply {
		t.Helper()
		req := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":` + strconv.Quote(tool) + `,"arguments":` + args + `}}` + "\n"
		var wire bytes.Buffer
		if err := server.runStdio(context.Background(), io.NopCloser(strings.NewReader(req)), &wire); err != nil {
			t.Fatal(err)
		}
		var result codeToolReply
		if err := json.NewDecoder(&wire).Decode(&result); err != nil {
			t.Fatalf("response: %v", err)
		}
		return result
	}

	if result := call("code_symbols", `{"name":"Store"}`); !result.failed() {
		t.Fatal("code query worked without an opt-in repository")
	}
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ tool, args, want string }{
		{"code_symbols", `{"name":"Store"}`, "Store"},
		{"code_references", `{"name":"Store","limit":1}`, "Store"},
		{"code_calls", `{"name":"Run","limit":1}`, "Store"},
	} {
		result := call(tc.tool, tc.args)
		if result.failed() {
			t.Fatalf("%s: %+v", tc.tool, result)
		}
		var payload struct {
			Matches   []struct{ Name, Path string }
			Truncated bool
		}
		if len(result.Result.Content) != 1 || json.Unmarshal([]byte(result.Result.Content[0].Text), &payload) != nil ||
			len(payload.Matches) != 1 || payload.Matches[0].Name != tc.want || payload.Matches[0].Path != "main.go" ||
			payload.Truncated != (tc.tool != "code_symbols") {
			t.Fatalf("%s result: %+v", tc.tool, result)
		}
	}
	if result := call("code_symbols", `{"name":"Store","project_path":"/different/repository"}`); !result.failed() {
		t.Fatal("caller-supplied repository path was accepted")
	}
	if result := call("code_symbols", `{"name":"Unapproved"}`); result.failed() || !result.noMatches() {
		t.Fatalf("symlink exposed another repository or query failed: %+v", result)
	}
	if err := os.WriteFile(source, []byte("package app\nfunc Fresh() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if result := call("code_symbols", `{"name":"Store"}`); result.failed() || !result.noMatches() {
		t.Fatalf("query retained obsolete symbols: %+v", result)
	}
	server.inspectionProfile = &models.ConnectionProfile{}
	if result := call("code_symbols", `{"name":"Fresh"}`); !result.failed() {
		t.Fatal("inspection profile exposed code tools")
	}
}

type codeToolReply struct {
	Error  *RPCError
	Result struct {
		IsError bool
		Content []struct{ Text string }
	}
}

func (r codeToolReply) failed() bool { return r.Error != nil || r.Result.IsError }

func (r codeToolReply) noMatches() bool {
	if len(r.Result.Content) != 1 {
		return false
	}
	var body struct{ Matches []json.RawMessage }
	return json.Unmarshal([]byte(r.Result.Content[0].Text), &body) == nil && body.Matches != nil && len(body.Matches) == 0
}

func codeTestGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "commit.gpgsign=false"}, args...)...)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env,
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=DRunner", "GIT_AUTHOR_EMAIL=runner@example.test",
		"GIT_COMMITTER_NAME=DRunner", "GIT_COMMITTER_EMAIL=runner@example.test",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fixture Git: %v: %s", err, out)
	}
}

func TestConfigureCodeRepositoryRequiresGitRoot(t *testing.T) {
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, ".git"), []byte("not a gitdir pointer"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewMCPServer(nil, nil, nil)
	t.Cleanup(s.CloseCodeRepository)
	if err := s.ConfigureCodeRepository(fake); err == nil {
		t.Fatal("accepted an invalid Git worktree pointer")
	}

	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	codeTestGit(t, root, "commit", "-q", "--allow-empty", "-m", "fixture")
	linked := filepath.Join(t.TempDir(), "linked")
	codeTestGit(t, root, "worktree", "add", "--detach", linked, "HEAD")
	for _, path := range []string{root, linked} {
		s := NewMCPServer(nil, nil, nil)
		t.Cleanup(s.CloseCodeRepository)
		if err := s.ConfigureCodeRepository(path); err != nil {
			t.Fatalf("rejected real Git root %q: %v", path, err)
		}
	}
}
