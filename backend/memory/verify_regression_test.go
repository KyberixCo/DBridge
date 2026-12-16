package memory

import (
	"path/filepath"
	"testing"
)

func TestRegressionLayerIDs(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(filepath.Join(dir, "reg.json"))
	defer m.CloseAll()
	for _, id := range []string{"../x", "a/b", "", "..", "a.b", "a\x00b", `a\b`, "ok_1-2"} {
		_, err := m.OpenProjectLayer(id)
		t.Logf("%q -> err=%v", id, err)
		if id == "ok_1-2" && err != nil {
			t.Fatal(err)
		}
		if id != "ok_1-2" && err == nil {
			t.Errorf("accepted %q", id)
		}
	}
}
