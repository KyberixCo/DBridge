package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"oramcp/backend/audit"
	"oramcp/backend/coderepo"
	"oramcp/backend/hardening"
	"oramcp/backend/integrations"
	"oramcp/backend/mcp"
	"oramcp/backend/memory"
	"oramcp/backend/models"
	"oramcp/backend/oracle"
	"oramcp/backend/security"
	"oramcp/backend/sshbridge"
	"oramcp/backend/storage"
)

// App struct manages application state and exposes methods to Wails frontend.
type App struct {
	ctx                  context.Context
	configMgr            *storage.ConfigManager
	oracleMgr            *oracle.ClientManager
	auditMgr             *audit.AuditManager
	traces               *audit.TraceStore
	traceMaintenanceDone chan struct{}
	mcpServer            *mcp.MCPServer
	sshMgr               *sshbridge.Manager

	memoryMgr      *memory.Manager
	hardeningStore *hardening.Store

	code coderepo.Session // Repository of the desktop code explorer.

	httpToken string
	cancelBg  context.CancelFunc

	stagedMu   sync.Mutex
	stagedKeys map[string]stagedKey
}

type stagedKey struct {
	name    string
	content string
	expires time.Time
}

// NewApp creates a new App application struct.
func NewApp() *App {
	cfg, err := storage.NewConfigManager()
	if err != nil {
		fmt.Printf("Warning: Failed to load config: %v\n", err)
	}

	ora := oracle.NewClientManager()
	aud := audit.NewAuditManager(500)
	if cfg != nil {
		if err := aud.EnablePersistence(filepath.Join(cfg.Dir(), "audit")); err != nil {
			fmt.Printf("Warning: audit persistence disabled: %v\n", err)
		}
	}
	srv := mcp.NewMCPServer(cfg, ora, aud)
	var traces *audit.TraceStore
	if cfg != nil {
		var traceErr error
		traces, traceErr = attachTraces(srv, cfg.Dir())
		if traceErr != nil {
			fmt.Fprintln(os.Stderr, "dbridge: MCP trace storage is unavailable:", traceErr)
		}
	}
	sshMgr := sshbridge.NewManager()
	srv.SetSSHExecutor(sshMgr)

	token := ""
	if cfg != nil {
		if t, err := cfg.GetHTTPToken(); err == nil {
			token = t
		} else {
			fmt.Printf("Warning: could not persist HTTP token in OS keychain (%v); using an ephemeral token\n", err)
		}
	}
	if token == "" {
		token = randomHex(32)
	}
	srv.SetHTTPToken(token)
	mem, hard := openKnowledgeServices()
	srv.AttachKnowledge(mem, hard)

	return &App{
		configMgr:      cfg,
		oracleMgr:      ora,
		auditMgr:       aud,
		traces:         traces,
		mcpServer:      srv,
		sshMgr:         sshMgr,
		httpToken:      token,
		stagedKeys:     make(map[string]stagedKey),
		memoryMgr:      mem,
		hardeningStore: hard,
	}
}

func randomHex(n int) string {
	raw := make([]byte, n)
	_, _ = rand.Read(raw)
	return hex.EncodeToString(raw)
}

// startup is called when the app starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Hook audit listener to emit live frontend events
	a.auditMgr.AddListener(func(entry models.AuditLogEntry) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "mcp:audit", entry)
		}
	})

	// Surface MCP activity from IDE-launched STDIO processes in the audit view.
	bg, cancel := context.WithCancel(context.Background())
	a.cancelBg = cancel
	go a.auditMgr.Follow(bg, 2*time.Second)
	if a.traces != nil {
		a.traceMaintenanceDone = make(chan struct{})
		go func() {
			defer close(a.traceMaintenanceDone)
			maintainTraces(bg, a.traces)
		}()
	}

	// Start local MCP HTTP/SSE server
	port := a.configMgr.GetMCPPort()
	if err := a.mcpServer.StartHTTP(port); err != nil {
		fmt.Printf("Error starting MCP HTTP server: %v\n", err)
	} else {
		fmt.Printf("MCP HTTP/SSE server started on port %d\n", port)
	}
}

