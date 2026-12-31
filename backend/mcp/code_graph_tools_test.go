//go:build gotreesitter_no_copyleft

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestCodeGraphToolsThroughStdio(t *testing.T) {
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	source := "def leaf():\n    pass\n\ndef middle():\n    leaf()\n\ndef top():\n    middle()\n"
	if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	call := func(tool, args string) string {
		t.Helper()
		req := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":` + strconv.Quote(tool) + `,"arguments":` + args + `}}` + "\n"
		var wire bytes.Buffer
		if err := server.runStdio(context.Background(), io.NopCloser(strings.NewReader(req)), &wire); err != nil {
			t.Fatal(err)
		}
		var reply codeToolReply
		if err := json.NewDecoder(&wire).Decode(&reply); err != nil {
			t.Fatal(err)
		}
		if reply.failed() || len(reply.Result.Content) != 1 {
			t.Fatalf("%s: %+v", tool, reply)
		}
		return reply.Result.Content[0].Text
	}

	type decl struct {
		Name, Source    string
		EndLine         int
		SourceTruncated bool
	}
	var symbols struct{ Matches []decl }
	for args, want := range map[string]string{
		`{"name":"leaf"}`:               "",
		`{"name":"leaf","source":true}`: "def leaf():\n    pass\n",
	} {
		symbols.Matches = nil
		if err := json.Unmarshal([]byte(call("code_symbols", args)), &symbols); err != nil ||
			len(symbols.Matches) != 1 || symbols.Matches[0].Source != want || symbols.Matches[0].EndLine != 2 {
			t.Fatalf("%s = %+v %v", args, symbols.Matches, err)
		}
	}

	var callers struct {
		Matches []struct {
			Line int
			From *decl
		}
		Truncated bool
	}
	if err := json.Unmarshal([]byte(call("code_callers", `{"name":"leaf"}`)), &callers); err != nil ||
		len(callers.Matches) != 1 || callers.Matches[0].From == nil || callers.Matches[0].From.Name != "middle" || callers.Truncated {
		t.Fatalf("callers = %+v %v", callers, err)
	}

	var impact struct {
		Steps []struct {
			Depth int
			From  *decl
		}
		Truncated bool
	}
	for args, want := range map[string]int{`{"name":"leaf"}`: 2, `{"name":"leaf","depth":1}`: 1, `{"name":"leaf","limit":1}`: 1} {
		impact.Steps = nil
		if err := json.Unmarshal([]byte(call("code_impact", args)), &impact); err != nil || len(impact.Steps) != want {
			t.Fatalf("impact %s = %+v %v", args, impact, err)
		}
	}

	var explored struct {
		Declarations []struct {
			decl
			Callers []struct{ Name string }
			Calls   []decl
		}
		Paths [][]decl
	}
	if err := json.Unmarshal([]byte(call("code_explore", `{"query":"top leaf"}`)), &explored); err != nil ||
		len(explored.Declarations) != 2 || !strings.HasPrefix(explored.Declarations[0].Source, "def top():") ||
		len(explored.Declarations[0].Calls) != 1 || len(explored.Paths) != 1 || len(explored.Paths[0]) != 3 {
		t.Fatalf("explore = %+v %v", explored, err)
	}
}

func TestCodeIndexSkipsWhatGitIgnores(t *testing.T) {
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	for name, source := range map[string]string{
		".gitignore":     "dist/\n*.gen.py\n",
		"app.py":         "def run():\n    pass\n",
		"dist/bundle.py": "def run():\n    pass\n",
		"a.gen.py":       "def run():\n    pass\n",
		"kept.gen.py":    "def run():\n    pass\n",
	} {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	codeTestGit(t, root, "add", "-f", "kept.gen.py")
	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	out, failed := server.callCodeTool(context.Background(), "code_symbols", map[string]interface{}{"name": "run"})
	var payload struct{ Matches []struct{ Path string } }
	if failed || json.Unmarshal([]byte(out), &payload) != nil || len(payload.Matches) != 2 ||
		payload.Matches[0].Path != "app.py" || payload.Matches[1].Path != "kept.gen.py" {
		t.Fatalf("symbols = %s", out)
	}
}

func codeTestRepository(t *testing.T, files map[string]string) (string, *MCPServer) {
	t.Helper()
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	codeTestWrite(t, root, files)
	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	return root, server
}

func codeTestWrite(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, source := range files {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func codeTestSecret(server *MCPServer) (string, bool) {
	return server.callCodeTool(context.Background(), "code_symbols", map[string]interface{}{"name": "secretfn", "source": true})
}

const codeSecret = "def secretfn():\n    return 'TOPSECRET'\n"

func TestCodeIndexHonorsIgnoreRulesOfNestedRepositories(t *testing.T) {
	root, server := codeTestRepository(t, nil)
	sub := filepath.Join(root, "sub")
	codeTestWrite(t, root, map[string]string{
		"sub/.gitignore": "local.py\n", "sub/local.py": codeSecret, "sub/public.py": "def shown():\n    pass\n",
		"broken/.git": "gitdir: /nonexistent\n", "broken/local.py": codeSecret,
	})
	codeTestGit(t, sub, "init", "-q", "--template=")
	if out, failed := codeTestSecret(server); failed || strings.Contains(out, "TOPSECRET") {
		t.Fatalf("ignored source of a nested repository: %v %s", failed, out)
	}
	out, failed := server.callCodeTool(context.Background(), "code_symbols", map[string]interface{}{"name": "shown"})
	if failed || !strings.Contains(out, "sub/public.py") {
		t.Fatalf("nested repository source = %s", out)
	}
}

func TestCodeIndexMatchesDecomposedIgnoredNames(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS composes file names for Git")
	}
	// The rule is composed and the name on disk is decomposed.
	root, server := codeTestRepository(t, map[string]string{".gitignore": "secr\u00e9.py\n", "secre\u0301.py": codeSecret})
	codeTestGit(t, root, "config", "core.precomposeunicode", "true")
	if out, failed := codeTestSecret(server); failed || strings.Contains(out, "TOPSECRET") {
		t.Fatalf("decomposed name bypassed ignore rules: %v %s", failed, out)
	}
}

func TestCodeToolsFailWhenIgnoreRulesCannotBeRead(t *testing.T) {
	root, server := codeTestRepository(t, map[string]string{".gitignore": "local.py\n", "local.py": codeSecret})
	codeTestWrite(t, root, map[string]string{".git/index": "garbage"})
	if out, failed := codeTestSecret(server); !failed || strings.Contains(out, "TOPSECRET") || strings.Contains(out, root) {
		t.Fatalf("query without ignore rules: %v %s", failed, out)
	}
}
