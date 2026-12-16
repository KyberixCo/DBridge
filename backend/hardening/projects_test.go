package hardening

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWorkspaceResourceLinksRoundTrip(t *testing.T) {
	s, _ := newStore(t)
	root := dir(t, t.TempDir(), "repo")
	ws, err := s.SaveWorkspace(Workspace{
		Name: "P", Roots: []string{root},
		ConnectionIDs:       []string{" c1 ", "c2", "c1", ""},
		SSHProfileIDs:       []string{"s1", "s1"},
		DefaultConnectionID: " c2 ",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetWorkspace(ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.ConnectionIDs, []string{"c1", "c2"}) ||
		!reflect.DeepEqual(got.SSHProfileIDs, []string{"s1"}) || got.DefaultConnectionID != "c2" {
		t.Fatalf("links = %+v", got)
	}

	data, err := s.ExportJSON()
	if err != nil {
		t.Fatal(err)
	}
	s2, _ := newStore(t)
	if _, err := s2.ImportJSON(data, false); err != nil {
		t.Fatal(err)
	}
	imp, err := s2.GetWorkspace(ws.ID)
	if err != nil || !reflect.DeepEqual(imp.ConnectionIDs, got.ConnectionIDs) || imp.DefaultConnectionID != "c2" {
		t.Fatalf("import lost links: %+v, %v", imp, err)
	}
}

func TestWorkspaceRootsCannotOverlap(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	a := dir(t, base, "a")
	nested := dir(t, base, "a", "inner")
	sibling := dir(t, base, "b")
	first := mustWS(t, s, "first", a)

	for name, root := range map[string]string{"equal": a, "inside": nested, "contains": base} {
		t.Run(name, func(t *testing.T) {
			_, err := s.SaveWorkspace(Workspace{Name: "other-" + name, Roots: []string{root}})
			if err == nil || !strings.Contains(err.Error(), "overlaps") || !strings.Contains(err.Error(), `"first"`) {
				t.Fatalf("err = %v, want overlap error naming project first", err)
			}
		})
	}
	if _, err := s.SaveWorkspace(Workspace{Name: "sibling", Roots: []string{sibling}}); err != nil {
		t.Fatalf("sibling root rejected: %v", err)
	}
	// Updating a workspace never conflicts with itself.
	first.Roots = []string{a, filepath.Join(a, "inner")}
	if _, err := s.SaveWorkspace(first); err != nil {
		t.Fatalf("self update rejected: %v", err)
	}
}

func TestProjectForPathPicksDeepestRoot(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	outer := dir(t, base, "outer")
	inner := dir(t, base, "outer", "inner")
	// Simulate legacy overlapping data written before the overlap check.
	for i, r := range []string{outer, inner} {
		if err := s.write(func(tx *sql.Tx) error {
			return putWorkspaceUnchecked(tx, Workspace{ID: []string{"o", "i"}[i], Name: []string{"Outer", "Inner"}[i], Roots: []string{r}})
		}); err != nil {
			t.Fatal(err)
		}
	}
	ws, ok, err := s.ProjectForPath(filepath.Join(inner, "repo", "file.go"))
	if err != nil || !ok || ws.Name != "Inner" {
		t.Fatalf("got %+v ok=%v err=%v, want Inner", ws, ok, err)
	}
	if _, ok, _ := s.ProjectForPath(dir(t, base, "elsewhere")); ok {
		t.Fatal("path outside every project matched")
	}
}

func TestUnlinkResource(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	ws, err := s.SaveWorkspace(Workspace{Name: "P", Roots: []string{dir(t, base, "p")},
		ConnectionIDs: []string{"c1", "c2"}, SSHProfileIDs: []string{"s1"}, DefaultConnectionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UnlinkResource(ResourceConnection, "c1"); err != nil {
		t.Fatal(err)
	}
	if err := s.UnlinkResource(ResourceSSH, "s1"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetWorkspace(ws.ID)
	if !reflect.DeepEqual(got.ConnectionIDs, []string{"c2"}) || len(got.SSHProfileIDs) != 0 || got.DefaultConnectionID != "" {
		t.Fatalf("after unlink: %+v", got)
	}
}

func TestOpenMigratesLegacyWorkspaceTable(t *testing.T) {
	p := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", "file:"+p)
	if err != nil {
		t.Fatal(err)
	}
	root := dir(t, t.TempDir(), "r")
	legacy := `CREATE TABLE workspaces (id TEXT PRIMARY KEY, name TEXT NOT NULL, name_lower TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '', roots TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL);`
	if _, err := db.Exec(legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO workspaces VALUES ('w1','Old','old','',?, '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`,
		marshalList([]string{root})); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	s, err := Open(p)
	if err != nil {
		t.Fatalf("Open legacy: %v", err)
	}
	defer s.Close()
	ws, err := s.GetWorkspace("w1")
	if err != nil || ws.Name != "Old" || len(ws.ConnectionIDs) != 0 || ws.DefaultConnectionID != "" {
		t.Fatalf("legacy workspace = %+v, %v", ws, err)
	}
	ws.ConnectionIDs = []string{"c"}
	if _, err := s.SaveWorkspace(ws); err != nil {
		t.Fatal(err)
	}
}
