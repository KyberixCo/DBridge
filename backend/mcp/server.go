package mcp

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"oramcp/backend/audit"
	"oramcp/backend/coderepo"
	"oramcp/backend/hardening"
	"oramcp/backend/memory"
	"oramcp/backend/models"
	"oramcp/backend/security"
	"oramcp/backend/storage"
)

// JSONRPCRequest represents an incoming JSON-RPC 2.0 message.
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JSONRPCResponse represents an outgoing JSON-RPC 2.0 message.
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// RPCError is a JSON-RPC error payload.
type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ToolCallParams defines parameters received in tools/call.
type ToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ToolDefinition defines an MCP tool schema.
type ToolDefinition struct {
	Name        string           `json:"name"`
	Title       string           `json:"title,omitempty"`
	Description string           `json:"description"`
	InputSchema interface{}      `json:"inputSchema"`
	Annotations *ToolAnnotations `json:"annotations,omitempty"`
}

// ToolAnnotations describe a tool's behavior to MCP clients. They do not enforce policy.
type ToolAnnotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	IdempotentHint  bool `json:"idempotentHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

// MCPServer coordinates HTTP/SSE and Stdio MCP transports.
type MCPServer struct {
	configMgr *storage.ConfigManager
	oracleMgr oracleClient
	auditMgr  *audit.AuditManager

	// Optional knowledge services (see AttachKnowledge).
	memoryMgr      *memory.Manager
	hardeningStore *hardening.Store
	// getwd resolves the default project path; nil means os.Getwd.
	getwd func() (string, error)

	mu            sync.RWMutex
	httpServer    *http.Server
	listener      net.Listener
	running       bool
	port          int
	sseSessions   map[string]*sseSession
	httpToken     string
	traceRecorder func(models.TraceEntry) error

	totalRequests   int64
	blockedRequests int64

	// These options are fixed before starting a transport.
	requestTimeout    time.Duration
	inspectionProfile *models.ConnectionProfile
	sshExec           sshExecutor
	sshDisabled       bool
	codeRepository    *coderepo.Repository

	// connOverride holds per-context connection switches (key: Chain.Key()).
	// It lives only in memory and never changes the persisted active connection.
	ctxMu        sync.Mutex
	connOverride map[string]string
}

type sseSession struct {
	trace    traceSession
	messages chan string
	done     chan struct{}
}

const (
	maxSSESessions  = 16
	maxRequestBytes = 4 << 20
	bindHost        = "127.0.0.1"
)

// Protocol versions this server can speak, newest first.
var supportedProtocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

type oracleClient interface {
	GetSchemaObjects(context.Context, models.ConnectionProfile) (*models.SchemaInfo, error)
	GetTableSchema(context.Context, models.ConnectionProfile, string) ([]models.ColumnInfo, error)
	ExecuteQuery(context.Context, models.ConnectionProfile, string, int) (*models.QueryResult, error)
	ExecuteReadOnlyQuery(context.Context, models.ConnectionProfile, string, int) (*models.QueryResult, error)
	ExecutePLSQL(context.Context, models.ConnectionProfile, string) (*models.PLSQLResult, error)
}

// NewMCPServer instantiates an MCP server.
func NewMCPServer(cfg *storage.ConfigManager, ora oracleClient, aud *audit.AuditManager) *MCPServer {
	return &MCPServer{
		configMgr:      cfg,
		oracleMgr:      ora,
		auditMgr:       aud,
		sseSessions:    make(map[string]*sseSession),
		requestTimeout: 30 * time.Second,
	}
}

// SetHTTPToken sets the bearer token required by every HTTP transport endpoint.
// An empty token disables HTTP authentication (tests only).
func (s *MCPServer) SetHTTPToken(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.httpToken = token
}

// StartHTTP starts the SSE and Streamable-HTTP JSON-RPC listener on the loopback
// interface only. Requests must carry the bearer token and a local Host/Origin, which
// blocks LAN access, drive-by requests from web pages and DNS-rebinding attacks.
func (s *MCPServer) StartHTTP(port int) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}

	if port <= 0 {
		port = s.configMgr.GetMCPPort()
	}
	s.port = port

	mux := http.NewServeMux()
	mux.HandleFunc("/sse", s.requireAuth(s.handleSSE))
	mux.HandleFunc("/message", s.requireAuth(s.handleMessage))
	mux.HandleFunc("/mcp", s.requireAuth(s.handleDirectMCP))
	mux.HandleFunc("/health", s.handleHealth)

	listener, err := net.Listen("tcp", net.JoinHostPort(bindHost, fmt.Sprint(port)))
	if err != nil {
		s.mu.Unlock()
		return fmt.Errorf("failed to bind MCP server port %d: %w", port, err)
	}

	s.listener = listener
	s.httpServer = &http.Server{
		Handler:           s.guardLocal(mux),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	s.running = true
	srv := s.httpServer
	s.mu.Unlock()

	go func() {
		_ = srv.Serve(listener)
		s.mu.Lock()
		if s.httpServer == srv {
			s.running = false
		}
		s.mu.Unlock()
	}()

	return nil
}

func isLoopbackHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// guardLocal rejects requests whose Host or Origin is not local (DNS rebinding and
// cross-site requests) and only reflects CORS for local origins.
func (s *MCPServer) guardLocal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			s.traceHTTPRejection(r, http.StatusForbidden, "blocked")
			http.Error(w, "Forbidden host", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !isLoopbackHost(u.Host) {
				s.traceHTTPRejection(r, http.StatusForbidden, "blocked")
				http.Error(w, "Forbidden origin", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Mcp-Session-Id, Mcp-Protocol-Version")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *MCPServer) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		token := s.httpToken
		s.mu.RUnlock()
		if token != "" {
			got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="dbridge"`)
				s.traceHTTPRejection(r, http.StatusUnauthorized, "blocked")
				http.Error(w, "Unauthorized: configure the client with the DBridge bearer token or use STDIO", http.StatusUnauthorized)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
		next(w, r)
	}
}

