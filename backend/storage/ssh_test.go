package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"oramcp/backend/models"
)

func TestSSHProfileSecretsNeverHitDisk(t *testing.T) {
	keyring.MockInit()
	t.Setenv("HOME", t.TempDir())
	cm, err := NewConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	bigKey := strings.Repeat("K", 5000) // larger than Windows' 2560-byte credential limit
	p := models.SSHProfile{ID: "s1", Name: "srv", Host: "example.org", Port: 22, Username: "u", AuthMethod: models.SSHAuthKey, PrivateKey: bigKey, KeyPassphrase: "pp", MCPEnabled: true, HostKeyFingerprint: "SHA256:forged"}
	saved, err := cm.SaveSSHProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	if saved.HostKeyFingerprint != "" || saved.MCPEnabled || !saved.HasPrivateKey || !saved.HasPassphrase {
		t.Fatalf("save must not accept trust from the form: %+v", saved)
	}
	raw, _ := os.ReadFile(filepath.Join(os.Getenv("HOME"), ".oramcp", "config.json"))
	if strings.Contains(string(raw), bigKey[:100]) || strings.Contains(string(raw), `"pp"`) {
		t.Fatal("secret written to config.json")
	}
	secrets, err := cm.GetSSHSecrets("s1")
	if err != nil || secrets.PrivateKey != bigKey || secrets.Passphrase != "pp" {
		t.Fatalf("secrets not restored: %v", err)
	}

	if _, err := cm.TrustSSHHostKey("s1", "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG", "ssh-ed25519"); err != nil {
		t.Fatal(err)
	}
	if _, err := cm.SetSSHMCPEnabled("s1", true); err != nil {
		t.Fatal(err)
	}
	p.Host = "other.example.org"
	p.PrivateKey, p.KeyPassphrase = "", ""
	saved, _ = cm.SaveSSHProfile(p)
	if saved.HostKeyFingerprint != "" || saved.MCPEnabled || !saved.HasPrivateKey {
		t.Fatalf("endpoint change must revoke trust and MCP access but keep the key: %+v", saved)
	}

	// Another process sees changes on refresh.
	other, _ := NewConfigManager()
	if err := cm.DeleteSSHProfile("s1"); err != nil {
		t.Fatal(err)
	}
	if err := other.RefreshIfChanged(); err != nil {
		t.Fatal(err)
	}
	if len(other.GetSSHProfiles()) != 0 {
		t.Fatal("refresh did not observe deletion")
	}
	if s, _ := cm.GetSSHSecrets("s1"); s.PrivateKey != "" {
		t.Fatal("delete left key in keychain")
	}
}

func TestCorruptConfigIsPreserved(t *testing.T) {
	keyring.MockInit()
	h := t.TempDir()
	t.Setenv("HOME", h)
	_ = os.MkdirAll(filepath.Join(h, ".oramcp"), 0700)
	_ = os.WriteFile(filepath.Join(h, ".oramcp", "config.json"), []byte("{not json"), 0600)
	if _, err := NewConfigManager(); err != nil {
		t.Fatal(err)
	}
	matches, _ := filepath.Glob(filepath.Join(h, ".oramcp", "config.json.corrupt-*"))
	if len(matches) != 1 {
		t.Fatal("corrupt config was overwritten without a backup")
	}
}
