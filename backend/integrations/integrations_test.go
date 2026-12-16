package integrations

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStripJSONCommentsAndTrailingCommas(t *testing.T) {
	input := []byte(`{
		// This is a single line comment
		"servers": {
			"existing-server": {
				"url": "http://example.com/api//not-a-comment", /* inline comment */
				"type": "sse",
			},
		},
	}`)

	cleaned := stripJSONCommentsAndTrailingCommas(input)

	var parsed map[string]interface{}
	if err := json.Unmarshal(cleaned, &parsed); err != nil {
		t.Fatalf("failed to parse cleaned JSON: %v\nCleaned content was:\n%s", err, string(cleaned))
	}

	servers, ok := parsed["servers"].(map[string]interface{})
	if !ok {
		t.Fatalf("servers key missing")
	}

	existing, ok := servers["existing-server"].(map[string]interface{})
	if !ok {
		t.Fatalf("existing-server missing")
	}

	if existing["url"] != "http://example.com/api//not-a-comment" {
		t.Errorf("url with // in string was corrupted: %v", existing["url"])
	}
}

func readJSON(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]interface{}{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("invalid JSON %s: %v", data, err)
	}
	return out
}

func TestConfigureVSCodeWorkspacePreservesExistingAndMigratesLegacy(t *testing.T) {
	dir := t.TempDir()
	mcpPath := filepath.Join(dir, ".vscode", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(mcpPath), 0755); err != nil {
		t.Fatal(err)
	}
	initial := `{
		// Existing VS Code MCP setup
		"servers": {
			"custom-server": {"type": "stdio", "command": "python", "args": ["server.py"],},
			"dbridge-oracle": {"type": "sse", "url": "http://localhost:8085/sse"},
		},
	}`
	if err := os.WriteFile(mcpPath, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}

	msg, err := Configure("vscode-workspace", Options{WorkspaceDir: dir, Executable: "/opt/dbridge"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, mcpPath) {
		t.Errorf("expected path in message: %s", msg)
	}
	servers := readJSON(t, mcpPath)["servers"].(map[string]interface{})
	if _, ok := servers["custom-server"]; !ok {
		t.Error("existing server was removed")
	}
	if _, ok := servers["dbridge-oracle"]; ok {
		t.Error("legacy entry was not migrated")
	}
	entry := servers[ServerName].(map[string]interface{})
	if entry["type"] != "stdio" || entry["command"] != "/opt/dbridge" {
		t.Fatalf("unexpected entry: %v", entry)
	}
	if args := entry["args"].([]interface{}); len(args) != 1 || args[0] != "--mcp" {
		t.Fatalf("unexpected args: %v", args)
	}
	if _, err := os.Stat(mcpPath + ".dbridge.bak"); err != nil {
		t.Error("original file was not backed up")
	}

	if _, err := Configure("vscode-workspace", Options{WorkspaceDir: dir, Executable: "/opt/dbridge", Inspect: true}); err != nil {
		t.Fatal(err)
	}
	entry = readJSON(t, mcpPath)["servers"].(map[string]interface{})[ServerName].(map[string]interface{})
	if args := entry["args"].([]interface{}); len(args) != 2 || args[1] != "--inspect" {
		t.Fatalf("inspection args: %v", args)
	}
	if _, err := Configure("vscode-workspace", Options{WorkspaceDir: dir, Transport: "carrier-pigeon"}); err == nil {
		t.Fatal("invalid transport accepted")
	}
}

func TestWorkspaceHTTPNeverWritesToken(t *testing.T) {
	dir := t.TempDir()
	if _, err := Configure("vscode-workspace", Options{WorkspaceDir: dir, Transport: "http", Port: 9090, Token: "supersecrettoken"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, ".vscode", "mcp.json"))
	if strings.Contains(string(data), "supersecrettoken") {
		t.Fatal("token was written to a workspace file")
	}
	if !strings.Contains(string(data), "${input:dbridge-token}") || !strings.Contains(string(data), "http://127.0.0.1:9090/mcp") {
		t.Fatalf("unexpected HTTP config: %s", data)
	}
}

func TestUserHTTPConfigIsPrivate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := Configure("cursor", Options{Transport: "http", Port: 9090, Token: "tok"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(os.Getenv("HOME"), ".cursor", "mcp.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0077 != 0 && os.PathSeparator == '/' {
		t.Fatalf("token file is readable by others: %v", info.Mode())
	}
	if _, err := Configure("junie", Options{Transport: "http", Port: 1, Token: "x"}); err == nil {
		t.Fatal("HTTP accepted for a STDIO-only client")
	}
}

func TestCodexTOMLUpsertPreservesOtherTables(t *testing.T) {
	original := `model = "gpt-5"

[mcp_servers.other]
command = "other"

[mcp_servers.dbridge]
command = "old"
args = []

[mcp_servers.dbridge.env]
X = "1"

[profiles.fast]
model = "o4"
`
	out := upsertTOMLServer(original, ServerName, `C:\Program Files\dbridge.exe`, []string{"--mcp", "--no-ssh"})
	for _, want := range []string{`model = "gpt-5"`, "[mcp_servers.other]", "[profiles.fast]", `command = "C:\\Program Files\\dbridge.exe"`, `args = ["--mcp", "--no-ssh"]`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, `command = "old"`) || strings.Contains(out, "[mcp_servers.dbridge.env]") || strings.Count(out, "[mcp_servers.dbridge]") != 1 {
		t.Fatalf("old dbridge table not replaced:\n%s", out)
	}
	if again := upsertTOMLServer(out, ServerName, "x", nil); strings.Count(again, "[mcp_servers.dbridge]") != 1 {
		t.Fatal("upsert is not idempotent")
	}
}

func TestTargetsDetectConfiguredClients(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("CODEX_HOME", filepath.Join(h, ".codex"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	if err := os.MkdirAll(filepath.Join(h, ".codex"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Configure("codex", Options{Executable: "/opt/dbridge"}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, target := range Targets("") {
		if target.ID == "codex" {
			found = true
			if !target.Detected || !target.Configured {
				t.Fatalf("codex not reported as configured: %+v", target)
			}
		}
	}
	if !found {
		t.Fatal("codex target missing")
	}
}