// domReady applies the initial window state once the native window is ready.
func (a *App) domReady(ctx context.Context) {
	screens, err := runtime.ScreenGetAll(ctx)
	if err != nil {
		runtime.LogWarningf(ctx, "Could not detect startup screen: %v", err)
		return
	}
	for _, screen := range screens {
		if !screen.IsCurrent {
			continue
		}
		// Physical pixels identify 1080p even when OS display scaling is enabled.
		size := screen.PhysicalSize
		if size.Width <= 0 || size.Height <= 0 {
			size = screen.Size
		}
		if size.Width == 1920 && size.Height == 1080 {
			runtime.WindowMaximise(ctx)
		}
		return
	}
}

// shutdown is called when the app closes.
func (a *App) shutdown(ctx context.Context) {
	a.code.Close()
	if a.mcpServer != nil {
		_ = a.mcpServer.StopHTTP()
	}
	if a.cancelBg != nil {
		a.cancelBg()
	}
	if a.traceMaintenanceDone != nil {
		<-a.traceMaintenanceDone
	}
	if a.traces != nil {
		_ = a.traces.Close()
	}
	if a.sshMgr != nil {
		a.sshMgr.Close()
	}
	if a.memoryMgr != nil {
		a.memoryMgr.CloseAll()
	}
	if a.hardeningStore != nil {
		_ = a.hardeningStore.Close()
	}
}

// --- Connection Management ---

func (a *App) GetConnections() []models.ConnectionProfile {
	return a.configMgr.GetConnections()
}

func (a *App) SaveConnection(profile models.ConnectionProfile) (*models.ConnectionProfile, error) {
	if profile.ID == "" {
		profile.ID = fmt.Sprintf("conn-%d", time.Now().UnixNano())
		profile.CreatedAt = time.Now()
	}
	profile.UpdatedAt = time.Now()

	// Invalidate any existing pool if host/user changed
	a.oracleMgr.InvalidatePool(profile.ID)

	if err := a.configMgr.SaveConnection(profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (a *App) DeleteConnection(id string) error {
	a.oracleMgr.InvalidatePool(id)
	if err := a.configMgr.DeleteConnection(id); err != nil {
		return err
	}
	a.unlinkFromProjects(hardening.ResourceConnection, id)
	return nil
}

// SetConnectionGlobal makes a DB connection visible to agents in every context
// (true) or only inside the projects that link it (false).
func (a *App) SetConnectionGlobal(id string, global bool) error {
	if err := a.configMgr.SetConnectionGlobal(id, global); err != nil {
		return err
	}
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "connection_visibility", Kind: "mcp", Target: id, Allowed: true, Reason: fmt.Sprintf("operator set global=%v", global)})
	return nil
}

// SetSSHGlobal makes an SSH host visible to agents in every context (true) or
// only inside the projects that link it (false).
func (a *App) SetSSHGlobal(id string, global bool) error {
	profile, _ := a.configMgr.GetSSHProfile(id)
	if err := a.configMgr.SetSSHGlobal(id, global); err != nil {
		return err
	}
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "ssh_visibility", Kind: "ssh", Target: profile.Name, Allowed: true, Reason: fmt.Sprintf("operator set global=%v", global)})
	return nil
}

// unlinkFromProjects drops a deleted resource from every project; a failure is
// reported but does not undo the deletion (resolution ignores unknown IDs).
func (a *App) unlinkFromProjects(kind, id string) {
	if a.hardeningStore == nil {
		return
	}
	if err := a.hardeningStore.UnlinkResource(kind, id); err != nil {
		fmt.Fprintf(os.Stderr, "dbridge: unlink %s %s from projects: %v\n", kind, id, err)
	}
}

func (a *App) SetActiveConnection(id string) error {
	return a.configMgr.SetActiveConnection(id)
}

