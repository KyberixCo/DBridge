package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"oramcp/backend/models"
)

// AppConfig is the root configuration structure saved on disk.
type AppConfig struct {
	ActiveConnectionID string                     `json:"activeConnectionId"`
	Connections        []models.ConnectionProfile `json:"connections"`
	SecurityPolicy     models.SecurityPolicy      `json:"securityPolicy"`
	MCPPort            int                        `json:"mcpPort"`
	SSHProfiles        []models.SSHProfile        `json:"sshProfiles"`
	// ContextModelVersion records the project/global context migration.
	// Version 0 (older configs) means every resource predates projects.
	ContextModelVersion int `json:"contextModelVersion"`
}

// currentContextModel is the context model version written by this build.
const currentContextModel = 1

// ConfigManager handles loading and persisting configurations safely.
type ConfigManager struct {
	mu        sync.RWMutex
	filePath  string
	config    AppConfig
	secretMgr *SecretManager

	// loaded is true once a configuration file has been read successfully.
	loaded bool

	// Last observed on-disk state, used to pick up edits made by another dbridge process.
	modTime time.Time
	size    int64
}

// NewConfigManager initializes the configuration manager and loads existing configuration.
func NewConfigManager() (*ConfigManager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	dir := filepath.Join(home, ".oramcp")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	cfgPath := filepath.Join(dir, "config.json")

	cm := &ConfigManager{
		filePath:  cfgPath,
		secretMgr: NewSecretManager(),
		config: AppConfig{
			Connections:    make([]models.ConnectionProfile, 0),
			SecurityPolicy: models.DefaultSecurityPolicy(),
			MCPPort:        8085,
			SSHProfiles:    make([]models.SSHProfile, 0),

			ContextModelVersion: currentContextModel,
		},
	}

	if err := cm.load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Never silently replace a damaged config with defaults: keep a copy for recovery.
			backup := fmt.Sprintf("%s.corrupt-%d", cfgPath, time.Now().Unix())
			_ = os.Rename(cfgPath, backup)
			fmt.Fprintf(os.Stderr, "dbridge: configuration was unreadable (%v); moved to %s\n", err, backup)
		}
		_ = cm.save()
	}

	return cm, nil
}

// RefreshIfChanged reloads the configuration when another process (for example the
// desktop UI while an IDE runs dbridge over STDIO) changed it. Revoking SSH access in
// the UI therefore takes effect on the next tool call.
func (cm *ConfigManager) RefreshIfChanged() error {
	if cm == nil || cm.filePath == "" {
		return nil
	}
	info, err := os.Stat(cm.filePath)
	if err != nil {
		return err
	}
	cm.mu.RLock()
	unchanged := info.ModTime().Equal(cm.modTime) && info.Size() == cm.size
	cm.mu.RUnlock()
	if unchanged {
		return nil
	}
	cm.mu.Lock()
	defer cm.mu.Unlock()
	return cm.load()
}

