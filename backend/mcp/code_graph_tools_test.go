//go:build gotreesitter_no_copyleft

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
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