// StopHTTP shuts down the HTTP server.
func (s *MCPServer) StopHTTP() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.httpServer == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := s.httpServer.Shutdown(ctx)
	s.running = false
	return err
}

// GetStatus returns the current runtime status of the MCP server.
func (s *MCPServer) GetStatus() models.MCPServerStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	activeName := "None"
	activeID := ""
	sshEnabled := 0
	if s.configMgr != nil {
		if activeConn := s.configMgr.GetActiveConnection(); activeConn != nil {
			activeName = activeConn.Name
			activeID = activeConn.ID
		}
		for _, p := range s.configMgr.GetSSHProfiles() {
			if p.MCPEnabled {
				sshEnabled++
			}
		}
	}

	total := atomic.LoadInt64(&s.totalRequests)
	blocked := atomic.LoadInt64(&s.blockedRequests)

	return models.MCPServerStatus{
		Running:              s.running,
		Port:                 s.port,
		SSEUrl:               fmt.Sprintf("http://127.0.0.1:%d/sse", s.port),
		HttpUrl:              fmt.Sprintf("http://127.0.0.1:%d/mcp", s.port),
		ActiveConnectionID:   activeID,
		ActiveConnectionName: activeName,
		TotalRequests:        total,
		BlockedRequests:      blocked,
		BindAddress:          bindHost,
		AuthRequired:         s.httpToken != "",
		SSHHostsEnabled:      sshEnabled,
	}
}

// handleHealth is unauthenticated, so it reveals nothing about connections or hosts.
func (s *MCPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "server": "dbridge"})
}

func randomSessionID() string {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	return hex.EncodeToString(raw)
}

// handleSSE serves the legacy (2024-11-05) Server-Sent Events transport.
func (s *MCPServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
		return
	}

	sessionID := randomSessionID()
	session := &sseSession{messages: make(chan string, 100), done: make(chan struct{})}

	s.mu.Lock()
	if len(s.sseSessions) >= maxSSESessions {
		s.mu.Unlock()
		http.Error(w, "Too many SSE sessions", http.StatusServiceUnavailable)
		return
	}
	s.sseSessions[sessionID] = session
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.sseSessions, sessionID)
		s.mu.Unlock()
		close(session.done) // never close messages: a concurrent POST may still send
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	fmt.Fprintf(w, "event: endpoint\ndata: /message?sessionId=%s\n\n", sessionID)
	flusher.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			fmt.Fprintf(w, ": keep-alive\n\n")
			flusher.Flush()
		case msg := <-session.messages:
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

