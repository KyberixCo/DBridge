package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"oramcp/backend/audit"
	"oramcp/backend/hardening"
	"oramcp/backend/memory"
)

type knowledgeFixture struct {
	server  *MCPServer
	audit   *audit.AuditManager
	project string
	hard    *hardening.Store
}

func newKnowledgeFixture(t *testing.T) knowledgeFixture {
	t.Helper()
	base := t.TempDir()
	project := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(project, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	mem := memory.NewManager(filepath.Join(base, "registry.json"))
	t.Cleanup(mem.CloseAll)
	hard, err := hardening.Open(filepath.Join(base, "hardening.db"))
	if err != nil {
		t.Fatalf("open hardening: %v", err)
	}
	t.Cleanup(func() { _ = hard.Close() })

	aud := audit.NewAuditManager(100)
	srv := NewMCPServer(nil, nil, aud)
	srv.AttachKnowledge(mem, hard)
	srv.getwd = func() (string, error) { return os.UserHomeDir() }
	return knowledgeFixture{server: srv, audit: aud, project: project, hard: hard}
}

// call invokes a tool through the public JSON-RPC entry point and returns its text and isError flag.
func (f knowledgeFixture) call(t *testing.T, name string, args map[string]interface{}) (string, bool) {
	t.Helper()
	payload, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]interface{}{"name": name, "arguments": args},
	})
	raw := f.server.ProcessJSONRPC(context.Background(), payload, "test")
	var resp struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
		Error *RPCError `json:"error"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("decode %s response: %v (%s)", name, err, raw)
	}
	if resp.Error != nil || len(resp.Result.Content) == 0 {
		t.Fatalf("%s: unexpected response %s", name, raw)
	}
	return resp.Result.Content[0].Text, resp.Result.IsError
}

func TestInitializeReturnsKnowledgeInstructions(t *testing.T) {
	f := newKnowledgeFixture(t)
	raw := f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`), "test")
	var resp struct {
		Result struct {
			Instructions string `json:"instructions"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"hardening_get_rules", "mem_context", "project_path"} {
		if !strings.Contains(resp.Result.Instructions, want) {
			t.Errorf("instructions missing %q", want)
		}
	}
}

func TestToolsListExposesKnowledgeToolsButNoRuleMutation(t *testing.T) {
	f := newKnowledgeFixture(t)
	raw := f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`), "test")
	var resp struct {
		Result struct {
			Tools []ToolDefinition `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range resp.Result.Tools {
		names[tool.Name] = true
		if strings.HasPrefix(tool.Name, "hardening_") && tool.Name != "hardening_get_rules" {
			t.Errorf("agents must not get hardening mutation tool %q", tool.Name)
		}
	}
	want := []string{
		"oracle_query", "hardening_get_rules", "mem_current_project", "mem_save", "mem_search", "mem_get",
		"mem_context", "mem_update", "mem_delete", "mem_session_start", "mem_session_end", "mem_judge", "mem_save_prompt",
	}
	for _, name := range want {
		if !names[name] {
			t.Errorf("tools/list missing %q", name)
		}
	}
}

func TestMemoryToolsRoundTrip(t *testing.T) {
	f := newKnowledgeFixture(t)
	sub := filepath.Join(f.project, "internal", "pkg")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	text, isErr := f.call(t, "mem_save", map[string]interface{}{
		"project_path": sub,
		"title":        "Optimistic locking in checkout",
		"type":         "decision",
		"topic_key":    "architecture/checkout-concurrency",
		"content":      "**What** use version column. Token <private>s3cr3t-token</private>",
	})
	if isErr {
		t.Fatalf("mem_save error: %s", text)
	}
	var saved struct {
		ID     int64  `json:"id"`
		Action string `json:"action"`
	}
	if err := json.Unmarshal([]byte(text), &saved); err != nil || saved.ID == 0 || saved.Action != "created" {
		t.Fatalf("unexpected mem_save result: %s", text)
	}

	// The memory lives at the repository root, not in the subfolder.
	if _, err := os.Stat(filepath.Join(f.project, ".dbridge", "memory.db")); err != nil {
		t.Fatalf("memory db not created at project root: %v", err)
	}

	text, isErr = f.call(t, "mem_search", map[string]interface{}{"project_path": f.project, "query": "locking checkout"})
	if isErr || !strings.Contains(text, "Optimistic locking") {
		t.Fatalf("mem_search did not find the memory: %s", text)
	}

	text, isErr = f.call(t, "mem_get", map[string]interface{}{"project_path": f.project, "id": float64(saved.ID)})
	if isErr || !strings.Contains(text, "[REDACTED]") || strings.Contains(text, "s3cr3t-token") {
		t.Fatalf("mem_get must return redacted content: %s", text)
	}

	text, isErr = f.call(t, "mem_context", map[string]interface{}{"project_path": f.project})
	if isErr || !strings.Contains(text, "Optimistic locking") {
		t.Fatalf("mem_context missing memory: %s", text)
	}

	if text, isErr = f.call(t, "mem_delete", map[string]interface{}{"project_path": f.project, "id": float64(saved.ID)}); isErr {
		t.Fatalf("mem_delete error: %s", text)
	}
	text, _ = f.call(t, "mem_search", map[string]interface{}{"project_path": f.project, "query": "locking checkout"})
	if strings.Contains(text, "Optimistic locking") {
		t.Fatalf("soft-deleted memory still searchable: %s", text)
	}

	entries := f.audit.GetEntries()
	if len(entries) == 0 || !strings.HasPrefix(entries[0].ToolName, "mem_") {
		t.Fatalf("knowledge tool calls must be audited, got %+v", entries)
	}
}

func TestMemorySessionLifecycleThroughTools(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.call(t, "mem_session_start", map[string]interface{}{"project_path": f.project, "session_id": "s-1"})
	if isErr {
		t.Fatalf("mem_session_start: %s", text)
	}
	if text, isErr = f.call(t, "mem_session_end", map[string]interface{}{"project_path": f.project, "session_id": "s-1", "summary": "## Goal\nship"}); isErr {
		t.Fatalf("mem_session_end: %s", text)
	}
	if _, isErr = f.call(t, "mem_session_end", map[string]interface{}{"project_path": f.project, "session_id": "s-1", "summary": "again"}); !isErr {
		t.Fatal("ending an ended session must fail")
	}
}

func TestMemoryToolsRequireProjectWhenCwdIsHome(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.call(t, "mem_save", map[string]interface{}{"title": "t", "type": "decision", "content": "c"})
	if !isErr || !strings.Contains(text, "project_path") {
		t.Fatalf("expected an error asking for project_path, got %q", text)
	}
}

func TestHardeningGetRulesMergesScopes(t *testing.T) {
	f := newKnowledgeFixture(t)
	mustRule := func(r hardening.Rule) hardening.Rule {
		t.Helper()
		saved, err := f.hard.SaveRule(r)
		if err != nil {
			t.Fatalf("save rule %q: %v", r.Title, err)
		}
		return saved
	}
	mustRule(hardening.Rule{Scope: "global", Title: "Use conventional commits", Content: "feat/fix/chore", Severity: "must", Enabled: true})
	mustRule(hardening.Rule{Scope: "global", Key: "tests", Title: "Generic testing rule", Content: "write tests", Severity: "should", Enabled: true})
	mustRule(hardening.Rule{Scope: "path", Path: f.project, Key: "tests", Title: "Repo testing rule", Content: "go test ./... must pass", Severity: "must", Enabled: true})
	mustRule(hardening.Rule{Scope: "path", Path: filepath.Join(filepath.Dir(f.project), "other"), Title: "Other repo rule", Content: "x", Enabled: true})

	text, isErr := f.call(t, "hardening_get_rules", map[string]interface{}{"project_path": f.project})
	if isErr {
		t.Fatalf("hardening_get_rules: %s", text)
	}
	for _, want := range []string{"Use conventional commits", "Repo testing rule"} {
		if !strings.Contains(text, want) {
			t.Errorf("rules output missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"Generic testing rule", "Other repo rule"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("rules output must not contain %q:\n%s", unwanted, text)
		}
	}

	text, isErr = f.call(t, "hardening_get_rules", map[string]interface{}{"project_path": f.project, "format": "json"})
	var eff hardening.Effective
	if isErr || json.Unmarshal([]byte(text), &eff) != nil || len(eff.Rules) != 2 {
		t.Fatalf("json format: %s", text)
	}
}

func TestHardeningGetRulesWithoutProjectWarns(t *testing.T) {
	f := newKnowledgeFixture(t)
	if _, err := f.hard.SaveRule(hardening.Rule{Scope: "global", Title: "Global rule", Content: "always", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	text, isErr := f.call(t, "hardening_get_rules", map[string]interface{}{})
	if isErr || !strings.Contains(text, "WARNING") || !strings.Contains(text, "Global rule") {
		t.Fatalf("expected warning plus global rules, got: %s", text)
	}
}

func TestKnowledgeToolsUnavailableWithoutServices(t *testing.T) {
	srv := NewMCPServer(nil, nil, audit.NewAuditManager(10))
	f := knowledgeFixture{server: srv}
	for _, name := range []string{"mem_search", "hardening_get_rules"} {
		args := map[string]interface{}{"project_path": t.TempDir()}
		if name == "mem_search" {
			args["query"] = "x"
		}
		text, isErr := f.call(t, name, args)
		if !isErr || !strings.Contains(text, "not available") {
			t.Errorf("%s: expected unavailable error, got %s", name, fmt.Sprint(text))
		}
	}
}

func TestUnknownKnowledgeToolDoesNotCreateMemory(t *testing.T) {
	f := newKnowledgeFixture(t)
	payload := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"mem_bogus","arguments":{"project_path":"` + f.project + `"}}}`)
	raw := string(f.server.ProcessJSONRPC(context.Background(), payload, "test"))
	if !strings.Contains(raw, "unknown or unavailable tool") {
		t.Fatalf("expected unknown tool error, got %s", raw)
	}
	if _, err := os.Stat(filepath.Join(f.project, ".dbridge")); !os.IsNotExist(err) {
		t.Fatal("unknown tool must not create .dbridge")
	}
}

