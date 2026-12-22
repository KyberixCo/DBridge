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

func TestCodeTargetsThroughStdio(t *testing.T) {
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	for name, body := range map[string]string{
		"main.js":   "import {send as deliver} from './module.js';\nfunction run() { deliver(); unknown(); }\n",
		"module.js": "export function send() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	const request = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_calls","arguments":{"name":"run"}}}` + "\n"
	var output bytes.Buffer
	if err := server.runStdio(t.Context(), io.NopCloser(strings.NewReader(request)), &output); err != nil {
		t.Fatal(err)
	}
	var response codeToolReply
	if err := json.Unmarshal(output.Bytes(), &response); err != nil || response.failed() || len(response.Result.Content) != 1 {
		t.Fatalf("invalid response: %s", output.String())
	}
	var payload struct{ Matches []codeintel.Reference }
	if err := json.Unmarshal([]byte(response.Result.Content[0].Text), &payload); err != nil || len(payload.Matches) != 2 {
		t.Fatalf("invalid matches: %s", response.Result.Content[0].Text)
	}
	first, second := payload.Matches[0], payload.Matches[1]
	if first.Name != "deliver" || first.Target == nil || first.Target.Path != "module.js" ||
		first.Target.Name != "send" || first.Target.Line != 1 || second.Name != "unknown" ||
		second.Target != nil || strings.Contains(response.Result.Content[0].Text, root) {
		t.Fatalf("incorrect target metadata: %s", response.Result.Content[0].Text)
	}
}