// handleMessage receives client JSON-RPC commands and dispatches responses via SSE.
func (s *MCPServer) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessionID := r.URL.Query().Get("sessionId")
	s.mu.RLock()
	session, exists := s.sseSessions[sessionID]
	s.mu.RUnlock()

	if !exists {
		s.traceHTTPRejection(r, http.StatusNotFound, "blocked")
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	trace := s.beginTrace("sse", &session.trace, sessionID)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		trace.rejected(http.StatusBadRequest, "error")
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	respBytes := s.processTraced(r.Context(), body, "sse:"+r.RemoteAddr, trace)
	if len(respBytes) > 0 {
		select {
		case session.messages <- string(respBytes):
		case <-session.done:
		case <-time.After(5 * time.Second):
		}
	}

	w.WriteHeader(http.StatusAccepted)
}

// handleDirectMCP implements the request/response subset of Streamable HTTP: each
// POST carries one JSON-RPC message and receives a JSON response (202 for notifications).
func (s *MCPServer) handleDirectMCP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
	case http.MethodGet, http.MethodDelete:
		// No server-initiated stream and no session state to delete.
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	trace := s.beginTrace("http", nil, r.Header.Get("Mcp-Session-Id"))
	body, err := io.ReadAll(r.Body)
	if err != nil {
		trace.rejected(http.StatusRequestEntityTooLarge, "error")
		http.Error(w, "Request too large or unreadable", http.StatusRequestEntityTooLarge)
		return
	}

	respBytes := s.processTraced(r.Context(), body, "http:"+r.RemoteAddr, trace)
	if len(respBytes) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(respBytes)
}

// ProcessJSONRPC processes an incoming JSON-RPC payload and returns the response.
func (s *MCPServer) ProcessJSONRPC(ctx context.Context, data []byte, clientInfo string) []byte {
	return s.processTraced(ctx, data, clientInfo, s.beginTrace("direct", nil))
}

