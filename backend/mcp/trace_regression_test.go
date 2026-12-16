package mcp

import (
	"context"
	"errors"
	"net/http/httptest"
	"oramcp/backend/models"
	"strings"
	"testing"
	"time"
)

func TestIndependentTraceOmitsUntrustedVersionAndInvalidNumericInputs(t *testing.T) {
	s := NewMCPServer(nil, nil, nil)
	var got []models.TraceEntry
	s.SetTraceRecorder(func(e models.TraceEntry) error { got = append(got, e); return nil })
	for _, input := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"clientInfo":{"name":"Example client","version":"dev.user@example.test"}}}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"oracle_query","arguments":{"query":"SELECT 1 FROM dual","max_rows":538204}}}`,
	} {
		s.ProcessJSONRPC(context.Background(), []byte(input), "")
	}
	if got[0].Agent != "Example client" {
		t.Fatalf("agent = %s", got[0].Agent)
	}
	if strings.Contains(got[0].Request, "dev.user@example.test") {
		t.Error("initialize version retained untrusted email")
	}
	if got[1].Outcome != "error" || strings.Contains(got[1].Request, "538204") {
		t.Errorf("invalid numeric value retained: %s %s", got[1].Outcome, got[1].Request)
	}
}

type verifierBlockedOracle struct {
	*testOracle
	entered, release chan struct{}
}

func (o verifierBlockedOracle) ExecuteReadOnlyQuery(ctx context.Context, _ models.ConnectionProfile, _ string, _ int) (*models.QueryResult, error) {
	close(o.entered)
	select {
	case <-o.release:
		return &models.QueryResult{RowCount: 1}, nil
	case <-ctx.Done():
		return nil, errors.New("cancelled")
	}
}
func TestIndependentTraceSSEDoesNotRelabelInFlightRPC(t *testing.T) {
	s := inspectionTestServer(&testOracle{})
	o := verifierBlockedOracle{&testOracle{}, make(chan struct{}), make(chan struct{})}
	s.oracleMgr = o
	s.sseSessions["event-session"] = &sseSession{messages: make(chan string, 8), done: make(chan struct{})}
	got := make(chan models.TraceEntry, 4)
	s.SetTraceRecorder(func(e models.TraceEntry) error { got <- e; return nil })
	send := func(input string) {
		r := httptest.NewRequest("POST", "/message?sessionId=event-session", strings.NewReader(input))
		s.handleMessage(httptest.NewRecorder(), r)
	}
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"clientInfo":{"name":"Original"}}}`)
	done := make(chan struct{})
	go func() {
		defer close(done)
		send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"oracle_query","arguments":{"query":"SELECT 1 FROM dual"}}}`)
	}()
	select {
	case <-o.entered:
	case <-time.After(time.Second):
		t.Fatal("query did not reach fixture")
	}
	send(`{"jsonrpc":"2.0","id":3,"method":"initialize","params":{"clientInfo":{"name":"Subsequent"}}}`)
	close(o.release)
	<-done
	close(got)
	for e := range got {
		if e.Method == "tools/call" && e.Agent != "Original" {
			t.Fatalf("in-flight RPC attributed to %q", e.Agent)
		}
	}
}
