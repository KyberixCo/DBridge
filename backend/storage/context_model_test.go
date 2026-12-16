package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, body string) *ConfigManager {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cm := &ConfigManager{filePath: p, secretMgr: NewSecretManager()}
	if err := cm.load(); err != nil {
		t.Fatal(err)
	}
	return cm
}

func TestLegacyConfigMarksExistingResourcesGlobal(t *testing.T) {
	cm := writeConfig(t, `{"connections":[{"id":"c1","name":"db"}],
		"sshProfiles":[{"id":"s1","name":"h","host":"h","username":"u","authMethod":"password"}]}`)
	cfg := cm.GetConfig()
	if cfg.ContextModelVersion != 1 || !cfg.Connections[0].Global || !cfg.SSHProfiles[0].Global {
		t.Fatalf("legacy resources not migrated: %+v", cfg)
	}
	raw, err := os.ReadFile(cm.filePath)
	if err != nil {
		t.Fatal(err)
	}
	var disk AppConfig
	if err := json.Unmarshal(raw, &disk); err != nil {
		t.Fatal(err)
	}
	if disk.ContextModelVersion != 1 || !disk.Connections[0].Global || !disk.SSHProfiles[0].Global {
		t.Fatalf("migration not persisted: %s", raw)
	}
}

func TestCurrentConfigKeepsNonGlobalResources(t *testing.T) {
	cm := writeConfig(t, `{"contextModelVersion":1,"connections":[{"id":"c1","name":"db","global":false}],
		"sshProfiles":[{"id":"s1","name":"h","host":"h","username":"u","authMethod":"password","global":false}]}`)
	cfg := cm.GetConfig()
	if cfg.Connections[0].Global || cfg.SSHProfiles[0].Global {
		t.Fatalf("project-only resources became global: %+v", cfg)
	}
}

func TestSaveKeepsVisibilityAndSettersChangeIt(t *testing.T) {
	cm := writeConfig(t, `{"contextModelVersion":1,"connections":[{"id":"c1","name":"db","global":true}],
		"sshProfiles":[{"id":"s1","name":"h","host":"h","username":"u","authMethod":"password","global":true}]}`)
	// Editing without the flag (as older forms do) keeps the stored visibility.
	if err := cm.SaveConnection(cm.GetConfig().Connections[0]); err != nil {
		t.Fatal(err)
	}
	edited := cm.GetConfig().Connections[0]
	edited.Global = false
	if err := cm.SaveConnection(edited); err != nil {
		t.Fatal(err)
	}
	if !cm.GetConfig().Connections[0].Global {
		t.Fatal("SaveConnection changed visibility")
	}
	if err := cm.SetConnectionGlobal("c1", false); err != nil || cm.GetConfig().Connections[0].Global {
		t.Fatalf("SetConnectionGlobal: %v", err)
	}
	if err := cm.SetSSHGlobal("s1", false); err != nil || cm.GetConfig().SSHProfiles[0].Global {
		t.Fatalf("SetSSHGlobal: %v", err)
	}
	if err := cm.SetSSHGlobal("missing", true); err == nil {
		t.Fatal("expected not found")
	}
}