func (s *MCPServer) processRequest(ctx context.Context, req JSONRPCRequest, clientInfo string) []byte {
	op := traceOp(ctx)
	respond := func(id interface{}, result interface{}, rpcErr *RPCError) []byte {
		if op != nil && rpcErr != nil {
			op.failed = true
		}
		return s.makeResponse(id, result, rpcErr)
	}
	// Notifications never execute tools or receive responses.
	if len(req.ID) == 0 {
		return nil
	}
	if len(req.Params) > 0 && strings.TrimSpace(string(req.Params))[0] != '{' {
		return respond(req.ID, nil, &RPCError{Code: -32602, Message: "Params must be an object"})
	}
	ctx, cancel := context.WithTimeout(ctx, s.operationTimeout())
	defer cancel()
	if op != nil {
		defer func() { op.cancelled = ctx.Err() != nil }()
	}
	if err := ctx.Err(); err != nil {
		return respond(req.ID, nil, &RPCError{Code: -32000, Message: err.Error()})
	}

	atomic.AddInt64(&s.totalRequests, 1)

	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &params); err != nil {
				return respond(req.ID, nil, &RPCError{Code: -32602, Message: "Invalid initialize params"})
			}
		}
		protocolVersion := supportedProtocolVersions[0]
		for _, v := range supportedProtocolVersions {
			if params.ProtocolVersion == v {
				protocolVersion = v
			}
		}
		res := map[string]interface{}{
			"protocolVersion": protocolVersion,
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{
					"listChanged": false,
				},
				"resources": map[string]interface{}{
					"listChanged": false,
				},
				"prompts": map[string]interface{}{
					"listChanged": false,
				},
			},
			"serverInfo": map[string]interface{}{
				"name":    "dbridge-server",
				"title":   "Kyberix DBridge (Oracle + SSH)",
				"version": "1.1.0",
			},
			"instructions": s.serverInstructions(),
		}
		return respond(req.ID, res, nil)

	case "notifications/initialized", "initialized":
		return nil

	case "ping":
		return respond(req.ID, map[string]interface{}{}, nil)

	case "tools/list":
		tools := s.getToolsList()
		return respond(req.ID, map[string]interface{}{"tools": tools}, nil)

	case "tools/call":
		var params ToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return respond(req.ID, nil, &RPCError{Code: -32602, Message: "Invalid params"})
		}
		if err := s.validateToolArguments(params.Name, params.Arguments); err != nil {
			return respond(req.ID, nil, &RPCError{Code: -32602, Message: err.Error()})
		}
		result, isErr := s.callTool(ctx, params.Name, params.Arguments, clientInfo)
		if err := ctx.Err(); err != nil {
			result, isErr = err.Error(), true
		}
		if op != nil {
			op.failed = isErr
		}
		respData := map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": result,
				},
			},
			"isError": isErr,
		}
		return respond(req.ID, respData, nil)

	case "resources/list":
		resources, err := s.getResourcesList(ctx)
		if err != nil {
			// The capability resources are always available, even when Oracle is down.
			resources = []map[string]interface{}{}
		}
		return respond(req.ID, map[string]interface{}{"resources": append(s.staticResources(), resources...)}, nil)

	case "resources/read":
		var params struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.URI == "" {
			return respond(req.ID, nil, &RPCError{Code: -32602, Message: "Invalid resource URI"})
		}
		if contents, ok := s.readStaticResource(params.URI); ok {
			if op != nil {
				traceChain(ctx, s.chainFor(nil))
			}
			traceResource(ctx, capabilitiesURI)
			return respond(req.ID, map[string]interface{}{"contents": contents}, nil)
		}
		chain := s.chainFor(nil)
		traceChain(ctx, chain)
		activeProfile, connErr := s.connectionFor(chain)
		if connErr != nil {
			return respond(req.ID, nil, &RPCError{Code: -32602, Message: "Resource is not available"})
		}
		resources, err := s.getResourcesList(ctx)
		if err != nil {
			return respond(req.ID, nil, &RPCError{Code: -32000, Message: "Could not list resources: " + err.Error()})
		}
		tableName, found := findResourceTable(resources, params.URI)
		if !found {
			return respond(req.ID, nil, &RPCError{Code: -32602, Message: "Resource is not available"})
		}
		traceResource(ctx, params.URI)
		columns, err := s.oracleMgr.GetTableSchema(ctx, *activeProfile, tableName)
		if err != nil {
			return respond(req.ID, nil, &RPCError{Code: -32000, Message: "Could not read resource: " + err.Error()})
		}
		contents, err := tableResourceContents(params.URI, tableName, columns)
		if err != nil {
			return respond(req.ID, nil, &RPCError{Code: -32603, Message: "Could not encode resource"})
		}
		return respond(req.ID, map[string]interface{}{"contents": contents}, nil)

	case "resources/templates/list":
		return respond(req.ID, map[string]interface{}{"resourceTemplates": []interface{}{}}, nil)

	case "prompts/list":
		return respond(req.ID, map[string]interface{}{"prompts": s.promptsList()}, nil)

	case "prompts/get":
		result, err := s.getPrompt(ctx, req.Params)
		if err != nil {
			return respond(req.ID, nil, &RPCError{Code: -32602, Message: err.Error()})
		}
		return respond(req.ID, result, nil)

	case "logging/setLevel":
		return respond(req.ID, map[string]interface{}{}, nil)

	default:
		// If it's a notification without ID, never return an error per JSON-RPC 2.0 specification
		if req.ID == nil {
			return nil
		}
		return respond(req.ID, nil, &RPCError{
			Code:    -32601,
			Message: fmt.Sprintf("Method '%s' not found", req.Method),
		})
	}
}

func (s *MCPServer) makeResponse(id interface{}, result interface{}, err *RPCError) []byte {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
		Error:   err,
	}
	out, _ := json.Marshal(resp)
	return out
}