func (a *App) GetActiveConnection() *models.ConnectionProfile {
	return a.configMgr.GetActiveConnection()
}

func (a *App) TestConnection(profile models.ConnectionProfile) models.ConnectionTestResult {
	if profile.Password == "" && profile.ID != "" {
		if existing := a.configMgr.GetConnectionWithSecret(profile.ID); existing != nil && existing.Password != "" {
			profile.Password = existing.Password
		}
	}
	return a.oracleMgr.TestConnection(profile)
}

// --- Database Operations ---

func (a *App) resolveConnection(connID string) (*models.ConnectionProfile, error) {
	if connID != "" {
		conn := a.configMgr.GetConnectionWithSecret(connID)
		if conn != nil {
			return conn, nil
		}
	}
	active := a.configMgr.GetActiveConnection()
	if active == nil {
		return nil, fmt.Errorf("no Oracle connection available. Please configure and select a connection.")
	}
	return active, nil
}

func (a *App) GetSchemaObjects(connID string) (*models.SchemaInfo, error) {
	conn, err := a.resolveConnection(connID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.oracleMgr.GetSchemaObjects(ctx, *conn)
}

func (a *App) GetTableSchema(connID string, tableName string) ([]models.ColumnInfo, error) {
	conn, err := a.resolveConnection(connID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.oracleMgr.GetTableSchema(ctx, *conn, tableName)
}

func (a *App) ExecuteQuery(connID string, query string, maxRows int) (*models.QueryResult, error) {
	conn, err := a.resolveConnection(connID)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return a.oracleMgr.ExecuteQuery(ctx, *conn, query, maxRows)
}

func (a *App) ExecutePLSQL(connID string, block string) (*models.PLSQLResult, error) {
	conn, err := a.resolveConnection(connID)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	return a.oracleMgr.ExecutePLSQL(ctx, *conn, block)
}

// --- Security & Policy Management ---

func (a *App) GetSecurityPolicy() models.SecurityPolicy {
	return a.configMgr.GetSecurityPolicy()
}

func (a *App) SaveSecurityPolicy(policy models.SecurityPolicy) error {
	return a.configMgr.SaveSecurityPolicy(policy)
}

func (a *App) ValidateQueryTest(query string) map[string]interface{} {
	policy := a.configMgr.GetSecurityPolicy()
	allowed, reason := security.ValidateQuery(query, policy)
	return map[string]interface{}{
		"allowed": allowed,
		"reason":  reason,
	}
}

// --- MCP Server & Audit Management ---

func (a *App) GetMCPServerStatus() models.MCPServerStatus {
	return a.mcpServer.GetStatus()
}

func (a *App) RestartMCPServer(port int) error {
	_ = a.mcpServer.StopHTTP()
	if port <= 0 {
		port = a.configMgr.GetMCPPort()
	}
	_ = a.configMgr.SetMCPPort(port)
	return a.mcpServer.StartHTTP(port)
}

func (a *App) GetAuditLogs() []models.AuditLogEntry {
	return a.auditMgr.GetEntries()
}

func (a *App) ClearAuditLogs() error {
	a.auditMgr.Clear()
	return nil
}

// --- MCP Client Discovery & Configuration ---

// DetectMCPClients lists IDE/agent clients, whether they are installed and configured.
func (a *App) DetectMCPClients(workspaceDir string) []models.MCPClientTarget {
	return integrations.Targets(workspaceDir)
}

// ConfigureMCPClient registers dbridge in a client. transport is "stdio" or "http".
func (a *App) ConfigureMCPClient(clientID, workspaceDir, transport string, inspect, noSSH bool) (string, error) {
	return integrations.Configure(clientID, integrations.Options{
		Transport:    transport,
		Inspect:      inspect,
		NoSSH:        noSSH,
		Port:         a.configMgr.GetMCPPort(),
		Token:        a.httpToken,
		WorkspaceDir: workspaceDir,
	})
}

// GetMCPLaunchCommand returns the STDIO command line clients should run.
func (a *App) GetMCPLaunchCommand() (map[string]interface{}, error) {
	exe, err := integrations.ResolveExecutable()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"command": exe, "args": integrations.LaunchArgs(integrations.Options{})}, nil
}

// SelectWorkspaceFolder asks for a project folder for workspace-scoped configuration.
func (a *App) SelectWorkspaceFolder() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context is not ready")
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select workspace folder"})
}

