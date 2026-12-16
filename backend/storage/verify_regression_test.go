package storage

import (
	"os"
	"testing"
	"time"
)

func TestRegressionRefreshAfterLegacyWrite(t *testing.T) {
	cm := writeConfig(t, `{"contextModelVersion":1,"connections":[{"id":"c1","name":"db","global":false}]}`)
	if cm.GetConfig().Connections[0].Global {
		t.Fatal("precondition")
	}
	// older binary rewrites file without the new fields
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(cm.filePath, []byte(`{"connections":[{"id":"c1","name":"db"},{"id":"c2","name":"new"}],"mcpPort":8085}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cm.RefreshIfChanged(); err != nil {
		t.Fatal(err)
	}
	// A rewrite by an older binary must not widen visibility: known resources
	// keep their flag and unknown ones stay project-only.
	c := cm.GetConfig()
	if c.ContextModelVersion != 1 || c.Connections[0].Global || c.Connections[1].Global {
		t.Fatalf("legacy overwrite widened visibility: version=%d c1=%v c2=%v", c.ContextModelVersion, c.Connections[0].Global, c.Connections[1].Global)
	}
	// migration exactly once: second refresh no change
	if err := cm.SetConnectionGlobal("c1", false); err != nil {
		t.Fatal(err)
	}
	_ = cm.RefreshIfChanged()
	if cm.GetConfig().Connections[0].Global {
		t.Fatal("migration re-ran")
	}
}