func (s *MCPServer) getToolsList() []ToolDefinition {
	tools := []ToolDefinition{
		{
			Name:        "oracle_list_tables",
			Description: "Lists all tables, views, and stored procedures accessible to the current Oracle user.",
			Annotations: &ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true},
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "oracle_describe_table",
			Description: "Inspects schema of a table, returning columns, data types, nullability, and primary keys.",
			Annotations: &ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true},
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"table_name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the table to describe (case-insensitive)",
					},
				},
				"required": []string{"table_name"},
			},
		},
		{
			Name:        "oracle_query",
			Annotations: &ToolAnnotations{DestructiveHint: true, OpenWorldHint: true},
			Description: "Executes a SQL query against Oracle DB. Subject to OraMCP security policy (defaults to SELECT only; blocks modifications like INSERT, UPDATE, DELETE).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "SQL query to execute (e.g. 'SELECT * FROM EMPLOYEES FETCH FIRST 50 ROWS ONLY')",
					},
					"max_rows": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum rows to retrieve (default: up to 100; capped by server policy)",
						"minimum":     1,
						"maximum":     s.rowLimit(),
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "oracle_execute_plsql",
			Annotations: &ToolAnnotations{DestructiveHint: true, OpenWorldHint: true},
			Description: "Executes an anonymous PL/SQL block (e.g. 'BEGIN ... END;') and captures DBMS_OUTPUT. Requires 'Allow PL/SQL' to be enabled in OraMCP security settings.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"block": map[string]interface{}{
						"type":        "string",
						"description": "PL/SQL code block to execute (must start with BEGIN or DECLARE)",
					},
				},
				"required": []string{"block"},
			},
		},
		{
			Name:        "oracle_list_connections",
			Description: "Returns all saved Oracle database connection profiles and indicates which is currently active.",
			Annotations: &ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true},
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "oracle_switch_connection",
			Annotations: &ToolAnnotations{IdempotentHint: true},
			Description: "Switches the active Oracle connection used by MCP tools.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"connection_id": map[string]interface{}{
						"type":        "string",
						"description": "The ID or exact name of the connection profile to activate",
					},
				},
				"required": []string{"connection_id"},
			},
		},
	}
	tools = append(tools, s.sshTools()...)
	if s.inspectionProfile == nil {
		// Inspection mode keeps its minimal Oracle-only surface.
		tools = append(tools, knowledgeToolDefinitions()...)
		tools = append(tools, s.codeTools()...)
	}
	filtered := make([]ToolDefinition, 0, len(tools))
	for _, tool := range tools {
		if s.inspectionProfile != nil && (tool.Name == "oracle_execute_plsql" || tool.Name == "oracle_switch_connection" || tool.Name == "oracle_list_connections") {
			continue
		}
		schema := tool.InputSchema.(map[string]interface{})
		if s.inspectionProfile == nil && (strings.HasPrefix(tool.Name, "oracle_") || strings.HasPrefix(tool.Name, "ssh_")) {
			props := schema["properties"].(map[string]interface{})
			if _, ok := props["project_path"]; !ok {
				props["project_path"] = map[string]interface{}{"type": "string", "description": projectPathDescription}
			}
		}
		schema["additionalProperties"] = false
		if tool.Name == "oracle_query" && s.inspectionProfile != nil {
			tool.Description = "Executes one SELECT/CTE on the pinned inspection connection in an Oracle read-only transaction. Direct routine calls are restricted; database links and PL/SQL are disabled. Requires a least-privilege Oracle user."
			// Views can call autonomous routines; do not promise unconditional read-only behavior.
		}
		filtered = append(filtered, tool)
	}
	return filtered
}

