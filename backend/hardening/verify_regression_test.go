package hardening

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func probeStore(t *testing.T) *Store {
	s, err := Open(filepath.Join(t.TempDir(), "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestRegressionOverlap(t *testing.T) {
	s := probeStore(t)
	base, _ := filepath.EvalSymlinks(t.TempDir())
	a := filepath.Join(base, "a")
	os.MkdirAll(filepath.Join(a, "sub"), 0o755)
	if _, err := s.SaveWorkspace(Workspace{Name: "A", Roots: []string{a}}); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "lnk")
	os.Symlink(a, link)
	cases := map[string]string{"equal": a, "nested": filepath.Join(a, "sub"), "parent": base, "symlink": link, "trailing": a + "/", "dotdot": filepath.Join(a, "sub", "..")}
	for n, r := range cases {
		if _, err := s.SaveWorkspace(Workspace{Name: "B" + n, Roots: []string{r}}); err == nil {
			t.Errorf("%s overlap accepted", n)
		}
	}
	// sibling prefix must be allowed
	os.MkdirAll(filepath.Join(base, "a2"), 0o755)
	if _, err := s.SaveWorkspace(Workspace{Name: "sib", Roots: []string{filepath.Join(base, "a2")}}); err != nil {
		t.Errorf("sibling prefix rejected: %v", err)
	}
	// editing A itself to a new root nested in sibling -> rejected
	ws, _ := s.ListWorkspaces()
	for _, w := range ws {
		if w.Name == "A" {
			w.Roots = []string{filepath.Join(base, "a2", "x")}
			if _, err := s.SaveWorkspace(w); err == nil {
				t.Errorf("edit into sibling accepted")
			}
		}
	}
	// two roots inside same workspace overlapping allowed? informational
	if _, err := s.SaveWorkspace(Workspace{Name: "self", Roots: []string{filepath.Join(base, "z"), filepath.Join(base, "z", "y")}}); err != nil {
		t.Logf("self-overlap rejected: %v", err)
	} else {
		t.Logf("self-overlap within one workspace accepted (info)")
	}
}

func TestRegressionImportOverlap(t *testing.T) {
	s := probeStore(t)
	base, _ := filepath.EvalSymlinks(t.TempDir())
	os.MkdirAll(filepath.Join(base, "a", "b"), 0o755)
	doc := `{"version":1,"workspaces":[{"id":"w1","name":"A","roots":["` + base + `/a"]},{"id":"w2","name":"B","roots":["` + base + `/a/b"]}],"rules":[]}`
	for _, replace := range []bool{false, true} {
		_, err := s.ImportJSON([]byte(doc), replace)
		ws, _ := s.ListWorkspaces()
		t.Logf("replace=%v err=%v workspaces=%d", replace, err, len(ws))
		if err == nil {
			t.Errorf("overlapping import accepted (replace=%v)", replace)
		}
		if len(ws) != 0 {
			t.Errorf("partial import persisted")
		}
	}
	// hostile id + links via import
	doc = `{"version":1,"workspaces":[{"id":"../../evil","name":"E","roots":["` + base + `/a"],"connectionIds":["x1"]}],"rules":[]}`
	_, err := s.ImportJSON([]byte(doc), false)
	ws, _ := s.ListWorkspaces()
	t.Logf("hostile id import err=%v ws=%+v", err, ws)
}

func TestRegressionUnlinkAndRoundTrip(t *testing.T) {
	s := probeStore(t)
	base, _ := filepath.EvalSymlinks(t.TempDir())
	w, err := s.SaveWorkspace(Workspace{Name: "A", Roots: []string{base}, ConnectionIDs: []string{"c1", " c1 ", "c2"}, SSHProfileIDs: []string{"s1"}, DefaultConnectionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.ConnectionIDs) != 2 {
		t.Fatalf("dedupe %v", w.ConnectionIDs)
	}
	if err := s.UnlinkResource(ResourceConnection, "c1"); err != nil {
		t.Fatal(err)
	}
	g, _ := s.GetWorkspace(w.ID)
	if g.DefaultConnectionID != "" || strings.Join(g.ConnectionIDs, ",") != "c2" || len(g.SSHProfileIDs) != 1 {
		t.Fatalf("%+v", g)
	}
	// default connection not among linked ids is allowed to be saved?
	g.DefaultConnectionID = "zzz"
	if _, err := s.SaveWorkspace(g); err != nil {
		t.Logf("default not linked rejected: %v", err)
	} else {
		t.Logf("INFO default connection not in linked set accepted (visibility check at use time)")
	}
}

func TestImportRejectsUnsafeWorkspaceID(t *testing.T) {
	s := probeStore(t)
	root := t.TempDir()
	doc := `{"version":1,"workspaces":[{"id":"../../evil","name":"E","roots":["` + filepath.ToSlash(root) + `"]}],"rules":[]}`
	if _, err := s.ImportJSON([]byte(doc), false); err == nil || !strings.Contains(err.Error(), "invalid workspace id") {
		t.Fatalf("err = %v, want invalid workspace id", err)
	}
	if wss, _ := s.ListWorkspaces(); len(wss) != 0 {
		t.Fatalf("workspace persisted: %+v", wss)
	}
}
