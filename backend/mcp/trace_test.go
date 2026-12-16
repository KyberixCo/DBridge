package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"oramcp/backend/models"
	"oramcp/backend/sshbridge"
)

func captureTraces(t *testing.T, s *MCPServer) *[]models.TraceEntry {
	t.Helper()
	var entries []models.TraceEntry
	s.SetTraceRecorder(func(entry models.TraceEntry) error {
		entries = append(entries, entry)
		return nil
	})
	return &entries
}

type traceOracle struct {
	*testOracle
	fail bool
}

func (o traceOracle) ExecuteReadOnlyQuery(context.Context, models.ConnectionProfile, string, int) (*models.QueryResult, error) {
	if o.fail {
		return nil, errors.New("unlabelled-error-secret")
	}
	return &models.QueryResult{
		Columns:  []string{"NAME"},
		Rows:     []map[string]interface{}{{"NAME": "unlabelled-result-secret"}},
		RowCount: 1,
	}, nil
}

func TestTraceToolOutcomeAndPrivacy(t *testing.T) {
	for _, tt := range []struct {
		name, query, method, want string
		fail                      bool
	}{
		{"successful query", "SELECT 'unlabelled-query-secret' FROM dual", "oracle_query", "success", false},
		{"blocked query", "DELETE FROM unlabelled-query-secret", "oracle_query", "blocked", false},
		{"driver error", "SELECT 'unlabelled-query-secret' FROM dual", "oracle_query", "error", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := inspectionTestServer(&testOracle{})
			s.inspectionProfile.Name = "Inspection"
			s.oracleMgr = traceOracle{testOracle: &testOracle{}, fail: tt.fail}
			if err := s.auditMgr.EnablePersistence(t.TempDir()); err != nil {
				t.Fatal(err)
			}
			entries := captureTraces(t, s)
			data, _ := json.Marshal(map[string]interface{}{
				"jsonrpc": "2.0", "id": "unlabelled-request-id-secret", "method": "tools/call",
				"params": map[string]interface{}{"name": tt.method, "arguments": map[string]interface{}{"query": tt.query, "max_rows": 10}},
			})
			resp := string(s.ProcessJSONRPC(context.Background(), data, "raw-client-fallback"))
			if len(*entries) != 1 || len(s.auditMgr.GetEntries()) != 0 {
				t.Fatalf("wanted one managed trace and no legacy copies: %+v", *entries)
			}
			entry := (*entries)[0]
			if entry.Target != "Inspection" || entry.Outcome != tt.want || entry.Tool != tt.method || entry.Agent != "" || entry.Timestamp <= 0 {
				t.Fatalf("wrong trace attribution: %+v", entry)
			}
			if raw, _ := json.Marshal(entry); strings.Contains(string(raw), "unlabelled-") || strings.Contains(string(raw), "raw-client-fallback") {
				t.Fatalf("trace captured private data: %s", raw)
			}
			if !strings.Contains(entry.Request, "max_rows") || !strings.Contains(entry.Request, "[OMITTED]") ||
				!strings.Contains(entry.Response, "[OMITTED]") {
				t.Fatalf("safe fields or omission markers missing: %+v", entry)
			}
			if tt.want == "success" && (!strings.Contains(resp, "unlabelled-result-secret") || !strings.Contains(entry.Response, "rowCount")) {
				t.Fatalf("protocol response changed or trace lost useful metadata: response=%s trace=%s", resp, entry.Response)
			}
		})
	}
}