func (s *MCPServer) callTool(ctx context.Context, name string, args map[string]interface{}, clientInfo string) (string, bool) {
	if s.configMgr != nil {
		// Pick up changes made in the desktop UI (e.g. revoked SSH access) by another process.
		_ = s.configMgr.RefreshIfChanged()
	}
	if err := s.validateToolArguments(name, args); err != nil {
		return err.Error(), true
	}
	if isCodeTool(name) {
		return s.callCodeTool(ctx, name, args)
	}
	if isKnowledgeTool(name) {
		return s.callKnowledgeTool(ctx, name, args, clientInfo)
	}
	if strings.HasPrefix(name, "ssh_") {
		return s.callSSHTool(ctx, name, args, clientInfo)
	}
	chain := s.chainFor(args)
	traceChain(ctx, chain)
	activeProfile, connErr := s.connectionFor(chain)
	if activeProfile != nil && name != "oracle_list_connections" && name != "oracle_switch_connection" {
		traceTarget(ctx, activeProfile.Name)
	}
	policy := s.securityPolicy()

	switch name {
	case "oracle_list_connections":
		conns := s.visibleConnections(chain)
		type ConnSummary struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Host     string `json:"host"`
			User     string `json:"username"`
			IsActive bool   `json:"isActive"`
		}
		summaries := []ConnSummary{}
		for _, c := range conns {
			summaries = append(summaries, ConnSummary{
				ID:       c.ID,
				Name:     c.Name,
				Host:     c.Host,
				User:     c.Username,
				IsActive: activeProfile != nil && activeProfile.ID == c.ID,
			})
		}
		data, _ := json.MarshalIndent(map[string]interface{}{
			"context":     chainSummary(chain),
			"connections": summaries,
		}, "", "  ")
		return string(data), false

	case "oracle_switch_connection":
		target, _ := args["connection_id"].(string)
		if target == "" {
			return "Missing 'connection_id' argument", true
		}
		// Only connections visible in this context can be selected; an invisible
		// one is reported exactly like a nonexistent one.
		var found *models.ConnectionProfile
		for _, c := range s.visibleConnections(chain) {
			if c.ID == target || strings.EqualFold(c.Name, target) {
				found = &c
				break
			}
		}
		if found == nil {
			return fmt.Sprintf("Connection profile '%s' not found in this context", target), true
		}
		traceTarget(ctx, found.Name)
		s.setConnectionOverride(chain, found.ID)
		return fmt.Sprintf("Switched the Oracle connection to '%s' (%s@%s) for this context (%s) during this server session; the saved active connection is unchanged", found.Name, found.Username, found.Host, chainLabel(chain)), false

	case "oracle_list_tables":
		if connErr != nil {
			return connErr.Error(), true
		}
		info, err := s.oracleMgr.GetSchemaObjects(ctx, *activeProfile)
		if err != nil {
			return fmt.Sprintf("Error fetching schema objects: %v", err), true
		}
		data, _ := json.MarshalIndent(info, "", "  ")
		return string(data), false

	case "oracle_describe_table":
		if connErr != nil {
			return connErr.Error(), true
		}
		tblName, _ := args["table_name"].(string)
		if tblName == "" {
			return "Missing 'table_name' argument", true
		}
		cols, err := s.oracleMgr.GetTableSchema(ctx, *activeProfile, tblName)
		if err != nil {
			return fmt.Sprintf("Error describing table '%s': %v", tblName, err), true
		}
		if len(cols) == 0 {
			return fmt.Sprintf("Table or view '%s' not found or has no visible columns", tblName), true
		}
		data, _ := json.MarshalIndent(cols, "", "  ")
		return string(data), false

	case "oracle_query":
		query, _ := args["query"].(string)
		if query == "" {
			return "Missing 'query' argument", true
		}

		maxRows := min(100, s.rowLimit())
		if mr, ok := args["max_rows"].(float64); ok {
			maxRows = int(min(mr, float64(s.rowLimit())))
		}

		// Security Validation
		allowed, reason := security.ValidateQuery(query, policy)
		if allowed && s.inspectionProfile != nil {
			allowed, reason = security.ValidateInspectionQuery(query)
		}
		entry := models.AuditLogEntry{
			ID:         fmt.Sprintf("log-%d", time.Now().UnixNano()),
			Timestamp:  time.Now(),
			ClientInfo: clientInfo,
			ToolName:   "oracle_query",
			Query:      query,
			Allowed:    allowed,
			Reason:     reason,
		}

		if !allowed {
			atomic.AddInt64(&s.blockedRequests, 1)
			s.record(ctx, entry)
			return fmt.Sprintf("SECURITY BLOCKED: %s", reason), true
		}

		if connErr != nil {
			entry.Error = connErr.Error()
			s.record(ctx, entry)
			return connErr.Error(), true
		}

		start := time.Now()
		var result *models.QueryResult
		var err error
		if s.inspectionProfile != nil || policy.Mode == "read_only" || policy.Mode == "" {
			result, err = s.oracleMgr.ExecuteReadOnlyQuery(ctx, *activeProfile, query, maxRows)
		} else {
			result, err = s.oracleMgr.ExecuteQuery(ctx, *activeProfile, query, maxRows)
		}
		entry.ExecutionMs = time.Since(start).Milliseconds()

		if err != nil {
			entry.Error = err.Error()
			s.record(ctx, entry)
			return fmt.Sprintf("SQL Execution Error: %v", err), true
		}

		s.record(ctx, entry)
		data, _ := json.MarshalIndent(result, "", "  ")
		return string(data), false

	case "oracle_execute_plsql":
		block, _ := args["block"].(string)
		if block == "" {
			return "Missing 'block' argument", true
		}

		// Security Validation
		allowed, reason := security.ValidatePLSQL(block, policy)
		entry := models.AuditLogEntry{
			ID:         fmt.Sprintf("log-%d", time.Now().UnixNano()),
			Timestamp:  time.Now(),
			ClientInfo: clientInfo,
			ToolName:   "oracle_execute_plsql",
			Query:      block,
			Allowed:    allowed,
			Reason:     reason,
		}

		if !allowed {
			atomic.AddInt64(&s.blockedRequests, 1)
			s.record(ctx, entry)
			return fmt.Sprintf("SECURITY BLOCKED: %s", reason), true
		}

		if connErr != nil {
			entry.Error = connErr.Error()
			s.record(ctx, entry)
			return connErr.Error(), true
		}

		start := time.Now()
		result, err := s.oracleMgr.ExecutePLSQL(ctx, *activeProfile, block)
		entry.ExecutionMs = time.Since(start).Milliseconds()

		if err != nil {
			entry.Error = err.Error()
			s.record(ctx, entry)
			return plsqlErrorText(result, err), true
		}

		s.record(ctx, entry)
		data, _ := json.MarshalIndent(result, "", "  ")
		return string(data), false

	default:
		return fmt.Sprintf("Unknown tool '%s'", name), true
	}
}