// GetMCPHTTPToken returns the bearer token required by the local HTTP transport.
func (a *App) GetMCPHTTPToken() string { return a.httpToken }

// RotateMCPHTTPToken invalidates the current HTTP token immediately.
func (a *App) RotateMCPHTTPToken() (string, error) {
	token, err := a.configMgr.RotateHTTPToken()
	if err != nil {
		return "", err
	}
	a.httpToken = token
	a.mcpServer.SetHTTPToken(token)
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "rotate_http_token", Kind: "mcp", Allowed: true, Reason: "operator rotated the HTTP bearer token"})
	return token, nil
}

// --- Audit integrity ---

// VerifyAuditLog recomputes the hash chains of the persistent audit log.
func (a *App) VerifyAuditLog() models.AuditVerification {
	dir := a.auditMgr.Dir()
	if dir == "" {
		return models.AuditVerification{OK: false, Problems: []string{"audit persistence is disabled"}, Files: []string{}}
	}
	return audit.Verify(dir)
}

// GetAuditLogDir returns where the append-only audit files live.
func (a *App) GetAuditLogDir() string { return a.auditMgr.Dir() }

// --- SSH Bridge ---

func (a *App) GetSSHProfiles() []models.SSHProfile {
	return a.configMgr.GetSSHProfiles()
}

