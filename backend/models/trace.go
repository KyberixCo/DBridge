package models

// TraceEntry is a sanitized MCP exchange. Timestamp is UTC Unix milliseconds.
// SessionID identifies a logical transport session, never an authentication token.
type TraceEntry struct {
	ID         int64  `json:"id"`
	Timestamp  int64  `json:"timestamp"`
	SessionID  string `json:"sessionId"`
	Agent      string `json:"agent"`
	Transport  string `json:"transport"`
	Method     string `json:"method"`
	Tool       string `json:"tool"`
	Project    string `json:"project"`
	Repo       string `json:"repo"`
	Target     string `json:"target"`
	Outcome    string `json:"outcome"`
	DurationMs int64  `json:"durationMs"`
	Request    string `json:"request"`
	Response   string `json:"response"`
}

// TraceFilter uses a half-open Unix millisecond interval. Zero means unbounded.
type TraceFilter struct {
	BeforeID int64  `json:"beforeId"`
	From     int64  `json:"from"`
	Until    int64  `json:"until"`
	Agent    string `json:"agent"`
	Project  string `json:"project"`
	Tool     string `json:"tool"`
	Outcome  string `json:"outcome"`
}