func (s *MCPServer) getResourcesList(ctx context.Context) ([]map[string]interface{}, error) {
	chain := s.chainFor(nil)
	traceChain(ctx, chain)
	activeProfile, connErr := s.connectionFor(chain)
	if connErr != nil {
		return []map[string]interface{}{}, nil
	}

	traceTarget(ctx, activeProfile.Name)
	info, err := s.oracleMgr.GetSchemaObjects(ctx, *activeProfile)
	if err != nil {
		return nil, err
	}

	resources := make([]map[string]interface{}, 0, len(info.Tables))
	for _, tbl := range info.Tables {
		resources = append(resources, map[string]interface{}{
			"uri":         fmt.Sprintf("oracle://%s/table/%s", activeProfile.Username, tbl),
			"name":        tbl,
			"description": fmt.Sprintf("Oracle table %s", tbl),
			"mimeType":    "application/json",
		})
	}
	return resources, nil
}

// findResourceTable accepts only a URI currently advertised by resources/list.
func findResourceTable(resources []map[string]interface{}, uri string) (string, bool) {
	for _, resource := range resources {
		if resource["uri"] == uri {
			name, ok := resource["name"].(string)
			return name, ok
		}
	}
	return "", false
}

func tableResourceContents(uri, tableName string, columns []models.ColumnInfo) ([]map[string]interface{}, error) {
	metadata, err := json.Marshal(map[string]interface{}{"table": tableName, "columns": columns})
	if err != nil {
		return nil, err
	}
	return []map[string]interface{}{{
		"uri": uri, "mimeType": "application/json", "text": string(metadata),
	}}, nil
}