func TestAuditSummaryRedactsPrivateAndKeepsUTF8(t *testing.T) {
	got := auditSummary("mem_save", map[string]interface{}{"title": "key <private>hunter2</private> " + strings.Repeat("é", 400)})
	if strings.Contains(got, "hunter2") {
		t.Fatalf("audit leaks private text: %s", got)
	}
	if !utf8.ValidString(got) {
		t.Fatal("audit summary is not valid UTF-8")
	}
}

func TestInitializeStatesContractIsMandatory(t *testing.T) {
	f := newKnowledgeFixture(t)
	raw := string(f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`), "test"))
	for _, want := range []string{"governed by DBridge", "mandatory", "DBridge exemption", "dbridge_start"} {
		if !strings.Contains(raw, want) {
			t.Errorf("instructions missing %q", want)
		}
	}
}

func TestStartPromptReturnsProtocolAndRules(t *testing.T) {
	f := newKnowledgeFixture(t)
	raw := string(f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"prompts/list"}`), "test"))
	if !strings.Contains(raw, `"name":"dbridge_start"`) || !strings.Contains(raw, `"project_path"`) {
		t.Fatalf("prompts/list must expose dbridge_start with project_path: %s", raw)
	}
	req, _ := json.Marshal(map[string]interface{}{"jsonrpc": "2.0", "id": 2, "method": "prompts/get",
		"params": map[string]interface{}{"name": "dbridge_start", "arguments": map[string]string{"project_path": f.project}}})
	raw = string(f.server.ProcessJSONRPC(context.Background(), req, "test"))
	for _, want := range []string{`"role":"user"`, "hardening_get_rules", "mem_context", "# Hardening rules"} {
		if !strings.Contains(raw, want) {
			t.Errorf("dbridge_start missing %q: %s", want, raw)
		}
	}
	raw = string(f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":3,"method":"prompts/get","params":{"name":"nope"}}`), "test"))
	if !strings.Contains(raw, `"error"`) {
		t.Errorf("unknown prompt must be an error: %s", raw)
	}
}
