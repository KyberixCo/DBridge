package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"oramcp/backend/audit"
	"oramcp/backend/hardening"
	"oramcp/backend/models"
	"oramcp/backend/storage"
)

type ctxFixture struct {
	server  *MCPServer
	cfg     *storage.ConfigManager
	ora     *testOracle
	ssh     *fakeSSH
	hard    *hardening.Store
	ws      hardening.Workspace
	inProj  string // repository inside the project
	loose   string // repository outside any project
	project string
}

func mkGitDir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(path, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// newCtxFixture builds connections g1 (global), p1 (linked to the project) and
// x1 (visible nowhere), SSH hosts gh (global), ph (linked) and xh (nowhere).
func newCtxFixture(t *testing.T, defaultConn string) ctxFixture {
	t.Helper()
	keyring.MockInit()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	cfg, err := storage.NewConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"g1", "p1", "x1"} {
		if err := cfg.SaveConnection(models.ConnectionProfile{ID: id, Name: id + "-name", Username: id + "-user", Host: "db-" + id}); err != nil {
			t.Fatal(err)
		}
	}
	if err := cfg.SetConnectionGlobal("g1", true); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"gh", "ph", "xh"} {
		if _, err := cfg.SaveSSHProfile(models.SSHProfile{ID: id, Name: id + "-name", Host: "10.0.0." + id, Port: 22, Username: "ops", AuthMethod: models.SSHAuthPassword, Password: "pw", Policy: models.DefaultSSHPolicy()}); err != nil {
			t.Fatal(err)
		}
		if _, err := cfg.TrustSSHHostKey(id, "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG", "ssh-ed25519"); err != nil {
			t.Fatal(err)
		}
		if _, err := cfg.SetSSHMCPEnabled(id, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := cfg.SetSSHGlobal("gh", true); err != nil {
		t.Fatal(err)
	}

	base := t.TempDir()
	project := filepath.Join(base, "shop")
	inProj := mkGitDir(t, filepath.Join(project, "api"))
	loose := mkGitDir(t, filepath.Join(base, "loose"))
	hard, err := hardening.Open(filepath.Join(base, "hardening.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hard.Close() })
	ws, err := hard.SaveWorkspace(hardening.Workspace{
		Name: "Shop", Roots: []string{project},
		ConnectionIDs: []string{"p1"}, SSHProfileIDs: []string{"ph"}, DefaultConnectionID: defaultConn,
	})
	if err != nil {
		t.Fatal(err)
	}

	ora := &testOracle{}
	s := NewMCPServer(cfg, ora, audit.NewAuditManager(100))
	exec := &fakeSSH{}
	s.SetSSHExecutor(exec)
	s.AttachKnowledge(nil, hard)
	s.getwd = func() (string, error) { return loose, nil }
	return ctxFixture{server: s, cfg: cfg, ora: ora, ssh: exec, hard: hard, ws: ws, inProj: inProj, loose: loose, project: project}
}

func ids(t *testing.T, text, key, field string) []string {
	t.Helper()
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		t.Fatalf("not an object: %s", text)
	}
	var items []map[string]interface{}
	if err := json.Unmarshal(parsed[key], &items); err != nil {
		t.Fatalf("no %s list: %s", key, text)
	}
	out := []string{}
	for _, it := range items {
		out = append(out, it[field].(string))
	}
	return out
}

func sameSet(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	seen := map[string]bool{}
	for _, g := range got {
		seen[g] = true
	}
	for _, w := range want {
		if !seen[w] {
			return false
		}
	}
	return true
}

func TestContextListConnectionsFiltered(t *testing.T) {
	f := newCtxFixture(t, "")
	text, isErr := call(t, f.server, "oracle_list_connections", map[string]interface{}{"project_path": f.inProj})
	if isErr || !sameSet(ids(t, text, "connections", "id"), "g1", "p1") || strings.Contains(text, "x1") {
		t.Fatalf("project context: %s", text)
	}
	if !strings.Contains(text, "project:"+f.ws.ID) || !strings.Contains(text, "Shop") {
		t.Fatalf("context missing from result: %s", text)
	}
	text, isErr = call(t, f.server, "oracle_list_connections", map[string]interface{}{"project_path": f.loose})
	if isErr || !sameSet(ids(t, text, "connections", "id"), "g1") || strings.Contains(text, `"p1"`) || strings.Contains(text, "x1") {
		t.Fatalf("outside project: %s", text)
	}
	if !strings.Contains(text, `"global"`) {
		t.Fatalf("global context key missing: %s", text)
	}
}

func queryIn(t *testing.T, f ctxFixture, path string) (string, bool) {
	t.Helper()
	f.ora.queryProfile = ""
	return call(t, f.server, "oracle_query", map[string]interface{}{"query": "SELECT 1 FROM dual", "project_path": path})
}

func TestContextProjectDefaultConnectionIsUsed(t *testing.T) {
	f := newCtxFixture(t, "p1")
	if text, isErr := queryIn(t, f, f.inProj); isErr || f.ora.queryProfile != "p1" {
		t.Fatalf("expected p1, got %q (%s)", f.ora.queryProfile, text)
	}
}

func TestContextGlobalActiveUsedWhenVisible(t *testing.T) {
	f := newCtxFixture(t, "")
	if err := f.cfg.SetActiveConnection("g1"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{f.inProj, f.loose} {
		if text, isErr := queryIn(t, f, path); isErr || f.ora.queryProfile != "g1" {
			t.Fatalf("%s: expected g1, got %q (%s)", path, f.ora.queryProfile, text)
		}
	}
}

func TestContextInvisibleActiveConnectionIsNeverUsed(t *testing.T) {
	f := newCtxFixture(t, "")
	if err := f.cfg.SetActiveConnection("x1"); err != nil {
		t.Fatal(err)
	}
	text, isErr := queryIn(t, f, f.loose)
	if !isErr || f.ora.queryProfile != "" || !strings.Contains(text, "global") || !strings.Contains(strings.ToLower(text), "link a connection") {
		t.Fatalf("global context: profile=%q text=%s", f.ora.queryProfile, text)
	}
	text, isErr = queryIn(t, f, f.inProj)
	if !isErr || f.ora.queryProfile != "" || !strings.Contains(text, "Shop") {
		t.Fatalf("project context: profile=%q text=%s", f.ora.queryProfile, text)
	}
	for _, tool := range []string{"oracle_list_tables", "oracle_describe_table"} {
		args := map[string]interface{}{"project_path": f.loose}
		if tool == "oracle_describe_table" {
			args["table_name"] = "EMP"
		}
		if text, isErr := call(t, f.server, tool, args); !isErr || !strings.Contains(text, "global") {
			t.Fatalf("%s: %s", tool, text)
		}
	}
}

func TestContextSwitchAppliesToThatContextOnly(t *testing.T) {
	f := newCtxFixture(t, "")
	if err := f.cfg.SetActiveConnection("g1"); err != nil {
		t.Fatal(err)
	}
	text, isErr := call(t, f.server, "oracle_switch_connection", map[string]interface{}{"connection_id": "p1-name", "project_path": f.inProj})
	if isErr || !strings.Contains(text, "this context") {
		t.Fatalf("switch: %s", text)
	}
	if queryIn(t, f, f.inProj); f.ora.queryProfile != "p1" {
		t.Fatalf("project context should use p1, got %q", f.ora.queryProfile)
	}
	if queryIn(t, f, f.loose); f.ora.queryProfile != "g1" {
		t.Fatalf("global context must be unaffected, got %q", f.ora.queryProfile)
	}
	if got := f.cfg.GetConfig().ActiveConnectionID; got != "g1" {
		t.Fatalf("persisted active connection changed to %q", got)
	}
	text, _ = call(t, f.server, "oracle_list_connections", map[string]interface{}{"project_path": f.inProj})
	var parsed struct {
		Connections []struct {
			ID       string `json:"id"`
			IsActive bool   `json:"isActive"`
		} `json:"connections"`
	}
	_ = json.Unmarshal([]byte(text), &parsed)
	for _, c := range parsed.Connections {
		if c.IsActive != (c.ID == "p1") {
			t.Fatalf("isActive wrong in project context: %s", text)
		}
	}
}

func TestContextSwitchToInvisibleLooksLikeNotFound(t *testing.T) {
	f := newCtxFixture(t, "")
	run := func(target, path string) string {
		text, isErr := call(t, f.server, "oracle_switch_connection", map[string]interface{}{"connection_id": target, "project_path": path})
		if !isErr {
			t.Fatalf("switch to %q succeeded: %s", target, text)
		}
		return strings.ReplaceAll(text, target, "<T>")
	}
	missing := run("nope", f.inProj)
	for _, target := range []string{"x1", "X1-NAME"} {
		if got := run(target, f.inProj); got != missing {
			t.Fatalf("invisible %q leaks: %q vs %q", target, got, missing)
		}
	}
	// A project-linked connection is invisible outside its project.
	if got := run("p1", f.loose); got != missing {
		t.Fatalf("linked connection leaks outside project: %q", got)
	}
	if queryIn(t, f, f.inProj); f.ora.queryProfile == "x1" || f.ora.queryProfile == "p1" {
		t.Fatalf("failed switch changed selection to %q", f.ora.queryProfile)
	}
}

func TestContextSSHHostsFiltered(t *testing.T) {
	f := newCtxFixture(t, "")
	text, isErr := call(t, f.server, "ssh_list_hosts", map[string]interface{}{"project_path": f.inProj})
	if isErr || !sameSet(ids(t, text, "hosts", "id"), "gh", "ph") {
		t.Fatalf("project hosts: %s", text)
	}
	text, isErr = call(t, f.server, "ssh_list_hosts", map[string]interface{}{"project_path": f.loose})
	if isErr || !sameSet(ids(t, text, "hosts", "id"), "gh") {
		t.Fatalf("global hosts: %s", text)
	}
}

func TestContextSSHInvisibleHostRefusedLikeMissing(t *testing.T) {
	f := newCtxFixture(t, "")
	run := func(host, path string) string {
		text, isErr := call(t, f.server, "ssh_exec", map[string]interface{}{"host": host, "command": "df -h", "project_path": path})
		if !isErr {
			t.Fatalf("ssh_exec on %q succeeded: %s", host, text)
		}
		return strings.ReplaceAll(text, host, "<H>")
	}
	missing := run("nope", f.inProj)
	for _, host := range []string{"xh", "XH-NAME"} {
		if got := run(host, f.inProj); got != missing {
			t.Fatalf("invisible host %q leaks: %q vs %q", host, got, missing)
		}
	}
	if got := run("ph", f.loose); got != missing {
		t.Fatalf("linked host leaks outside project: %q", got)
	}
	if len(f.ssh.commands) != 0 {
		t.Fatalf("command reached an invisible host: %v", f.ssh.commands)
	}
	if text, isErr := call(t, f.server, "ssh_exec", map[string]interface{}{"host": "ph-name", "command": "df -h", "project_path": f.inProj}); isErr {
		t.Fatalf("linked host refused in its project: %s", text)
	}
	if text, isErr := call(t, f.server, "ssh_read_file", map[string]interface{}{"host": "xh", "path": "/etc/hosts", "project_path": f.inProj}); !isErr || len(f.ssh.commands) != 1 {
		t.Fatalf("ssh_read_file reached invisible host: %s", text)
	}
}

func TestContextNilHardeningStoreIsGlobalOnly(t *testing.T) {
	f := newCtxFixture(t, "p1")
	f.server.AttachKnowledge(nil, nil)
	text, _ := call(t, f.server, "oracle_list_connections", map[string]interface{}{"project_path": f.inProj})
	if !sameSet(ids(t, text, "connections", "id"), "g1") {
		t.Fatalf("connections: %s", text)
	}
	text, _ = call(t, f.server, "ssh_list_hosts", map[string]interface{}{"project_path": f.inProj})
	if !sameSet(ids(t, text, "hosts", "id"), "gh") {
		t.Fatalf("hosts: %s", text)
	}
}

func TestContextInspectionModeStaysPinned(t *testing.T) {
	f := newCtxFixture(t, "")
	if err := f.server.ConfigureInspection("x1"); err != nil {
		t.Fatal(err)
	}
	if text, isErr := call(t, f.server, "oracle_query", map[string]interface{}{"query": "SELECT 1 FROM dual"}); isErr || f.ora.queryProfile != "x1" {
		t.Fatalf("inspection pin ignored: %q %s", f.ora.queryProfile, text)
	}
	for _, tool := range f.server.getToolsList() {
		if _, ok := tool.InputSchema.(map[string]interface{})["properties"].(map[string]interface{})["project_path"]; ok && strings.HasPrefix(tool.Name, "oracle_") {
			t.Fatalf("inspection schema of %s changed", tool.Name)
		}
	}
}

func TestContextToolsAcceptProjectPath(t *testing.T) {
	f := newCtxFixture(t, "")
	for _, tool := range f.server.getToolsList() {
		if !strings.HasPrefix(tool.Name, "oracle_") && !strings.HasPrefix(tool.Name, "ssh_") {
			continue
		}
		props := tool.InputSchema.(map[string]interface{})["properties"].(map[string]interface{})
		if _, ok := props["project_path"]; !ok {
			t.Errorf("%s has no project_path", tool.Name)
		}
	}
}

func TestContextResourcesUseServerWorkingContext(t *testing.T) {
	f := newCtxFixture(t, "p1")
	f.server.getwd = func() (string, error) { return f.inProj, nil }
	resources, err := f.server.getResourcesList(context.Background())
	if err != nil || len(resources) == 0 || !strings.Contains(resources[0]["uri"].(string), "p1-user") {
		t.Fatalf("project cwd resources: %v %v", resources, err)
	}
	f.server.getwd = func() (string, error) { return f.loose, nil }
	if err := f.cfg.SetActiveConnection("x1"); err != nil {
		t.Fatal(err)
	}
	resources, err = f.server.getResourcesList(context.Background())
	if err != nil || len(resources) != 0 {
		t.Fatalf("invisible active connection leaked resources: %v %v", resources, err)
	}
}
