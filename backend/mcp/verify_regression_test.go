package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// S6: override survives unlink? (override set while linked, then unlinked)
func TestRegressionOverrideAfterUnlink(t *testing.T) {
	f := newCtxFixture(t, "")
	_ = f.cfg.SetActiveConnection("g1")
	if _, e := call(t, f.server, "oracle_switch_connection", map[string]interface{}{"connection_id": "p1", "project_path": f.inProj}); e {
		t.Fatal("switch failed")
	}
	ws := f.ws
	ws.ConnectionIDs = nil
	ws.DefaultConnectionID = ""
	if _, err := f.hard.SaveWorkspace(ws); err != nil {
		t.Fatal(err)
	}
	queryIn(t, f, f.inProj)
	if f.ora.queryProfile == "p1" {
		t.Fatalf("override still used after unlink")
	}
}

// default connection not linked & not global -> never used even if active invisible
func TestRegressionDefaultNotLinked(t *testing.T) {
	f := newCtxFixture(t, "x1")
	_ = f.cfg.SetActiveConnection("x1")
	text, e := queryIn(t, f, f.inProj)
	if !e || f.ora.queryProfile != "" {
		t.Fatalf("leak %q %s", f.ora.queryProfile, text)
	}
	// default x1 but active g1 -> g1
	_ = f.cfg.SetActiveConnection("g1")
	queryIn(t, f, f.inProj)
	if f.ora.queryProfile != "g1" {
		t.Fatalf("got %q", f.ora.queryProfile)
	}
}

// path variants
func TestRegressionPathVariants(t *testing.T) {
	f := newCtxFixture(t, "")
	link := filepath.Join(t.TempDir(), "lnk")
	if err := os.Symlink(f.inProj, link); err != nil {
		t.Fatal(err)
	}
	variants := map[string]string{
		"symlink":  link,
		"dotdot":   filepath.Join(f.loose, "..", "shop", "api"),
		"trailing": f.inProj + "/",
		"file":     filepath.Join(f.inProj, ".git", "HEAD"),
	}
	for n, p := range variants {
		text, _ := call(t, f.server, "oracle_list_connections", map[string]interface{}{"project_path": p})
		t.Logf("%s -> has p1: %v", n, strings.Contains(text, `"p1"`))
	}
	// invisible never
	for n, p := range variants {
		for _, h := range []string{"xh", " XH-NAME ", "x1"} {
			text, e := call(t, f.server, "ssh_exec", map[string]interface{}{"host": h, "command": "id", "project_path": p})
			if !e {
				t.Fatalf("%s %q reached: %s", n, h, text)
			}
		}
		text, _ := call(t, f.server, "oracle_list_connections", map[string]interface{}{"project_path": p})
		if strings.Contains(text, "x1") {
			t.Fatalf("%s leaks x1", n)
		}
	}
	if len(f.ssh.commands) != 0 {
		t.Fatal("ssh reached")
	}
}

func TestRegressionResourcesRead(t *testing.T) {
	f := newCtxFixture(t, "")
	_ = f.cfg.SetActiveConnection("x1")
	for _, u := range []string{"oracle://x1-user/table/EMP"} {
		body := `{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"` + u + `"}}`
		resp := f.server.ProcessJSONRPC(context.Background(), []byte(body), "t")
		if strings.Contains(string(resp), "columns") {
			t.Fatalf("leak %s", resp)
		}
	}
}

func TestRegressionGlobalProposalAccess(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, e := f.call(t, "mem_save", map[string]interface{}{"title": "gprop", "content": "secretish", "type": "decision", "layer": "global", "topic_key": "t/x", "project_path": f.project})
	if e {
		t.Fatal(text)
	}
	id := savedID(t, text)
	text, e = f.call(t, "mem_get", map[string]interface{}{"id": id, "layer": "global", "project_path": f.project})
	t.Logf("mem_get proposal by agent err=%v: %.100s", e, text)
	for _, tool := range []string{"mem_update", "mem_delete", "mem_judge"} {
		a := map[string]interface{}{"id": id, "layer": "global", "project_path": f.project}
		if tool == "mem_update" {
			a["title"] = "x"
		}
		if tool == "mem_judge" {
			delete(a, "id")
			a["relation_id"] = "r"
			a["relation"] = "related"
		}
		text, e = f.call(t, tool, a)
		if !e {
			t.Errorf("%s allowed on global: %s", tool, text)
		}
	}
	text, _ = f.call(t, "mem_search", map[string]interface{}{"query": "gprop", "project_path": f.project})
	if strings.Contains(text, "gprop") {
		t.Errorf("proposal visible in search: %s", text)
	}
	text, _ = f.call(t, "mem_context", map[string]interface{}{"project_path": f.project})
	if strings.Contains(text, "gprop") {
		t.Errorf("proposal visible in context")
	}
	// project layer w/o project
	text, e = f.call(t, "mem_save", map[string]interface{}{"title": "p", "content": "c", "type": "decision", "layer": "project", "project_path": f.project})
	t.Logf("layer=project w/o project err=%v: %.140s", e, text)
	if !e {
		t.Errorf("project save without project succeeded")
	}
	// proposal with same topic must not overwrite active; repeated proposals
	text, e = f.call(t, "mem_save", map[string]interface{}{"title": "gprop2", "content": "other", "type": "decision", "layer": "global", "topic_key": "t/x", "project_path": f.project})
	t.Logf("second proposal same topic: %.200s", text)
}
