//go:build e2e

// End-to-end suite against real services. Start them first:
//
//	docker compose -f e2e/docker-compose.yml up -d
//	go test -tags e2e -run TestE2E -v -count=1 .
//
// The suite builds the real App (the same object the desktop UI binds to) in an
// isolated HOME with an in-memory keychain, so the operator's configuration and
// OS keychain are never touched. Agent traffic goes through the real MCP HTTP
// transport with its bearer token.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"oramcp/backend/models"
)

const (
	e2eOracleHost = "127.0.0.1"
	e2eOraclePort = 15210
	e2eOracleUser = "dbridge_e2e"
	e2eOraclePass = "e2e_app_pw"
	e2eOracleSvc  = "FREEPDB1"
	e2eSSHHost    = "127.0.0.1"
	e2eSSHPort    = 12222
	e2eSSHUser    = "e2e"
	e2eSSHPass    = "e2e_ssh_pw"
)

type e2eEnv struct {
	app     *App
	baseURL string
	project string
	nextID  int
}

func newE2EEnv(t *testing.T) *e2eEnv {
	t.Helper()
	keyring.MockInit()
	home := t.TempDir()
	t.Setenv("HOME", home)

	app := NewApp()
	if app.configMgr == nil {
		t.Fatal("configuration manager did not load")
	}
	if !strings.HasPrefix(app.configMgr.Dir(), home) {
		t.Fatalf("config dir %q escaped the isolated HOME %q", app.configMgr.Dir(), home)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	if err := app.mcpServer.StartHTTP(port); err != nil {
		t.Fatalf("StartHTTP: %v", err)
	}
	t.Cleanup(func() {
		_ = app.mcpServer.StopHTTP()
		app.sshMgr.Close()
		if app.memoryMgr != nil {
			app.memoryMgr.CloseAll()
		}
		if app.hardeningStore != nil {
			_ = app.hardeningStore.Close()
		}
	})
	env := &e2eEnv{app: app, baseURL: fmt.Sprintf("http://127.0.0.1:%d", port), project: filepath.Join(home, "repo")}
	if err := os.MkdirAll(env.project, 0o755); err != nil {
		t.Fatal(err)
	}
	waitHTTP(t, env.baseURL+"/health")
	return env
}

func waitHTTP(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get(url); err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("MCP HTTP server did not come up at %s", url)
}

// rpc posts one JSON-RPC request to /mcp and decodes the response.
func (e *e2eEnv) rpc(t *testing.T, token, method string, params interface{}) (int, map[string]interface{}) {
	t.Helper()
	e.nextID++
	body, _ := json.Marshal(map[string]interface{}{"jsonrpc": "2.0", "id": e.nextID, "method": method, "params": params})
	req, _ := http.NewRequest(http.MethodPost, e.baseURL+"/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// tool calls an MCP tool and returns its text and isError flag.
func (e *e2eEnv) tool(t *testing.T, name string, args map[string]interface{}) (string, bool) {
	t.Helper()
	if args == nil {
		args = map[string]interface{}{}
	}
	status, out := e.rpc(t, e.app.httpToken, "tools/call", map[string]interface{}{"name": name, "arguments": args})
	if status != http.StatusOK {
		t.Fatalf("%s: HTTP %d", name, status)
	}
	if rpcErr, ok := out["error"]; ok {
		return fmt.Sprint(rpcErr), true
	}
	result, _ := out["result"].(map[string]interface{})
	isErr, _ := result["isError"].(bool)
	var text strings.Builder
	content, _ := result["content"].([]interface{})
	for _, c := range content {
		if m, ok := c.(map[string]interface{}); ok {
			text.WriteString(fmt.Sprint(m["text"]))
		}
	}
	return text.String(), isErr
}

func (e *e2eEnv) mustTool(t *testing.T, name string, args map[string]interface{}) string {
	t.Helper()
	text, isErr := e.tool(t, name, args)
	if isErr {
		t.Fatalf("%s failed: %s", name, text)
	}
	return text
}

func (e *e2eEnv) mustBlock(t *testing.T, name string, args map[string]interface{}, want string) {
	t.Helper()
	text, isErr := e.tool(t, name, args)
	if !isErr {
		t.Fatalf("%s should have been refused, got: %s", name, text)
	}
	if want != "" && !strings.Contains(strings.ToLower(text), strings.ToLower(want)) {
		t.Fatalf("%s refusal %q does not mention %q", name, text, want)
	}
}

func oracleProfile() models.ConnectionProfile {
	return models.ConnectionProfile{
		ID: "e2e-oracle", Name: "E2E Oracle", Host: e2eOracleHost, Port: e2eOraclePort,
		ServiceName: e2eOracleSvc, Username: e2eOracleUser, Password: e2eOraclePass,
	}
}

func waitForOracle(t *testing.T, app *App) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Minute)
	var last models.ConnectionTestResult
	for time.Now().Before(deadline) {
		last = app.TestConnection(oracleProfile())
		if last.Success {
			return
		}
		time.Sleep(3 * time.Second)
	}
	t.Fatalf("Oracle never became reachable: %s", last.Message)
}

func TestE2E(t *testing.T) {
	env := newE2EEnv(t)
	app := env.app

	t.Run("mcp_http_auth", func(t *testing.T) {
		status, _ := env.rpc(t, "", "tools/list", map[string]interface{}{})
		if status != http.StatusUnauthorized {
			t.Fatalf("request without token: HTTP %d, want 401", status)
		}
		status, _ = env.rpc(t, "wrong-token", "tools/list", map[string]interface{}{})
		if status != http.StatusUnauthorized {
			t.Fatalf("request with a wrong token: HTTP %d, want 401", status)
		}
		status, out := env.rpc(t, app.httpToken, "initialize", map[string]interface{}{
			"protocolVersion": "2025-06-18", "capabilities": map[string]interface{}{},
			"clientInfo": map[string]interface{}{"name": "e2e", "version": "1"},
		})
		if status != http.StatusOK || out["result"] == nil {
			t.Fatalf("initialize: HTTP %d %v", status, out)
		}
		_, out = env.rpc(t, app.httpToken, "tools/list", map[string]interface{}{})
		raw, _ := json.Marshal(out)
		for _, name := range []string{"oracle_query", "oracle_execute_plsql", "ssh_exec", "ssh_list_dir", "mem_save", "hardening_get_rules"} {
			if !strings.Contains(string(raw), `"`+name+`"`) {
				t.Errorf("tools/list does not offer %s", name)
			}
		}
	})

	t.Run("oracle_desktop", func(t *testing.T) {
		waitForOracle(t, app)
		if _, err := app.SaveConnection(oracleProfile()); err != nil {
			t.Fatalf("SaveConnection: %v", err)
		}
		// The password lives in the (mock) keychain, never in config.json.
		cfg, _ := os.ReadFile(filepath.Join(app.configMgr.Dir(), "config.json"))
		if strings.Contains(string(cfg), e2eOraclePass) {
			t.Fatal("Oracle password leaked into config.json")
		}

		setup := `BEGIN
  EXECUTE IMMEDIATE 'CREATE TABLE IF NOT EXISTS E2E_ITEMS (ID NUMBER PRIMARY KEY, NAME VARCHAR2(50) NOT NULL, QTY NUMBER)';
  DELETE FROM E2E_ITEMS;
  FOR i IN 1..5 LOOP
    EXECUTE IMMEDIATE 'INSERT INTO E2E_ITEMS VALUES (:1, :2, :3)' USING i, 'item-' || i, i * 10;
  END LOOP;
  COMMIT;
  DBMS_OUTPUT.PUT_LINE('seeded 5');
END;`
		res, err := app.ExecutePLSQL("e2e-oracle", setup)
		if err != nil {
			t.Fatalf("ExecutePLSQL setup: %v", err)
		}
		if !res.Success || len(res.Output) == 0 || res.Output[0] != "seeded 5" {
			t.Fatalf("PL/SQL DBMS_OUTPUT not captured: %+v", res)
		}

		q, err := app.ExecuteQuery("e2e-oracle", "SELECT ID, NAME, QTY FROM E2E_ITEMS ORDER BY ID;", 3)
		if err != nil {
			t.Fatalf("ExecuteQuery: %v", err)
		}
		if q.RowCount != 3 || len(q.Columns) != 3 {
			t.Fatalf("maxRows not honoured or columns wrong: rows=%d cols=%v", q.RowCount, q.Columns)
		}

		schema, err := app.GetSchemaObjects("e2e-oracle")
		if err != nil {
			t.Fatalf("GetSchemaObjects: %v", err)
		}
		if raw, _ := json.Marshal(schema); !strings.Contains(string(raw), "E2E_ITEMS") {
			t.Fatalf("schema does not list E2E_ITEMS: %s", raw)
		}
		cols, err := app.GetTableSchema("e2e-oracle", "E2E_ITEMS")
		if err != nil || len(cols) != 3 {
			t.Fatalf("GetTableSchema: %v %+v", err, cols)
		}

		bad, err := app.ExecutePLSQL("e2e-oracle", "BEGIN RAISE_APPLICATION_ERROR(-20001, 'boom'); END;")
		if err == nil || bad == nil || bad.Success || !strings.Contains(bad.Error, "boom") {
			t.Fatalf("PL/SQL error not surfaced: %+v %v", bad, err)
		}
	})

	t.Run("oracle_mcp_policy", func(t *testing.T) {
		// A connection is hidden from agents until the operator makes it global.
		text := env.mustTool(t, "oracle_list_connections", nil)
		if strings.Contains(text, "e2e-oracle") {
			t.Fatalf("non-global connection visible to agents: %s", text)
		}
		if err := app.SetConnectionGlobal("e2e-oracle", true); err != nil {
			t.Fatal(err)
		}
		text = env.mustTool(t, "oracle_list_connections", nil)
		if !strings.Contains(text, "e2e-oracle") || strings.Contains(text, e2eOraclePass) {
			t.Fatalf("global connection listing wrong or leaks password: %s", text)
		}

		if text = env.mustTool(t, "oracle_list_tables", nil); !strings.Contains(text, "E2E_ITEMS") {
			t.Fatalf("oracle_list_tables: %s", text)
		}
		if text = env.mustTool(t, "oracle_describe_table", map[string]interface{}{"table_name": "E2E_ITEMS"}); !strings.Contains(text, "QTY") {
			t.Fatalf("oracle_describe_table: %s", text)
		}

		// Oracle refuses a READ ONLY transaction on a table created moments ago
		// (ORA-01466); on a fresh database give it a few seconds to settle.
		queryArgs := map[string]interface{}{"query": "SELECT ID FROM E2E_ITEMS ORDER BY ID", "max_rows": 2}
		text, isErr := env.tool(t, "oracle_query", queryArgs)
		for i := 0; isErr && strings.Contains(text, "ORA-01466") && i < 10; i++ {
			time.Sleep(time.Second)
			text, isErr = env.tool(t, "oracle_query", queryArgs)
		}
		if isErr {
			t.Fatalf("oracle_query: %s", text)
		}
		var qr models.QueryResult
		if err := json.Unmarshal([]byte(text), &qr); err != nil || qr.RowCount != 2 {
			t.Fatalf("oracle_query max_rows=2: %v %s", err, text)
		}

		// Default policy is read_only.
		env.mustBlock(t, "oracle_query", map[string]interface{}{"query": "DELETE FROM E2E_ITEMS"}, "blocked")
		env.mustBlock(t, "oracle_query", map[string]interface{}{"query": "SELECT 1 FROM DUAL; DELETE FROM E2E_ITEMS"}, "")
		env.mustBlock(t, "oracle_query", map[string]interface{}{"query": "SELECT 1 FROM DUAL", "max_rows": -1}, "")
		env.mustBlock(t, "oracle_query", map[string]interface{}{"query": "SELECT 1 FROM DUAL", "max_rows": 0}, "")
		env.mustBlock(t, "oracle_execute_plsql", map[string]interface{}{"block": "BEGIN NULL; END;"}, "")

		// A read-only transaction stops writes even through a function the keyword filter misses.
		if q, err := app.ExecuteQuery("e2e-oracle", "SELECT COUNT(*) AS N FROM E2E_ITEMS", 10); err != nil || fmt.Sprint(q.Rows[0]) == "" {
			t.Fatalf("count after blocked DELETE: %v", err)
		} else if raw, _ := json.Marshal(q.Rows[0]); !strings.Contains(string(raw), "5") {
			t.Fatalf("blocked DELETE changed data: %s", raw)
		}

		// Switching is per agent session and leaves the saved active connection alone.
		text = env.mustTool(t, "oracle_switch_connection", map[string]interface{}{"connection_id": "e2e-oracle"})
		if !strings.Contains(text, "unchanged") {
			t.Fatalf("oracle_switch_connection: %s", text)
		}
		env.mustBlock(t, "oracle_switch_connection", map[string]interface{}{"connection_id": "does-not-exist"}, "not found")

		// Every agent call lands in the tamper-evident MCP trace store (Activity view).
		traces, err := app.ListTraces(models.TraceFilter{Tool: "oracle_query"})
		if err != nil {
			t.Fatalf("ListTraces: %v", err)
		}
		outcomes := map[string]int{}
		for _, tr := range traces {
			outcomes[tr.Outcome]++
			if strings.Contains(tr.Request+tr.Response, e2eOraclePass) {
				t.Fatalf("trace %d leaks the Oracle password", tr.ID)
			}
		}
		if outcomes["success"] == 0 || outcomes["blocked"] == 0 {
			t.Fatalf("trace store missing oracle_query outcomes: %v", outcomes)
		}
		if v, err := app.VerifyTraces(); err != nil || !v.OK {
			t.Fatalf("trace chain does not verify: %v %+v", err, v)
		}
		if v := app.VerifyAuditLog(); !v.OK {
			t.Fatalf("audit chain does not verify: %+v", v)
		}
	})

	t.Run("ssh_desktop_and_mcp", func(t *testing.T) {
		profile := models.SSHProfile{
			ID: "e2e-ssh", Name: "E2E SSH", Host: e2eSSHHost, Port: e2eSSHPort,
			Username: e2eSSHUser, AuthMethod: models.SSHAuthPassword, Password: e2eSSHPass,
			Policy: models.DefaultSSHPolicy(),
		}
		saved, err := app.SaveSSHProfile(profile)
		if err != nil {
			t.Fatalf("SaveSSHProfile: %v", err)
		}
		if saved.Password != "" || !saved.HasPassword {
			t.Fatalf("SSH password not moved to the keychain: %+v", saved)
		}

		// First contact: host key unknown, no authentication attempted.
		var first models.SSHTestResult
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			first = app.TestSSHProfile(*saved)
			if first.HostKeyFingerprint != "" {
				break
			}
			time.Sleep(2 * time.Second)
		}
		if first.HostKeyStatus != "unknown" || first.HostKeyFingerprint == "" || first.Authenticated {
			t.Fatalf("first contact should report an unknown host key without authenticating: %+v", first)
		}
		if _, err := app.TrustSSHHostKey("e2e-ssh", first.HostKeyFingerprint, first.HostKeyAlgorithm); err != nil {
			t.Fatalf("TrustSSHHostKey: %v", err)
		}
		second := app.TestSSHProfile(*saved)
		if !second.Success || !second.Authenticated || second.HostKeyStatus != "trusted" {
			t.Fatalf("test after trusting: %+v", second)
		}

		// Operator file manager (not subject to agent policy).
		dir := "/config/e2e-files"
		_ = app.SSHFilesDelete("e2e-ssh", dir, true)
		if _, err := app.SSHFilesMkdir("e2e-ssh", dir, true); err != nil {
			t.Fatalf("SSHFilesMkdir: %v", err)
		}
		if _, err := app.SSHFilesWriteText("e2e-ssh", dir+"/notes.txt", "hello from e2e\n", false); err != nil {
			t.Fatalf("SSHFilesWriteText: %v", err)
		}
		if _, err := app.SSHFilesWriteText("e2e-ssh", dir+"/notes.txt", "again", false); err == nil {
			t.Fatal("write without overwrite replaced an existing file")
		}
		read, err := app.SSHFilesReadText("e2e-ssh", dir+"/notes.txt")
		if err != nil || !strings.Contains(fmt.Sprint(read["content"]), "hello from e2e") {
			t.Fatalf("SSHFilesReadText: %v %v", err, read)
		}
		if _, err := app.SSHFilesRename("e2e-ssh", dir+"/notes.txt", dir+"/renamed.txt", false); err != nil {
			t.Fatalf("SSHFilesRename: %v", err)
		}
		listing, err := app.SSHFilesList("e2e-ssh", dir)
		if err != nil || len(listing.Entries) != 1 || listing.Entries[0].Name != "renamed.txt" {
			t.Fatalf("SSHFilesList: %v %+v", err, listing)
		}

		// Agents see nothing until the host is enabled for MCP and visible.
		if text, _ := env.tool(t, "ssh_list_hosts", nil); strings.Contains(text, "e2e-ssh") {
			t.Fatalf("host visible to agents before being enabled: %s", text)
		}
		if _, err := app.SetSSHProfileMCPEnabled("e2e-ssh", true); err != nil {
			t.Fatal(err)
		}
		if err := app.SetSSHGlobal("e2e-ssh", true); err != nil {
			t.Fatal(err)
		}
		text := env.mustTool(t, "ssh_list_hosts", nil)
		if !strings.Contains(text, "e2e-ssh") || strings.Contains(text, e2eSSHPass) {
			t.Fatalf("ssh_list_hosts wrong or leaks password: %s", text)
		}

		host := map[string]interface{}{"host": "e2e-ssh"}
		with := func(kv ...interface{}) map[string]interface{} {
			m := map[string]interface{}{"host": "e2e-ssh"}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i].(string)] = kv[i+1]
			}
			return m
		}
		_ = host
		if text = env.mustTool(t, "ssh_exec", with("command", "whoami")); !strings.Contains(text, e2eSSHUser) {
			t.Fatalf("ssh_exec whoami: %s", text)
		}
		env.mustBlock(t, "ssh_exec", with("command", "touch /config/e2e-files/agent.txt"), "")
		env.mustBlock(t, "ssh_exec", with("command", "cat /etc/hostname; id"), "")
		env.mustBlock(t, "ssh_exec", with("command", "rm -rf /"), "")

		if text = env.mustTool(t, "ssh_read_file", with("path", dir+"/renamed.txt")); !strings.Contains(text, "hello from e2e") {
			t.Fatalf("ssh_read_file: %s", text)
		}
		if text = env.mustTool(t, "ssh_list_dir", with("path", dir)); !strings.Contains(text, "renamed.txt") {
			t.Fatalf("ssh_list_dir: %s", text)
		}
		// Default policy: agents may read, not write or transfer.
		env.mustBlock(t, "ssh_write_file", with("path", dir+"/agent.txt", "content", "x"), "")
		env.mustBlock(t, "ssh_delete", with("path", dir+"/renamed.txt"), "")
		env.mustBlock(t, "ssh_download", with("path", dir+"/renamed.txt", "local_path", "out.txt", "project_path", env.project), "")

		// Revoking MCP access hides the host again.
		if _, err := app.SetSSHProfileMCPEnabled("e2e-ssh", false); err != nil {
			t.Fatal(err)
		}
		env.mustBlock(t, "ssh_exec", with("command", "whoami"), "")

		if err := app.SSHFilesDelete("e2e-ssh", dir, true); err != nil {
			t.Fatalf("SSHFilesDelete: %v", err)
		}
	})

	t.Run("knowledge_mcp", func(t *testing.T) {
		p := map[string]interface{}{"project_path": env.project}
		save := map[string]interface{}{
			"project_path": env.project, "title": "E2E decision", "type": "decision",
			"content": "**What** e2e works <private>sk-secret-123</private>", "topic_key": "e2e/decision",
		}
		env.mustTool(t, "mem_save", save)
		save["content"] = "**What** e2e works, revised"
		if text := env.mustTool(t, "mem_save", save); !strings.Contains(text, "updated") {
			t.Fatalf("same topic_key should update: %s", text)
		}
		if text := env.mustTool(t, "mem_search", map[string]interface{}{"project_path": env.project, "query": "revised"}); !strings.Contains(text, "E2E decision") {
			t.Fatalf("mem_search: %s", text)
		}
		ctxText := env.mustTool(t, "mem_context", p)
		if !strings.Contains(ctxText, "E2E decision") {
			t.Fatalf("mem_context: %s", ctxText)
		}
		dbFiles, _ := filepath.Glob(filepath.Join(env.project, ".dbridge", "*"))
		for _, f := range dbFiles {
			if data, err := os.ReadFile(f); err == nil && bytes.Contains(data, []byte("sk-secret-123")) {
				t.Fatalf("private content persisted unredacted in %s", f)
			}
		}
		env.mustTool(t, "hardening_get_rules", p)
	})
}
