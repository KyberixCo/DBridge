package mcp

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"oramcp/backend/contextchain"
	"oramcp/backend/models"
)

type traceSession struct {
	mu          sync.Mutex
	id          string
	agent       string
	initialized bool
}

// identity keeps the audit identifier separate from any transport credential.
// Only a successful initialize establishes the declared client for later RPCs.
func (s *traceSession) identity(declared string, initialized bool) (id, agent string) {
	if s == nil {
		return "", declared
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.id == "" {
		s.id = randomSessionID()
	}
	if initialized && !s.initialized {
		s.agent = declared
		s.initialized = true
	}
	return s.id, s.agent
}

type traceExchange struct {
	record    func(models.TraceEntry) error
	started   time.Time
	session   *traceSession
	sessionID string
	agent     string
	transport string
	private   []string
}

type traceOperation struct {
	project   string
	repo      string
	target    string
	resource  string
	blocked   bool
	cancelled bool
	failed    bool
}

type traceContextKey struct{}

// SetTraceRecorder installs the managed audit sink. The recorder can be called
// concurrently by separate transports and must not retain unsanitized data.
func (s *MCPServer) SetTraceRecorder(record func(models.TraceEntry) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.traceRecorder = record
}

func (s *MCPServer) beginTrace(transport string, session *traceSession, private ...string) *traceExchange {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.traceRecorder == nil {
		return nil
	}
	id, agent := session.identity("", false)
	return &traceExchange{
		record: s.traceRecorder, started: time.Now(), transport: transport,
		session: session, sessionID: id, agent: agent, private: append(private, s.httpToken),
	}
}

func (t *traceExchange) operation(ctx context.Context) (context.Context, *traceOperation) {
	if t == nil {
		return ctx, nil
	}
	op := &traceOperation{}
	return context.WithValue(ctx, traceContextKey{}, op), op
}

func traceOp(ctx context.Context) *traceOperation {
	op, _ := ctx.Value(traceContextKey{}).(*traceOperation)
	return op
}

func traceChain(ctx context.Context, chain contextchain.Chain) {
	if op := traceOp(ctx); op != nil {
		if chain.Project != nil {
			op.project = chain.Project.Name
		}
		if chain.Repo != nil {
			op.repo = chain.Repo.Root
		}
	}
}

func traceTarget(ctx context.Context, target string) {
	if op := traceOp(ctx); op != nil {
		op.target = target
	}
}

func traceResource(ctx context.Context, uri string) {
	if op := traceOp(ctx); op != nil {
		op.resource = uri
	}
}

func (t *traceExchange) finish(req JSONRPCRequest, response []byte, op *traceOperation, forcedOutcome string) {
	if t == nil {
		return
	}
	elapsed := time.Since(t.started).Milliseconds()
	if req.Method == "" {
		req = JSONRPCRequest{} // undecodable envelopes never become audit metadata
	}
	resource := ""
	if op != nil {
		resource = op.resource
	}
	request, tool, declared := t.request(req, resource)
	reply, outcome := t.response(req.Method, tool, response)
	entry := models.TraceEntry{
		Timestamp: t.started.UnixMilli(), DurationMs: elapsed, Transport: t.transport,
		Method: traceMethod(req.Method), Tool: tool, Request: request, Response: reply,
	}
	if op != nil {
		entry.Project = t.label(op.project)
		entry.Repo = t.label(op.repo)
		entry.Target = t.label(op.target)
		if resource != "" {
			entry.Target = t.uri(resource)
		}
		switch {
		case op.cancelled:
			outcome = "cancelled"
		case op.blocked:
			outcome = "blocked"
		case op.failed:
			outcome = "error"
		}
	}
	if forcedOutcome != "" {
		outcome = forcedOutcome
	}
	if outcome != "success" {
		declared = ""
	}
	entry.SessionID, entry.Agent = t.sessionID, t.agent
	if req.Method == "initialize" && outcome == "success" {
		_, entry.Agent = t.session.identity(declared, true)
	}
	entry.Outcome = outcome
	if err := t.record(entry); err != nil {
		// A persistence failure must neither break MCP nor log a payload.
		fmt.Fprintln(os.Stderr, "dbridge: could not persist MCP trace")
	}
}

func (s *MCPServer) processTraced(ctx context.Context, data []byte, clientInfo string, trace *traceExchange) []byte {
	req, rpcErr := decodeRequest(data)
	if rpcErr != nil {
		resp := s.makeResponse(nil, nil, rpcErr)
		trace.finish(JSONRPCRequest{}, resp, nil, "error")
		return resp
	}
	ctx, op := trace.operation(ctx)
	resp := s.processRequest(ctx, req, clientInfo)
	trace.finish(req, resp, op, "")
	return resp
}

func (t *traceExchange) rejected(status int, outcome string) {
	if t == nil {
		return
	}
	reply := []byte(fmt.Sprintf(`{"error":{"code":%d}}`, status))
	t.finish(JSONRPCRequest{}, reply, nil, outcome)
}

func (s *MCPServer) traceHTTPRejection(r *http.Request, status int, outcome string) {
	if r.Method != http.MethodPost {
		return
	}
	switch r.URL.Path {
	case "/mcp":
		s.beginTrace("http", nil).rejected(status, outcome)
	case "/message":
		s.beginTrace("sse", nil).rejected(status, outcome)
	}
}