func (cm *ConfigManager) load() error {
	data, err := os.ReadFile(cm.filePath)
	if err != nil {
		return err
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	if info, err := os.Stat(cm.filePath); err == nil {
		cm.modTime, cm.size = info.ModTime(), info.Size()
	}
	if cfg.SSHProfiles == nil {
		cfg.SSHProfiles = make([]models.SSHProfile, 0)
	}
	for i := range cfg.SSHProfiles {
		scrubSSHSecrets(&cfg.SSHProfiles[i])
	}
	if cfg.MCPPort == 0 {
		cfg.MCPPort = 8085
	}
	if cfg.SecurityPolicy.Mode == "" {
		cfg.SecurityPolicy = models.DefaultSecurityPolicy()
	}

	// Automatic Migration: check for any plain text passwords in config.json
	// and transfer them into the native OS Keychain, then scrub them from disk.
	migrated := false
	for i, c := range cfg.Connections {
		if c.Password != "" {
			_ = cm.secretMgr.SetPassword(c.ID, c.Password)
			cfg.Connections[i].Password = "" // scrub from memory/json
			migrated = true
		}
	}

	// Context migration: resources created before projects existed were visible
	// to every agent, so they become global to keep that behavior.
	// A file without the version that appears after this process already ran
	// the current model was rewritten by an older dbridge binary: keep the known
	// visibility and leave unknown resources project-only instead of widening
	// access to everything.
	if cfg.ContextModelVersion < currentContextModel {
		downgraded := cm.loaded && cm.config.ContextModelVersion >= currentContextModel
		connGlobal, sshGlobal := map[string]bool{}, map[string]bool{}
		for _, c := range cm.config.Connections {
			connGlobal[c.ID] = c.Global
		}
		for _, p := range cm.config.SSHProfiles {
			sshGlobal[p.ID] = p.Global
		}
		for i := range cfg.Connections {
			cfg.Connections[i].Global = !downgraded || connGlobal[cfg.Connections[i].ID]
		}
		for i := range cfg.SSHProfiles {
			cfg.SSHProfiles[i].Global = !downgraded || sshGlobal[cfg.SSHProfiles[i].ID]
		}
		cfg.ContextModelVersion = currentContextModel
		migrated = true
	}

	cm.config = cfg
	cm.loaded = true

	if migrated {
		_ = cm.save()
	}

	return nil
}

func (cm *ConfigManager) save() error {
	// Guarantee that passwords are never written to disk in plain text
	scrubbedConfig := cm.config
	scrubbedConns := make([]models.ConnectionProfile, len(cm.config.Connections))
	for i, c := range cm.config.Connections {
		scrubbed := c
		scrubbed.Password = "" // strip
		scrubbedConns[i] = scrubbed
	}
	scrubbedConfig.Connections = scrubbedConns
	scrubbedSSH := make([]models.SSHProfile, len(cm.config.SSHProfiles))
	for i, p := range cm.config.SSHProfiles {
		scrubSSHSecrets(&p)
		scrubbedSSH[i] = p
	}
	scrubbedConfig.SSHProfiles = scrubbedSSH

	data, err := json.MarshalIndent(scrubbedConfig, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(cm.filePath, data, 0600); err != nil {
		return err
	}
	if info, err := os.Stat(cm.filePath); err == nil {
		cm.modTime, cm.size = info.ModTime(), info.Size()
	}
	return nil
}

// writeFileAtomic writes via a synced temporary file and rename, so readers in other
// processes never observe a partially written file and a crash cannot truncate it.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_ = tmp.Chmod(perm) // CreateTemp already uses 0600; Windows ignores POSIX modes.
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func scrubSSHSecrets(p *models.SSHProfile) {
	p.Password, p.PrivateKey, p.KeyPassphrase, p.StagedKeyToken = "", "", "", ""
	p.ClearPassphrase = false
}

// GetConfig returns a copy of the configuration.
func (cm *ConfigManager) GetConfig() AppConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config
}

// GetConnections returns all saved connection profiles (with passwords scrubbed).
func (cm *ConfigManager) GetConnections() []models.ConnectionProfile {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	res := make([]models.ConnectionProfile, len(cm.config.Connections))
	for i, c := range cm.config.Connections {
		res[i] = c
		res[i].Password = "" // secure
	}
	return res
}

// SaveConnection creates or updates a connection profile and securely vaults password in OS Keychain.
func (cm *ConfigManager) SaveConnection(profile models.ConnectionProfile) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// If password was provided, store in OS Keychain
	if profile.Password != "" {
		if err := cm.secretMgr.SetPassword(profile.ID, profile.Password); err != nil {
			return err
		}
	}

	// Scrub password for local state
	sanitized := profile
	sanitized.Password = ""

	found := false
	for i, c := range cm.config.Connections {
		if c.ID == profile.ID {
			// Visibility changes only through SetConnectionGlobal, so editing a
			// profile from a form that does not carry the flag cannot widen or
			// narrow what agents see.
			sanitized.Global = c.Global
			cm.config.Connections[i] = sanitized
			found = true
			break
		}
	}
	if !found {
		cm.config.Connections = append(cm.config.Connections, sanitized)
	}

	// If no active connection is set, set this one
	if cm.config.ActiveConnectionID == "" {
		cm.config.ActiveConnectionID = profile.ID
	}

	return cm.save()
}

// DeleteConnection removes a connection from config and purges its secret from OS Keychain.
func (cm *ConfigManager) DeleteConnection(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Remove secret from OS Keychain
	_ = cm.secretMgr.DeletePassword(id)

	filtered := make([]models.ConnectionProfile, 0, len(cm.config.Connections))
	for _, c := range cm.config.Connections {
		if c.ID != id {
			filtered = append(filtered, c)
		}
	}
	cm.config.Connections = filtered

	if cm.config.ActiveConnectionID == id {
		if len(cm.config.Connections) > 0 {
			cm.config.ActiveConnectionID = cm.config.Connections[0].ID
		} else {
			cm.config.ActiveConnectionID = ""
		}
	}

	return cm.save()
}

