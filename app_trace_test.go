package main

import (
	"context"
	"strings"
	"testing"

	"oramcp/backend/audit"
	"oramcp/backend/mcp"
	"oramcp/backend/models"
)

func TestTraceDesktopReadsAgentExchange(t *testing.T) {
	dir := t.TempDir()
	agent := mcp.NewMCPServer(nil, nil, audit.NewAuditManager(10))
	writer, err := attachTraces(agent, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	reader, err := audit.OpenTraceStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	app := &App{traces: reader}
	ctx := context.Background()
	response := agent.ProcessJSONRPC(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), "stdio")
	if !strings.Contains(string(response), "result") {
		t.Fatal(string(response))
	}
	rows, err := app.ListTraces(models.TraceFilter{})
	if err != nil || len(rows) != 1 || rows[0].Method != "ping" || rows[0].Outcome != "success" {
		t.Fatalf("%+v %v", rows, err)
	}
	entry, err := app.GetTrace(rows[0].ID)
	if err != nil || entry.Request == "" || entry.Response == "" {
		t.Fatalf("%+v %v", entry, err)
	}
	v, err := app.VerifyTraces()
	if err != nil || !v.OK || v.Entries != 1 {
		t.Fatalf("%+v %v", v, err)
	}
	if days, err := app.GetTraceRetention(); err != nil || days != 30 {
		t.Fatalf("%d %v", days, err)
	}
	if err := app.SetTraceRetention(7); err != nil {
		t.Fatal(err)
	}
	if days, err := writer.RetentionDays(); err != nil || days != 7 {
		t.Fatalf("%d %v", days, err)
	}
}

func TestUnavailableTraceStoreDoesNotWriteLegacyPayload(t *testing.T) {
	aud := audit.NewAuditManager(10)
	server := mcp.NewMCPServer(nil, nil, aud)
	if _, err := attachTraces(server, ""); err == nil {
		t.Fatal("expected unavailable trace store")
	}
	server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"oracle_query","arguments":{"query":"SELECT 'private-audit-canary@example.test' FROM dual"}}}`), "stdio")
	if rows := aud.GetEntries(); len(rows) != 0 {
		t.Fatal("failed trace store must not fall back to legacy MCP logging")
	}
}
