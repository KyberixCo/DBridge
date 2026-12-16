package models

import "time"

// ConnectionProfile represents an Oracle DB connection configuration.
type ConnectionProfile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	ServiceName string `json:"serviceName"`
	SID         string `json:"sid"`
	IsSID       bool   `json:"isSid"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	SSL         bool   `json:"ssl"`
	WalletPath  string `json:"walletPath"`
	// Global connections are visible to agents in every context; otherwise a
	// connection is visible only inside the projects that link it.
	Global    bool      `json:"global"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ConnectionTestResult contains the outcome of testing a database connection.
type ConnectionTestResult struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	ServerVersion string `json:"serverVersion"`
	LatencyMs     int64  `json:"latencyMs"`
}

// QueryResult holds tabular data returned by a SQL query.
type QueryResult struct {
	Columns     []string                 `json:"columns"`
	Rows        []map[string]interface{} `json:"rows"`
	RowCount    int                      `json:"rowCount"`
	ExecutionMs int64                    `json:"executionMs"`
	Error       string                   `json:"error,omitempty"`
}

// PLSQLResult holds execution output and DBMS_OUTPUT messages from a PL/SQL block.
type PLSQLResult struct {
	Success      bool     `json:"success"`
	Output       []string `json:"output"`
	RowsAffected int64    `json:"rowsAffected"`
	ExecutionMs  int64    `json:"executionMs"`
	Error        string   `json:"error,omitempty"`
}

// SchemaInfo lists schema objects.
type SchemaInfo struct {
	Tables     []string `json:"tables"`
	Views      []string `json:"views"`
	Procedures []string `json:"procedures"`
}

// ColumnInfo holds details about a table or view column.
type ColumnInfo struct {
	Name         string `json:"name"`
	DataType     string `json:"dataType"`
	DataLength   int    `json:"dataLength"`
	Nullable     bool   `json:"nullable"`
	IsPrimaryKey bool   `json:"isPrimaryKey"`
}

// TNSEntry represents a parsed entry from a tnsnames.ora file.
type TNSEntry struct {
	Alias       string `json:"alias"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	ServiceName string `json:"serviceName"`
	SID         string `json:"sid"`
	IsSID       bool   `json:"isSid"`
	SSL         bool   `json:"ssl"`
	Raw         string `json:"raw"`
}

// SecurityPolicy defines the permissions and restrictions applied to MCP tool calls.
type SecurityPolicy struct {
	Mode            string   `json:"mode"`            // "read_only", "custom", "full"
	BlockedKeywords []string `json:"blockedKeywords"` // e.g. ["INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "TRUNCATE"]
	AllowPLSQL      bool     `json:"allowPlsql"`      // whether AI / MCP can execute PL/SQL blocks
	MaxRows         int      `json:"maxRows"`         // max rows returned by oracle_query
}

// DefaultSecurityPolicy returns a secure-by-default policy (SELECT only, blocked writes, disabled PL/SQL).
func DefaultSecurityPolicy() SecurityPolicy {
	return SecurityPolicy{
		Mode: "read_only",
		BlockedKeywords: []string{
			"INSERT", "UPDATE", "DELETE", "DROP", "ALTER",
			"TRUNCATE", "CREATE", "GRANT", "REVOKE", "MERGE",
			"RENAME", "EXEC", "EXECUTE",
		},
		AllowPLSQL: false,
		MaxRows:    500,
	}
}

// AuditLogEntry records an incoming MCP tool invocation.
// Chain fields (SessionID, Seq, PrevHash, Hash) are set by the persistent audit sink
// and make each process' log tamper-evident.
type AuditLogEntry struct {
	ID           string    `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	ClientInfo   string    `json:"clientInfo"`
	ToolName     string    `json:"toolName"`
	Kind         string    `json:"kind,omitempty"`   // "oracle" | "ssh" | "mcp"
	Target       string    `json:"target,omitempty"` // connection or SSH host the call acted on
	Query        string    `json:"query"`
	Allowed      bool      `json:"allowed"`
	Reason       string    `json:"reason"`
	ExecutionMs  int64     `json:"executionMs"`
	Error        string    `json:"error,omitempty"`
	ExitCode     *int      `json:"exitCode,omitempty"`
	OutputBytes  int64     `json:"outputBytes,omitempty"`
	OutputSHA256 string    `json:"outputSha256,omitempty"`
	SessionID    string    `json:"sessionId,omitempty"`
	Seq          int64     `json:"seq,omitempty"`
	PrevHash     string    `json:"prevHash,omitempty"`
	Hash         string    `json:"hash,omitempty"`
}