// SetActiveConnection sets the active connection ID.
func (cm *ConfigManager) SetActiveConnection(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	previous := cm.config.ActiveConnectionID
	cm.config.ActiveConnectionID = id
	if err := cm.save(); err != nil {
		cm.config.ActiveConnectionID = previous
		return err
	}
	return nil
}

// GetActiveConnection returns the currently selected connection profile with its decrypted password from OS Keychain.
func (cm *ConfigManager) GetActiveConnection() *models.ConnectionProfile {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var target *models.ConnectionProfile
	for _, c := range cm.config.Connections {
		if c.ID == cm.config.ActiveConnectionID {
			cpy := c
			target = &cpy
			break
		}
	}
	if target == nil && len(cm.config.Connections) > 0 {
		cpy := cm.config.Connections[0]
		target = &cpy
	}

	if target != nil {
		// Populate password from OS Keychain
		pass, _ := cm.secretMgr.GetPassword(target.ID)
		target.Password = pass
	}

	return target
}

// GetConnectionWithSecret returns a specific connection profile with password populated from OS Keychain.
func (cm *ConfigManager) GetConnectionWithSecret(id string) *models.ConnectionProfile {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, c := range cm.config.Connections {
		if c.ID == id {
			cpy := c
			pass, _ := cm.secretMgr.GetPassword(c.ID)
			cpy.Password = pass
			return &cpy
		}
	}
	return nil
}

// GetSecurityPolicy returns the active security policy.
func (cm *ConfigManager) GetSecurityPolicy() models.SecurityPolicy {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config.SecurityPolicy
}

// SaveSecurityPolicy updates and persists the security policy.
func (cm *ConfigManager) SaveSecurityPolicy(policy models.SecurityPolicy) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.config.SecurityPolicy = policy
	return cm.save()
}

// GetMCPPort returns the configured MCP HTTP/SSE server port.
func (cm *ConfigManager) GetMCPPort() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	if cm.config.MCPPort <= 0 {
		return 8085
	}
	return cm.config.MCPPort
}

// SetMCPPort updates the configured port.
func (cm *ConfigManager) SetMCPPort(port int) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.config.MCPPort = port
	return cm.save()
}

// SSHSecrets are the keychain-held credentials of one SSH profile.
type SSHSecrets struct {
	Password   string
	PrivateKey string
	Passphrase string
}

func sshSecretKey(id, kind string) string { return "ssh:" + id + ":" + kind }

// GetSSHProfiles returns all SSH profiles without secret material.
func (cm *ConfigManager) GetSSHProfiles() []models.SSHProfile {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	out := make([]models.SSHProfile, len(cm.config.SSHProfiles))
	copy(out, cm.config.SSHProfiles)
	for i := range out {
		scrubSSHSecrets(&out[i])
		out[i].Policy.AllowedCommands = append([]string{}, out[i].Policy.AllowedCommands...)
		out[i].Policy.DeniedPatterns = append([]string{}, out[i].Policy.DeniedPatterns...)
	}
	return out
}

// GetSSHProfile returns one profile without secrets.
func (cm *ConfigManager) GetSSHProfile(id string) (models.SSHProfile, bool) {
	for _, p := range cm.GetSSHProfiles() {
		if p.ID == id {
			return p, true
		}
	}
	return models.SSHProfile{}, false
}

// GetSSHSecrets resolves credentials from the OS keychain. Only the SSH bridge should call it.
func (cm *ConfigManager) GetSSHSecrets(id string) (SSHSecrets, error) {
	var s SSHSecrets
	var err error
	if s.Password, err = cm.secretMgr.GetPassword(sshSecretKey(id, "password")); err != nil {
		return s, err
	}
	if s.PrivateKey, err = cm.secretMgr.GetLargeSecret(sshSecretKey(id, "key")); err != nil {
		return s, err
	}
	if s.Passphrase, err = cm.secretMgr.GetPassword(sshSecretKey(id, "passphrase")); err != nil {
		return s, err
	}
	return s, nil
}

