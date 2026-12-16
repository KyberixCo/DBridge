package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"oramcp/backend/audit"
	"oramcp/backend/models"
	"oramcp/backend/sshbridge"
	"oramcp/backend/storage"
)

type fakeSSH struct {
	commands []string
	creds    sshbridge.Credentials
}

func (f *fakeSSH) Exec(_ context.Context, _ models.SSHProfile, c sshbridge.Credentials, cmd string) (*sshbridge.ExecResult, error) {
	f.commands = append(f.commands, cmd)
	f.creds = c
	return &sshbridge.ExecResult{Stdout: "ok\n", StdoutBytes: 3}, nil
}

func sshTestServer(t *testing.T) (*MCPServer, *fakeSSH, *storage.ConfigManager, *audit.AuditManager) {
	t.Helper()
	keyring.MockInit()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	cfg, err := storage.NewConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	p := models.SSHProfile{ID: "web", Name: "web-01", Host: "10.0.0.5", Port: 22, Username: "ops", AuthMethod: models.SSHAuthPassword, Password: "hunter2", Policy: models.DefaultSSHPolicy()}
	if _, err := cfg.SaveSSHProfile(p); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.SetSSHMCPEnabled("web", true); err == nil {
		t.Fatal("MCP access enabled before trusting the host key")
	}
	if _, err := cfg.TrustSSHHostKey("web", "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG", "ssh-ed25519"); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.SetSSHMCPEnabled("web", true); err != nil {
		t.Fatal(err)
	}
	// Hosts are only visible to agents outside a project when marked global.
	if err := cfg.SetSSHGlobal("web", true); err != nil {
		t.Fatal(err)
	}
	aud := audit.NewAuditManager(100)
	s := NewMCPServer(cfg, &testOracle{}, aud)
	exec := &fakeSSH{}
	s.SetSSHExecutor(exec)
	return s, exec, cfg, aud
}

func call(t *testing.T, s *MCPServer, name string, args map[string]interface{}) (string, bool) {
	t.Helper()
	params, _ := json.Marshal(map[string]interface{}{"name": name, "arguments": args})
	resp := s.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":`+string(params)+`}`), "test")
	var parsed struct {
		Result struct {
			Content []struct{ Text string } `json:"content"`
			IsError bool                    `json:"isError"`
		} `json:"result"`
		Error *RPCError `json:"error"`
	}
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Error != nil {
		return parsed.Error.Message, true
	}
	return parsed.Result.Content[0].Text, parsed.Result.IsError
}

func TestSSHToolsEnforcePolicyAndHideSecrets(t *testing.T) {
	s, exec, cfg, aud := sshTestServer(t)

	text, isErr := call(t, s, "ssh_list_hosts", nil)
	if isErr || !strings.Contains(text, "web-01") || strings.Contains(text, "hunter2") {
		t.Fatalf("list hosts: %s", text)
	}
	if text, isErr = call(t, s, "ssh_exec", map[string]interface{}{"command": "df -h"}); isErr {
		t.Fatalf("allowed command failed: %s", text)
	}
	if exec.creds.Password != "hunter2" || exec.commands[0] != "df -h" {
		t.Fatalf("executor got %+v %v", exec.creds, exec.commands)
	}
	if text, isErr = call(t, s, "ssh_exec", map[string]interface{}{"host": "web-01", "command": "rm -rf /var/www"}); !isErr || !strings.Contains(text, "SECURITY BLOCKED") {
		t.Fatalf("destructive command not blocked: %s", text)
	}
	if text, isErr = call(t, s, "ssh_read_file", map[string]interface{}{"path": "/home/ops/.ssh/id_rsa"}); !isErr {
		t.Fatalf("key file read allowed: %s", text)
	}
	if _, isErr = call(t, s, "ssh_read_file", map[string]interface{}{"path": "/etc/hosts", "max_bytes": 100}); isErr {
		t.Fatal("file read failed")
	}
	if got := exec.commands[len(exec.commands)-1]; got != "head -c 101 -- '/etc/hosts'" {
		t.Fatalf("unexpected read command %q", got)
	}
	if _, isErr = call(t, s, "ssh_exec", map[string]interface{}{"host": "db-01", "command": "ls"}); !isErr {
		t.Fatal("unknown host accepted")
	}

	entries := aud.GetEntries()
	if len(entries) < 4 {
		t.Fatalf("calls not audited: %d", len(entries))
	}
	for _, e := range entries {
		if e.Kind != "ssh" || e.Hash == "" {
			t.Fatalf("unexpected audit entry %+v", e)
		}
	}

	// Revocation from the UI applies immediately.
	if _, err := cfg.SetSSHMCPEnabled("web", false); err != nil {
		t.Fatal(err)
	}
	if text, isErr = call(t, s, "ssh_exec", map[string]interface{}{"command": "df -h"}); !isErr {
		t.Fatalf("disabled host still reachable: %s", text)
	}
}

func TestSSHToolsHiddenInInspectionAndNoSSH(t *testing.T) {
	s, _, _, _ := sshTestServer(t)
	has := func() bool {
		for _, tool := range s.getToolsList() {
			if strings.HasPrefix(tool.Name, "ssh_") {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Fatal("ssh tools missing")
	}
	s.DisableSSH()
	if has() {
		t.Fatal("--no-ssh did not hide tools")
	}
	if _, isErr := call(t, s, "ssh_exec", map[string]interface{}{"command": "ls"}); !isErr {
		t.Fatal("hidden tool callable")
	}
}

func TestHTTPTransportRequiresTokenAndLocalOrigin(t *testing.T) {
	s := NewMCPServer(nil, &testOracle{}, audit.NewAuditManager(10))
	s.SetHTTPToken("t0ken")
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", s.requireAuth(s.handleDirectMCP))
	handler := s.guardLocal(mux)
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	do := func(host, origin, auth string) int {
		req := httptest.NewRequest(http.MethodPost, "http://"+host+"/mcp", strings.NewReader(ping))
		req.Host = host
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := do("127.0.0.1:8085", "", "t0ken"); code != http.StatusOK {
		t.Fatalf("valid request rejected: %d", code)
	}
	if code := do("127.0.0.1:8085", "", ""); code != http.StatusUnauthorized {
		t.Fatalf("missing token accepted: %d", code)
	}
	if code := do("127.0.0.1:8085", "", "wrong"); code != http.StatusUnauthorized {
		t.Fatalf("wrong token accepted: %d", code)
	}
	if code := do("evil.example:8085", "", "t0ken"); code != http.StatusForbidden {
		t.Fatalf("DNS-rebinding host accepted: %d", code)
	}
	if code := do("localhost:8085", "https://evil.example", "t0ken"); code != http.StatusForbidden {
		t.Fatalf("foreign origin accepted: %d", code)
	}
	if code := do("localhost:8085", "http://localhost:6274", "t0ken"); code != http.StatusOK {
		t.Fatalf("local inspector origin rejected: %d", code)
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	req.Header.Set("Authorization", "Bearer t0ken")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("notification should return 202, got %d", rec.Code)
	}
}

func TestCapabilitiesResource(t *testing.T) {
	s, _, _, _ := sshTestServer(t)
	resp := s.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"dbridge://capabilities"}}`), "test")
	if !strings.Contains(string(resp), "ssh_exec") || !strings.Contains(string(resp), "web-01") || strings.Contains(string(resp), "hunter2") {
		t.Fatalf("capabilities: %s", resp)
	}
}