// AuditVerification is the outcome of checking the persistent audit hash chains.
type AuditVerification struct {
	OK         bool      `json:"ok"`
	Entries    int       `json:"entries"`
	Sessions   int       `json:"sessions"`
	Files      []string  `json:"files"`
	Problems   []string  `json:"problems"`
	VerifiedAt time.Time `json:"verifiedAt"`
}

// MCPServerStatus provides status info about the local MCP server.
type MCPServerStatus struct {
	Running              bool   `json:"running"`
	Port                 int    `json:"port"`
	SSEUrl               string `json:"sseUrl"`
	HttpUrl              string `json:"httpUrl"`
	ActiveConnectionID   string `json:"activeConnectionId"`
	ActiveConnectionName string `json:"activeConnectionName"`
	TotalRequests        int64  `json:"totalRequests"`
	BlockedRequests      int64  `json:"blockedRequests"`
	BindAddress          string `json:"bindAddress"`
	AuthRequired         bool   `json:"authRequired"`
	SSHHostsEnabled      int    `json:"sshHostsEnabled"`
}

// SSH authentication methods.
const (
	SSHAuthPassword = "password"
	SSHAuthKey      = "key"
)

// SSH policy modes.
const (
	SSHModeReadOnly  = "read_only" // built-in allowlist of inspection commands, no shell syntax
	SSHModeAllowlist = "allowlist" // only operator-defined command prefixes, no shell syntax
	SSHModeFull      = "full"      // any command, deny patterns still apply
)

// SSHPolicy limits what an MCP agent may do on one SSH host.
type SSHPolicy struct {
	Mode                 string   `json:"mode"`
	AllowedCommands      []string `json:"allowedCommands"`
	DeniedPatterns       []string `json:"deniedPatterns"`
	AllowFileRead        bool     `json:"allowFileRead"`
	TimeoutSeconds       int      `json:"timeoutSeconds"`
	MaxOutputKB          int      `json:"maxOutputKb"`
	MaxCommandsPerMinute int      `json:"maxCommandsPerMinute"`

	// SFTP file management for agents (the desktop operator is not subject to these).
	AllowFileWrite         bool     `json:"allowFileWrite"`
	AllowFileTransfer      bool     `json:"allowFileTransfer"`
	RemoteRoots            []string `json:"remoteRoots"`
	MaxTransferMB          int      `json:"maxTransferMb"`
	TransferTimeoutSeconds int      `json:"transferTimeoutSeconds"`
}

// DefaultSSHPolicy is read-only, bounded and rate limited.
func DefaultSSHPolicy() SSHPolicy {
	return SSHPolicy{
		Mode:                 SSHModeReadOnly,
		AllowedCommands:      []string{},
		DeniedPatterns:       DefaultSSHDeniedPatterns(),
		AllowFileRead:        true,
		TimeoutSeconds:       30,
		MaxOutputKB:          64,
		MaxCommandsPerMinute: 30,

		AllowFileWrite:         false,
		AllowFileTransfer:      false,
		RemoteRoots:            []string{},
		MaxTransferMB:          50,
		TransferTimeoutSeconds: 300,
	}
}

