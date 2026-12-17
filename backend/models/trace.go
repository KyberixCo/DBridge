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

// Compliance outcomes derived only from recorded MCP traces of one session.
const (
	ComplianceObserved     = "observed"
	ComplianceNotObserved  = "not_observed"
	ComplianceInsufficient = "insufficient"
)

// Required-tool states inside a session.
const (
	ToolSuccess = "success"
	ToolLate    = "late"
	ToolFailed  = "failed"
	ToolMissing = "missing"
)

// SessionCompliance is the session-start compliance of one recorded MCP session.
type SessionCompliance struct {
	SessionID      string `json:"sessionId"`
	Agent          string `json:"agent"`
	Transport      string `json:"transport"`
	StartedAt      int64  `json:"startedAt"`
	LastAt         int64  `json:"lastAt"`
	Status         string `json:"status"`
	HardeningRules string `json:"hardeningRules"`
	MemContext     string `json:"memContext"`
	FirstOtherTool string `json:"firstOtherTool"`
	FirstOtherAt   int64  `json:"firstOtherAt"`
	Reason         string `json:"reason,omitempty"`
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
