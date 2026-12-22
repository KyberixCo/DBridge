//go:build gotreesitter_no_copyleft

package mcp

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

const codeCallTargetRequest = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_calls","arguments":{"name":"run"}}}` + "\n"

func TestCodeTargetsThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.js":   "import {send as deliver} from './module.js';\nfunction run() { deliver(); unknown(); }\n",
		"module.js": "export function send() {}\n",
	})
	if len(matches) != 2 {
		t.Fatalf("invalid JavaScript matches: %s", payload)
	}
	first, second := matches[0], matches[1]
	if first.Name != "deliver" || first.Target == nil || first.Target.Path != "module.js" ||
		first.Target.Name != "send" || first.Target.Line != 1 || second.Name != "unknown" ||
		second.Target != nil || strings.Contains(payload, root) {
		t.Fatalf("incorrect target metadata: %s", payload)
	}
}

func TestJavaConstructorTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"Runner.java": "package app; import lib.Widget; class Runner { void run() { new Widget(); new Missing(); } }",
		"Widget.java": "package lib;\npublic class Widget {\n public Widget() {}\n}",
	})
	if len(matches) != 2 || matches[0].Name != "Widget" || matches[1].Name != "Missing" ||
		matches[1].Target != nil || strings.Contains(payload, root) {
		t.Fatalf("invalid Java matches: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "Widget" || got.Kind != "constructor" || got.Language != "java" || got.Line != 3 || got.Path != "Widget.java" {
		t.Fatalf("incorrect Java target metadata: %s", payload)
	}
}

func TestJavaTypeReferenceTargetThroughStdio(t *testing.T) {
	const request = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"Shape"}}}` + "\n"
	matches, payload, root := codeTargetMatchesThroughStdio(t, request, map[string]string{
		"Runner.java": "package app; import lib.Shape; class Runner { Shape field; }",
		"Shape.java":  "package lib;\npublic interface Shape {}",
	})
	if len(matches) != 1 || matches[0].Name != "Shape" || matches[0].Kind != "type" ||
		matches[0].Path != "Runner.java" || strings.Contains(payload, root) {
		t.Fatalf("invalid Java type reference: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "Shape" || got.Kind != "interface" || got.Language != "java" || got.Line != 2 || got.Path != "Shape.java" {
		t.Fatalf("incorrect Java type destination: %s", payload)
	}
}

func TestJavaFieldReferenceTargetThroughStdio(t *testing.T) {
	const request = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"this.count"}}}` + "\n"
	matches, payload, root := codeTargetMatchesThroughStdio(t, request, map[string]string{
		"Runner.java": "class Runner {\n private int count;\n int get() { return this.count; }\n}",
	})
	if len(matches) != 1 || matches[0].Name != "this.count" || matches[0].Kind != "field" ||
		matches[0].Path != "Runner.java" || matches[0].Line != 3 || strings.Contains(payload, root) {
		t.Fatalf("invalid Java field reference: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "count" || got.Kind != "variable" || got.Language != "java" || got.Line != 2 || got.Path != "Runner.java" {
		t.Fatalf("incorrect Java field destination: %s", payload)
	}
}

func TestJavaInstanceMethodTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"Runner.java": "class Runner {\n public void work() {}\n void run() { this.work(); work(); }\n}",
	})
	if len(matches) != 2 || matches[0].Name != "this.work" || matches[0].Kind != "call" ||
		matches[1].Name != "work" || matches[1].Target != nil || strings.Contains(payload, root) {
		t.Fatalf("invalid Java method calls: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "work" || got.Kind != "method" || got.Language != "java" || got.Line != 2 || got.Path != "Runner.java" {
		t.Fatalf("incorrect Java method destination: %s", payload)
	}
}

func codeTargetMatchesThroughStdio(t *testing.T, request string, sources map[string]string) ([]codeintel.Reference, string, string) {
	t.Helper()
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	for name, body := range sources {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := server.runStdio(t.Context(), io.NopCloser(strings.NewReader(request)), &output); err != nil {
		t.Fatal(err)
	}
	var response codeToolReply
	if err := json.Unmarshal(output.Bytes(), &response); err != nil || response.failed() || len(response.Result.Content) != 1 {
		t.Fatalf("invalid response: %s", output.String())
	}
	var payload struct{ Matches []codeintel.Reference }
	if err := json.Unmarshal([]byte(response.Result.Content[0].Text), &payload); err != nil {
		t.Fatalf("invalid matches: %s", response.Result.Content[0].Text)
	}
	return payload.Matches, response.Result.Content[0].Text, root
}