// StageSSHKeyFile reads a private key chosen by the operator and keeps it in backend
// memory; the UI only receives a short-lived token and the key's public metadata.
func (a *App) StageSSHKeyFile() (*models.StagedSSHKey, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("application context is not ready")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select SSH private key (OpenSSH, PEM or PuTTY .ppk)",
		Filters: []runtime.FileFilter{
			{DisplayName: "Private keys (*.ppk, *.pem, id_*)", Pattern: "*.ppk;*.pem;*.key;id_*"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > sshbridge.MaxPrivateKeySize {
		return nil, fmt.Errorf("file is too large to be a private key")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	keyInfo, err := sshbridge.InspectPrivateKey(data, nil)
	if err != nil {
		return nil, err
	}
	token := randomHex(16)
	a.stagedMu.Lock()
	for t, k := range a.stagedKeys {
		if time.Now().After(k.expires) {
			delete(a.stagedKeys, t)
		}
	}
	a.stagedKeys[token] = stagedKey{name: filepath.Base(path), content: string(data), expires: time.Now().Add(15 * time.Minute)}
	a.stagedMu.Unlock()
	return &models.StagedSSHKey{
		Token: token, FileName: filepath.Base(path), Format: keyInfo.Format, Encrypted: keyInfo.Encrypted,
		KeyType: keyInfo.KeyType, PublicKeySHA256: keyInfo.PublicKeySHA256,
	}, nil
}

func (a *App) stagedKey(token string, consume bool) (stagedKey, bool) {
	a.stagedMu.Lock()
	defer a.stagedMu.Unlock()
	k, ok := a.stagedKeys[token]
	if !ok || time.Now().After(k.expires) {
		delete(a.stagedKeys, token)
		return stagedKey{}, false
	}
	if consume {
		delete(a.stagedKeys, token)
	}
	return k, true
}

// resolveSSHCredentials merges secrets typed in the form with those already stored.
func (a *App) resolveSSHCredentials(p *models.SSHProfile, consumeStaged bool) (sshbridge.Credentials, error) {
	var stored storage.SSHSecrets
	if p.ID != "" {
		if _, ok := a.configMgr.GetSSHProfile(p.ID); ok {
			var err error
			if stored, err = a.configMgr.GetSSHSecrets(p.ID); err != nil {
				return sshbridge.Credentials{}, err
			}
		}
	}
	if p.StagedKeyToken != "" {
		k, ok := a.stagedKey(p.StagedKeyToken, consumeStaged)
		if !ok {
			return sshbridge.Credentials{}, errors.New("the selected key file expired; select it again")
		}
		p.PrivateKey, p.KeyFileName = k.content, k.name
	}
	creds := sshbridge.Credentials{Password: stored.Password, PrivateKey: stored.PrivateKey, Passphrase: stored.Passphrase}
	if p.Password != "" {
		creds.Password = p.Password
	}
	if p.PrivateKey != "" {
		creds.PrivateKey = p.PrivateKey
	}
	if p.KeyPassphrase != "" {
		creds.Passphrase = p.KeyPassphrase
	} else if p.ClearPassphrase {
		creds.Passphrase = ""
	}
	return creds, nil
}

func (a *App) SaveSSHProfile(p models.SSHProfile) (*models.SSHProfile, error) {
	isNew := p.ID == ""
	if isNew {
		p.ID = "ssh-" + randomHex(8)
		p.CreatedAt = time.Now()
	}
	p.UpdatedAt = time.Now()
	p.Policy = sshbridge.NormalizePolicy(p.Policy)
	if err := sshbridge.ValidatePolicy(p.Policy); err != nil {
		return nil, err
	}
	creds, err := a.resolveSSHCredentials(&p, true)
	if err != nil {
		return nil, err
	}
	switch p.AuthMethod {
	case models.SSHAuthKey:
		if creds.PrivateKey == "" {
			return nil, errors.New("a private key is required for key authentication")
		}
		info, err := sshbridge.InspectPrivateKey([]byte(creds.PrivateKey), []byte(creds.Passphrase))
		if err != nil {
			return nil, err
		}
		if info.PublicKeySHA256 == "" {
			return nil, errors.New("the private key is encrypted: enter its passphrase so DBridge can use it unattended")
		}
		if p.PrivateKey != "" {
			p.KeyFormat, p.KeyType, p.PublicKeySHA256 = info.Format, info.KeyType, info.PublicKeySHA256
			if p.KeyFileName == "" {
				p.KeyFileName = "pasted key"
			}
		}
	case models.SSHAuthPassword:
		if creds.Password == "" {
			return nil, errors.New("a password is required for password authentication")
		}
	}
	saved, err := a.configMgr.SaveSSHProfile(p)
	a.sshMgr.Invalidate(p.ID)
	if err != nil {
		return nil, err
	}
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "ssh_profile_saved", Kind: "ssh", Target: saved.Name, Allowed: true, Reason: fmt.Sprintf("operator saved SSH profile (mode %s, mcp %v)", saved.Policy.Mode, saved.MCPEnabled)})
	return &saved, nil
}

func (a *App) DeleteSSHProfile(id string) error {
	a.sshMgr.Invalidate(id)
	profile, _ := a.configMgr.GetSSHProfile(id)
	if err := a.configMgr.DeleteSSHProfile(id); err != nil {
		return err
	}
	a.unlinkFromProjects(hardening.ResourceSSH, id)
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "ssh_profile_deleted", Kind: "ssh", Target: profile.Name, Allowed: true, Reason: "operator deleted SSH profile and its keychain secrets"})
	return nil
}

