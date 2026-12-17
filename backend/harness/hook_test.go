package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type hookDoc struct {
	Version int `json:"version"`
	Hooks   struct {
		SessionStart []struct {
			Type       string `json:"type"`
			Command    string `json:"command"`
			TimeoutSec int    `json:"timeoutSec"`
		} `json:"sessionStart"`
	} `json:"hooks"`
}

func decodeHook(t *testing.T, path string) hookDoc {
	t.Helper()
	var doc hookDoc
	if err := json.Unmarshal([]byte(read(t, path)), &doc); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return doc
}

func TestCopilotHookIsOptionalAndWrittenAtBothLevels(t *testing.T) {
	f := newFixture(t)
	if _, err := Sync(f.project, f.store, DefaultSettings(), false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(hookPath(f.master)); !os.IsNotExist(err) {
		t.Fatalf("hook must be off by default: %v", err)
	}
	s := DefaultSettings()
	s.Targets.CopilotHook = true
	res, err := Sync(f.project, f.store, s, false)
	if err != nil {
		t.Fatal(err)
	}
	files := byPath(res)
	for _, dir := range []string{f.master, f.api, f.web} {
		path := hookPath(dir)
		if st := files[path].Status; st != StatusCurrent {
			t.Fatalf("%s: status %q, want current", path, st)
		}
		doc := decodeHook(t, path)
		if doc.Version != 1 || len(doc.Hooks.SessionStart) != 1 {
			t.Fatalf("%s: unexpected hook config: %s", path, read(t, path))
		}
		entry := doc.Hooks.SessionStart[0]
		if entry.Type != "command" || entry.TimeoutSec != 10 || !strings.HasSuffix(entry.Command, "' hook") {
			t.Fatalf("%s: unexpected hook entry: %+v", path, entry)
		}
	}
	// Local-only adds the hook file to the repository exclude file.
	exclude := read(t, filepath.Join(f.api, ".git", "info", "exclude"))
	if !strings.Contains(exclude, "/.github/hooks/dbridge-advisory.json") {
		t.Fatalf("hook not excluded: %s", exclude)
	}
}

func TestCopilotHookLifecycleOutdatedModifiedAndRemoval(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	s.Targets.CopilotHook = true
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	path := hookPath(f.api)

	// An older DBridge-shaped hook is outdated and upgraded by a normal sync.
	old := strings.Replace(read(t, path), read(t, path)[strings.Index(read(t, path), "'"):strings.LastIndex(read(t, path), "'")+1], "'/old/dbridge'", 1)
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Status(f.project, f.store, s)
	if err != nil {
		t.Fatal(err)
	}
	if got := byPath(st)[path].Status; got != StatusOutdated {
		t.Fatalf("outdated hook status = %q, want outdated", got)
	}
	res, err := Sync(f.project, f.store, s, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := decodeHook(t, path); strings.Contains(got.Hooks.SessionStart[0].Command, "old/dbridge") {
		t.Fatalf("sync must overwrite an outdated DBridge hook: result=%+v content=%s", byPath(res)[path], read(t, path))
	}

	// Any other file at the hook path is unmanaged: kept on sync, force and uninstall.
	custom := []byte(`{"version":1,"hooks":{"sessionStart":[{"type":"command","command":"my-script hook"}]}}`)
	if err := os.WriteFile(path, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	st, err = Status(f.project, f.store, s)
	if err != nil {
		t.Fatal(err)
	}
	if got := byPath(st)[path]; got.Status != StatusModified || got.Action != "" {
		t.Fatalf("unmanaged hook status = %+v", got)
	}
	for _, force := range []bool{false, true} {
		res, err := Sync(f.project, f.store, s, force)
		if err != nil {
			t.Fatal(err)
		}
		if got := byPath(res)[path]; got.Action != ActionSkipped {
			t.Fatalf("force=%v: unmanaged hook action = %+v", force, got)
		}
		if string(readBytes(t, path)) != string(custom) {
			t.Fatal("unmanaged hook was modified")
		}
	}
	// Restore a DBridge hook and verify removal when the target is disabled.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	s.Targets.CopilotHook = false
	res, err = Sync(f.project, f.store, s, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := byPath(res)[path]; got.Action != ActionRemoved {
		t.Fatalf("disabled hook action = %+v", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("disabled hook still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatalf("empty hooks directory was not removed: %v", err)
	}
	if strings.Contains(read(t, filepath.Join(f.api, ".git", "info", "exclude")), "/.github/hooks/dbridge-advisory.json") {
		t.Fatal("hook exclude entry was not removed")
	}
}

func TestCopilotHookUninstallAndPreview(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	s.Targets.CopilotHook = true
	preview, err := Preview(f.project, f.store, s, hookPath(f.web))
	if err != nil || !strings.Contains(preview, `"sessionStart"`) || !strings.Contains(preview, "' hook") {
		t.Fatalf("preview: %q %v", preview, err)
	}
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	res, err := Uninstall(f.project, f.store, s, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{f.master, f.api, f.web} {
		if got := byPath(res)[hookPath(dir)]; got.Action != ActionRemoved {
			t.Fatalf("%s uninstall action = %+v", dir, got)
		}
		if _, err := os.Stat(hookPath(dir)); !os.IsNotExist(err) {
			t.Fatalf("hook left after uninstall: %v", err)
		}
	}
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