// SaveSSHProfile creates or updates a profile. Secrets present in the profile are moved
// into the keychain; host-key trust fields are preserved from the stored profile and can
// only change through TrustSSHHostKey. Changing the endpoint revokes trust and MCP access.
func (cm *ConfigManager) SaveSSHProfile(p models.SSHProfile) (models.SSHProfile, error) {
	p.Name, p.Host, p.Username = strings.TrimSpace(p.Name), strings.TrimSpace(p.Host), strings.TrimSpace(p.Username)
	if p.ID == "" || p.Name == "" || p.Host == "" || p.Username == "" {
		return p, errors.New("SSH profile requires id, name, host and username")
	}
	if strings.ContainsAny(p.Host, " \t\r\n/@") {
		return p, errors.New("host must be a hostname or IP address")
	}
	if p.Port == 0 {
		p.Port = 22
	}
	if p.Port < 1 || p.Port > 65535 {
		return p, errors.New("port must be between 1 and 65535")
	}
	if p.AuthMethod != models.SSHAuthPassword && p.AuthMethod != models.SSHAuthKey {
		return p, errors.New("auth method must be password or key")
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	index := -1
	for i, existing := range cm.config.SSHProfiles {
		if existing.ID == p.ID {
			index = i
			break
		}
	}
	if index >= 0 {
		old := cm.config.SSHProfiles[index]
		p.CreatedAt = old.CreatedAt
		p.Global = old.Global // changed only through SetSSHGlobal
		p.HostKeyFingerprint, p.HostKeyAlgorithm, p.HostKeyTrustedAt = old.HostKeyFingerprint, old.HostKeyAlgorithm, old.HostKeyTrustedAt
		p.HasPassword, p.HasPrivateKey, p.HasPassphrase = old.HasPassword, old.HasPrivateKey, old.HasPassphrase
		if p.PrivateKey == "" {
			p.KeyFileName, p.KeyFormat, p.KeyType, p.PublicKeySHA256 = old.KeyFileName, old.KeyFormat, old.KeyType, old.PublicKeySHA256
		}
		if !strings.EqualFold(old.Host, p.Host) || old.Port != p.Port {
			p.HostKeyFingerprint, p.HostKeyAlgorithm, p.HostKeyTrustedAt = "", "", nil
		}
	} else {
		p.HostKeyFingerprint, p.HostKeyAlgorithm, p.HostKeyTrustedAt = "", "", nil
		p.HasPassword, p.HasPrivateKey, p.HasPassphrase = false, false, false
	}
	if p.HostKeyFingerprint == "" {
		p.MCPEnabled = false
	}

	sm := cm.secretMgr
	switch p.AuthMethod {
	case models.SSHAuthPassword:
		if p.Password != "" {
			if err := sm.SetPassword(sshSecretKey(p.ID, "password"), p.Password); err != nil {
				return p, err
			}
			p.HasPassword = true
		}
		_ = sm.DeleteLargeSecret(sshSecretKey(p.ID, "key"))
		_ = sm.DeletePassword(sshSecretKey(p.ID, "passphrase"))
		p.HasPrivateKey, p.HasPassphrase = false, false
		p.KeyFileName, p.KeyFormat, p.KeyType, p.PublicKeySHA256 = "", "", "", ""
	case models.SSHAuthKey:
		if p.PrivateKey != "" {
			if err := sm.SetLargeSecret(sshSecretKey(p.ID, "key"), p.PrivateKey); err != nil {
				return p, err
			}
			p.HasPrivateKey = true
		}
		if p.KeyPassphrase != "" {
			if err := sm.SetPassword(sshSecretKey(p.ID, "passphrase"), p.KeyPassphrase); err != nil {
				return p, err
			}
			p.HasPassphrase = true
		} else if p.ClearPassphrase {
			_ = sm.DeletePassword(sshSecretKey(p.ID, "passphrase"))
			p.HasPassphrase = false
		}
		_ = sm.DeletePassword(sshSecretKey(p.ID, "password"))
		p.HasPassword = false
	}

	scrubSSHSecrets(&p)
	if index >= 0 {
		cm.config.SSHProfiles[index] = p
	} else {
		cm.config.SSHProfiles = append(cm.config.SSHProfiles, p)
	}
	return p, cm.save()
}

// DeleteSSHProfile removes a profile and purges its keychain secrets.
func (cm *ConfigManager) DeleteSSHProfile(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	filtered := make([]models.SSHProfile, 0, len(cm.config.SSHProfiles))
	for _, p := range cm.config.SSHProfiles {
		if p.ID != id {
			filtered = append(filtered, p)
		}
	}
	cm.config.SSHProfiles = filtered
	_ = cm.secretMgr.DeletePassword(sshSecretKey(id, "password"))
	_ = cm.secretMgr.DeleteLargeSecret(sshSecretKey(id, "key"))
	_ = cm.secretMgr.DeletePassword(sshSecretKey(id, "passphrase"))
	return cm.save()
}

func (cm *ConfigManager) updateSSHProfile(id string, mutate func(*models.SSHProfile) error) (models.SSHProfile, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	for i := range cm.config.SSHProfiles {
		if cm.config.SSHProfiles[i].ID == id {
			previous := cm.config.SSHProfiles[i]
			if err := mutate(&cm.config.SSHProfiles[i]); err != nil {
				cm.config.SSHProfiles[i] = previous
				return previous, err
			}
			cm.config.SSHProfiles[i].UpdatedAt = time.Now()
			if err := cm.save(); err != nil {
				cm.config.SSHProfiles[i] = previous
				return previous, err
			}
			return cm.config.SSHProfiles[i], nil
		}
	}
	return models.SSHProfile{}, fmt.Errorf("SSH profile %q not found", id)
}

// TrustSSHHostKey pins the host key fingerprint confirmed by the operator.
func (cm *ConfigManager) TrustSSHHostKey(id, fingerprint, algorithm string) (models.SSHProfile, error) {
	fingerprint = strings.TrimSpace(fingerprint)
	if !strings.HasPrefix(fingerprint, "SHA256:") || len(fingerprint) < 20 {
		return models.SSHProfile{}, errors.New("fingerprint must be an OpenSSH SHA256 fingerprint")
	}
	return cm.updateSSHProfile(id, func(p *models.SSHProfile) error {
		now := time.Now()
		if p.HostKeyFingerprint != fingerprint {
			// A different key is a new trust decision: MCP access must be re-enabled explicitly.
			p.MCPEnabled = p.MCPEnabled && p.HostKeyFingerprint == ""
		}
		p.HostKeyFingerprint, p.HostKeyAlgorithm, p.HostKeyTrustedAt = fingerprint, algorithm, &now
		return nil
	})
}

// SetSSHMCPEnabled exposes or hides a host from MCP agents.
func (cm *ConfigManager) SetSSHMCPEnabled(id string, enabled bool) (models.SSHProfile, error) {
	return cm.updateSSHProfile(id, func(p *models.SSHProfile) error {
		if enabled && p.HostKeyFingerprint == "" {
			return errors.New("trust the host key (Test connection) before exposing this host to MCP")
		}
		if enabled && !p.HasPassword && !p.HasPrivateKey {
			return errors.New("store credentials before exposing this host to MCP")
		}
		p.MCPEnabled = enabled
		return nil
	})
}

const httpTokenKey = "mcp:http-token"

// GetHTTPToken returns the bearer token protecting the local HTTP transport,
// creating one on first use.
func (cm *ConfigManager) GetHTTPToken() (string, error) {
	token, err := cm.secretMgr.GetPassword(httpTokenKey)
	if err == nil && len(token) >= 32 {
		return token, nil
	}
	return cm.RotateHTTPToken()
}

// RotateHTTPToken replaces the HTTP bearer token; existing HTTP clients must be reconfigured.
func (cm *ConfigManager) RotateHTTPToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	if err := cm.secretMgr.SetPassword(httpTokenKey, token); err != nil {
		return "", err
	}
	return token, nil
}

// Dir returns the dbridge configuration directory.
func (cm *ConfigManager) Dir() string {
	return filepath.Dir(cm.filePath)
}

// SetConnectionGlobal makes a DB connection visible in every context (true) or
// only in the projects that link it (false).
func (cm *ConfigManager) SetConnectionGlobal(id string, global bool) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	for i := range cm.config.Connections {
		if cm.config.Connections[i].ID == id {
			prev := cm.config.Connections[i].Global
			cm.config.Connections[i].Global = global
			if err := cm.save(); err != nil {
				cm.config.Connections[i].Global = prev
				return err
			}
			return nil
		}
	}
	return fmt.Errorf("connection %q not found", id)
}

// SetSSHGlobal makes an SSH host visible in every context (true) or only in the
// projects that link it (false).
func (cm *ConfigManager) SetSSHGlobal(id string, global bool) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	for i := range cm.config.SSHProfiles {
		if cm.config.SSHProfiles[i].ID == id {
			prev := cm.config.SSHProfiles[i].Global
			cm.config.SSHProfiles[i].Global = global
			if err := cm.save(); err != nil {
				cm.config.SSHProfiles[i].Global = prev
				return err
			}
			return nil
		}
	}
	return fmt.Errorf("SSH profile %q not found", id)
}