func TestTraceStdioRecordsRejectedAndNotificationFrames(t *testing.T) {
	s := NewMCPServer(nil, nil, nil)
	entries := captureTraces(t, s)
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"clientInfo":{"name":"Trace Client","version":"1.0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized","params":{"sessionId":"private-session-id"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{raw-parse-secret`,
	}, "\n")
	var output strings.Builder
	if err := s.runStdio(context.Background(), io.NopCloser(strings.NewReader(input)), &output); err != nil {
		t.Fatal(err)
	}
	if len(*entries) != 4 {
		t.Fatalf("wanted four trace entries: %+v", *entries)
	}
	sessionID := (*entries)[0].SessionID
	for _, entry := range *entries {
		if sessionID == "" || entry.SessionID != sessionID || entry.Transport != "stdio" ||
			strings.Contains(entry.Request, "private-session-id") || strings.Contains(entry.Request, "raw-parse-secret") {
			t.Fatalf("incorrect stdio attribution: %+v", entry)
		}
		switch entry.Method {
		case "initialize", "ping":
			if entry.Agent != "Trace Client" || entry.Outcome != "success" {
				t.Fatalf("wanted the declared client and a success: %+v", entry)
			}
		case "notifications/initialized":
			if entry.Outcome != "notification" || entry.Response != "" {
				t.Fatalf("wanted an unanswered notification: %+v", entry)
			}
		default:
			if entry.Outcome != "error" || !strings.Contains(entry.Response, "-32700") {
				t.Fatalf("wanted a sanitized parse error: %+v", entry)
			}
		}
	}
}

func TestTraceHTTPAndSSEAttribution(t *testing.T) {
	s := NewMCPServer(nil, nil, nil)
	s.SetHTTPToken("raw-auth-secret")
	entries := captureTraces(t, s)
	eventSession := &sseSession{messages: make(chan string, 2), done: make(chan struct{})}
	s.sseSessions["raw-sse-secret"] = eventSession
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"clientInfo":{"name":"Trace Client","version":"1.0"}}}`
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	for _, tt := range []struct {
		path, auth, data string
		handler          http.HandlerFunc
		status           int
	}{
		{"/mcp", "", ping, s.handleDirectMCP, http.StatusUnauthorized},
		{"/mcp", "raw-auth-secret", init, s.handleDirectMCP, http.StatusOK},
		{"/mcp", "raw-auth-secret", ping, s.handleDirectMCP, http.StatusOK},
		{"/message?sessionId=raw-sse-secret", "raw-auth-secret", init, s.handleMessage, http.StatusAccepted},
		{"/message?sessionId=raw-sse-secret", "raw-auth-secret", ping, s.handleMessage, http.StatusAccepted},
	} {
		r := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.data))
		r.Header.Set("Authorization", "Bearer "+tt.auth)
		r.Header.Set("Mcp-Session-Id", "raw-client-session-secret")
		w := httptest.NewRecorder()
		s.requireAuth(tt.handler)(w, r)
		if w.Code != tt.status {
			t.Fatalf("unexpected wire status: %d", w.Code)
		}
	}
	got := *entries
	if len(got) != 5 || got[0].Outcome != "blocked" || got[1].Agent != "Trace Client" || got[1].SessionID != "" ||
		got[2].Agent != "" || got[2].SessionID != "" || got[3].Transport != "sse" ||
		got[3].SessionID == "" || got[3].SessionID != got[4].SessionID || got[4].Agent != "Trace Client" {
		t.Fatalf("wrong HTTP/SSE trace attribution: %+v", got)
	}
	if serialized, _ := json.Marshal(got); strings.Contains(string(serialized), "raw-") {
		t.Fatalf("transport secrets persisted: %s", serialized)
	}
}

type sensitiveTraceSSH struct{}

func (sensitiveTraceSSH) Exec(context.Context, models.SSHProfile, sshbridge.Credentials, string) (*sshbridge.ExecResult, error) {
	return &sshbridge.ExecResult{
		Stdout: `{"headers":{"Authorization":"Bearer nested-secret"},"rowCount":27}`,
		Stderr: "unlabelled-stderr-secret", StdoutBytes: 67, StderrBytes: 24,
	}, nil
}

func TestTraceSSHOpaqueOutputAndMemory(t *testing.T) {
	f := newCtxFixture(t, "p1")
	s := f.server
	s.SetSSHExecutor(sensitiveTraceSSH{})
	entries := captureTraces(t, s)
	for _, tt := range []struct {
		tool, argument, value, marker string
	}{
		{"ssh_exec", "command", "ls", "stdoutBytes"},
		{"ssh_read_file", "path", "/safe/example", "nested-secret"},
	} {
		result, failed := call(t, s, tt.tool, map[string]interface{}{tt.argument: tt.value, "project_path": f.inProj, "host": "ph"})
		if failed || !strings.Contains(result, "nested-secret") {
			t.Fatalf("unexpected wire result for %s: %s", tt.tool, result)
		}
		entry := (*entries)[len(*entries)-1]
		if entry.Project != "Shop" || entry.Repo != f.inProj || entry.Target != "ph-name" ||
			entry.Outcome != "success" || !strings.Contains(entry.Response, "[OMITTED]") {
			t.Fatalf("incorrect SSH trace: %+v", entry)
		}
		if tt.marker == "stdoutBytes" && !strings.Contains(entry.Response, tt.marker) {
			t.Fatalf("safe SSH metadata missing: %s", entry.Response)
		}
		if wire, _ := json.Marshal(entry); strings.Contains(string(wire), "secret") || strings.Contains(string(wire), "rowCount") {
			t.Fatalf("opaque SSH content persisted: %s", wire)
		}
	}

	mem := newKnowledgeFixture(t)
	memEntries := captureTraces(t, mem.server)
	stored, failed := mem.save(t, map[string]interface{}{
		"title": "private-title-secret", "content": "private-memory-secret",
	})
	if failed {
		t.Fatal(stored)
	}
	response, failed := mem.call(t, "mem_get", map[string]interface{}{
		"id": savedID(t, stored), "project_path": mem.project,
	})
	if failed || !strings.Contains(response, "private-memory-secret") {
		t.Fatalf("wrong memory wire response: %s", response)
	}
	if payload, _ := json.Marshal(*memEntries); len(*memEntries) != 2 || strings.Contains(string(payload), "secret") {
		t.Fatalf("wrong memory trace: %s", payload)
	}
}

func TestTraceStdioCancellationAndDuplicateID(t *testing.T) {
	oracle := &testOracle{started: make(chan struct{}), finished: make(chan struct{})}
	s := inspectionTestServer(oracle)
	entries := captureTraces(t, s)
	input, client := io.Pipe()
	t.Cleanup(func() { _ = client.Close() })
	var output strings.Builder
	ctx, done := context.WithTimeout(context.Background(), 3*time.Second)
	defer done()
	finished := make(chan error, 1)
	go func() { finished <- s.runStdio(ctx, input, &output) }()
	send := func(frame string) {
		t.Helper()
		if _, err := io.WriteString(client, frame+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	send(`{"jsonrpc":"2.0","id":"raw-id","method":"tools/call","params":{"name":"oracle_list_tables"}}`)
	select {
	case <-oracle.started:
	case <-ctx.Done():
		t.Fatal("test operation did not start")
	}
	send(`{"jsonrpc":"2.0","id":"raw-id","method":"ping"}`)
	send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"raw-id","reason":"unlabelled-private-reason"}}`)
	_ = client.Close()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("stdio did not drain")
	}
	if strings.Count(output.String(), "\n") != 1 || !strings.Contains(output.String(), "already in progress") {
		t.Fatalf("expected only the duplicate-ID wire error, got %s", output.String())
	}
	if got := *entries; len(got) != 3 || got[0].Outcome != "blocked" ||
		got[1].Outcome != "notification" || got[2].Outcome != "cancelled" || got[2].Response != "" {
		t.Fatalf("wrong stdio traces: %+v", got)
	}
	if payload, _ := json.Marshal(*entries); strings.Contains(string(payload), "raw-id") || strings.Contains(string(payload), "private-reason") {
		t.Fatalf("private control metadata persisted: %s", payload)
	}
}