// DefaultSSHDeniedPatterns are case-insensitive regular expressions checked in every mode.
func DefaultSSHDeniedPatterns() []string {
	return []string{
		`\brm\s+(-[a-z]*\s+)*-[a-z]*[rf][a-z]*\s+(-[a-z]*\s+)*/(\s|\*|$)`,
		`\bmkfs(\.|\s|$)`,
		`\bdd\b.*\bof=/dev/`,
		`>\s*/dev/(sd|nvme|hd|xvd|vd|mmcblk)`,
		`\b(shutdown|reboot|halt|poweroff)\b`,
		`\binit\s+[06]\b`,
		`:\(\)\s*\{.*\};\s*:`,
		`\bchmod\s+(-[a-z]+\s+)*[0-7]*777\s+/(\s|$)`,
		`\b(curl|wget)\b.*\|\s*(ba|z|k)?sh\b`,
		`\bhistory\s+-c\b`,
		`/var/log/.*\s*(>|truncate)|\btruncate\b.*?/var/log/`,
	}
}

// SSHProfile is a saved SSH target. Secret fields are write-only: they are accepted
// from the UI, moved into the OS keychain and never persisted nor returned.
type SSHProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	AuthMethod string `json:"authMethod"`

	Password       string `json:"password,omitempty"`
	PrivateKey     string `json:"privateKey,omitempty"`
	KeyPassphrase  string `json:"keyPassphrase,omitempty"`
	StagedKeyToken string `json:"stagedKeyToken,omitempty"`

	HasPassword     bool   `json:"hasPassword"`
	HasPrivateKey   bool   `json:"hasPrivateKey"`
	HasPassphrase   bool   `json:"hasPassphrase"`
	KeyFileName     string `json:"keyFileName"`
	KeyFormat       string `json:"keyFormat"`
	KeyType         string `json:"keyType"`
	PublicKeySHA256 string `json:"publicKeySha256"`
	ClearPassphrase bool   `json:"clearPassphrase,omitempty"`

	HostKeyFingerprint string     `json:"hostKeyFingerprint"`
	HostKeyAlgorithm   string     `json:"hostKeyAlgorithm"`
	HostKeyTrustedAt   *time.Time `json:"hostKeyTrustedAt,omitempty"`

	MCPEnabled bool `json:"mcpEnabled"`
	// Global hosts are visible to agents in every context; otherwise a host is
	// visible only inside the projects that link it.
	Global      bool      `json:"global"`
	Description string    `json:"description"`
	Policy      SSHPolicy `json:"policy"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// SSHTestResult reports reachability, authentication and the presented host key.
type SSHTestResult struct {
	Success            bool   `json:"success"`
	Message            string `json:"message"`
	LatencyMs          int64  `json:"latencyMs"`
	ServerVersion      string `json:"serverVersion"`
	HostKeyFingerprint string `json:"hostKeyFingerprint"`
	HostKeyAlgorithm   string `json:"hostKeyAlgorithm"`
	HostKeyStatus      string `json:"hostKeyStatus"` // "trusted" | "unknown" | "mismatch"
	KnownHostsMatch    bool   `json:"knownHostsMatch"`
	Authenticated      bool   `json:"authenticated"`
}

// StagedSSHKey describes a private key file read by the backend and kept in memory
// until the profile is saved, so key material never round-trips through the UI.
type StagedSSHKey struct {
	Token           string `json:"token"`
	FileName        string `json:"fileName"`
	Format          string `json:"format"`
	Encrypted       bool   `json:"encrypted"`
	KeyType         string `json:"keyType"`
	PublicKeySHA256 string `json:"publicKeySha256"`
}

// MCPClientTarget describes an MCP-capable client that dbridge can configure.
type MCPClientTarget struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ConfigPath  string `json:"configPath"`
	Format      string `json:"format"` // "json" | "toml"
	Detected    bool   `json:"detected"`
	Configured  bool   `json:"configured"`
	Workspace   bool   `json:"workspace"`
}