// TestSSHProfile checks reachability and, once the host key is trusted, authentication.
func (a *App) TestSSHProfile(p models.SSHProfile) models.SSHTestResult {
	if p.Port == 0 {
		p.Port = 22
	}
	if stored, ok := a.configMgr.GetSSHProfile(p.ID); ok && stored.Host == p.Host && stored.Port == p.Port {
		p.HostKeyFingerprint = stored.HostKeyFingerprint
	} else {
		p.HostKeyFingerprint = ""
	}
	creds, err := a.resolveSSHCredentials(&p, false)
	if err != nil {
		return models.SSHTestResult{Message: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return a.sshMgr.Test(ctx, p, creds)
}

// TrustSSHHostKey pins a fingerprint returned by TestSSHProfile.
func (a *App) TrustSSHHostKey(id, fingerprint, algorithm string) (*models.SSHProfile, error) {
	saved, err := a.configMgr.TrustSSHHostKey(id, fingerprint, algorithm)
	a.sshMgr.Invalidate(id)
	if err != nil {
		return nil, err
	}
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "ssh_host_key_trusted", Kind: "ssh", Target: saved.Name, Query: fingerprint, Allowed: true, Reason: "operator pinned host key " + algorithm})
	return &saved, nil
}

// SetSSHProfileMCPEnabled exposes or hides a host from MCP agents.
func (a *App) SetSSHProfileMCPEnabled(id string, enabled bool) (*models.SSHProfile, error) {
	saved, err := a.configMgr.SetSSHMCPEnabled(id, enabled)
	if err != nil {
		return nil, err
	}
	if !enabled {
		a.sshMgr.Invalidate(id)
	}
	a.auditMgr.Record(models.AuditLogEntry{ClientInfo: "desktop-ui", ToolName: "ssh_mcp_access", Kind: "ssh", Target: saved.Name, Allowed: true, Reason: fmt.Sprintf("operator set MCP access to %v", enabled)})
	return &saved, nil
}

// GetDefaultSSHPolicy returns the secure defaults for new hosts.
func (a *App) GetDefaultSSHPolicy() models.SSHPolicy { return models.DefaultSSHPolicy() }

// --- TNS Discovery & Parsing ---

func (a *App) SelectTNSFile() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context is not ready")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select tnsnames.ora",
		Filters: []runtime.FileFilter{
			{DisplayName: "Oracle TNS Files (*.ora)", Pattern: "*.ora"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

func (a *App) DetectTNSFiles() []string {
	return oracle.DetectTNSFiles()
}

func (a *App) ParseTNSFile(filePath string) ([]models.TNSEntry, error) {
	return oracle.ParseTNSFile(filePath)
}

// --- DBeaver Discovery & Parsing ---

func (a *App) SelectDBeaverFile() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context is not ready")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select DBeaver data-sources.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "DBeaver Data Sources (data-sources.json)", Pattern: "*.json"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

func (a *App) DetectDBeaverFiles() []string {
	return oracle.DetectDBeaverFiles()
}

func (a *App) ParseDBeaverFile(filePath string) ([]models.ConnectionProfile, error) {
	return oracle.ParseDBeaverFile(filePath)
}

// --- SQL File Management ---

func (a *App) OpenSQLFile() (map[string]string, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("application context not ready")
	}

	selected, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open SQL Script",
		Filters: []runtime.FileFilter{
			{DisplayName: "SQL Scripts (*.sql)", Pattern: "*.sql"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || selected == "" {
		return nil, err
	}

	data, err := os.ReadFile(selected)
	if err != nil {
		return nil, fmt.Errorf("failed to read SQL file %s: %w", selected, err)
	}

	return map[string]string{
		"path":    selected,
		"name":    filepath.Base(selected),
		"content": string(data),
	}, nil
}

func (a *App) SaveSQLFile(filePath string, content string) (map[string]string, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("application context not ready")
	}

	if filePath == "" {
		selected, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           "Save SQL Script",
			DefaultFilename: "query.sql",
			Filters: []runtime.FileFilter{
				{DisplayName: "SQL Scripts (*.sql)", Pattern: "*.sql"},
				{DisplayName: "All Files (*.*)", Pattern: "*.*"},
			},
		})
		if err != nil || selected == "" {
			return nil, err
		}
		filePath = selected
	}

	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to save SQL file %s: %w", filePath, err)
	}

	return map[string]string{
		"path": filePath,
		"name": filepath.Base(filePath),
	}, nil
}
