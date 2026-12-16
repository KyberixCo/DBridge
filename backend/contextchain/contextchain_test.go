package contextchain

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"oramcp/backend/hardening"
	"oramcp/backend/models"
)

func mkRepo(t *testing.T, parts ...string) string {
	t.Helper()
	p := filepath.Join(parts...)
	if err := os.MkdirAll(filepath.Join(p, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func newHard(t *testing.T) *hardening.Store {
	t.Helper()
	s, err := hardening.Open(filepath.Join(t.TempDir(), "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestResolveChain(t *testing.T) {
	base := t.TempDir()
	inProject := mkRepo(t, base, "proj", "api")
	loose := mkRepo(t, base, "loose")
	hard := newHard(t)
	ws, err := hard.SaveWorkspace(hardening.Workspace{Name: "Shop", Roots: []string{filepath.Join(base, "proj")}})
	if err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	sub := filepath.Join(inProject, "cmd")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		levels  []Level
		project string
		repo    string
	}{
		{"repo inside project", sub, []Level{LevelRepo, LevelProject, LevelGlobal}, ws.ID, inProject},
		{"repo outside projects", loose, []Level{LevelRepo, LevelGlobal}, "", loose},
		{"home is not a repo", home, []Level{LevelGlobal}, "", ""},
		{"missing path", filepath.Join(base, "nope"), []Level{LevelGlobal}, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Resolve(tt.path, hard)
			if !reflect.DeepEqual(c.Levels(), tt.levels) {
				t.Fatalf("levels = %v, want %v", c.Levels(), tt.levels)
			}
			gotProject := ""
			if c.Project != nil {
				gotProject = c.Project.ID
			}
			gotRepo := ""
			if c.Repo != nil {
				gotRepo = c.Repo.Root
			}
			if gotProject != tt.project || gotRepo != tt.repo {
				t.Fatalf("project=%q repo=%q, want %q %q", gotProject, gotRepo, tt.project, tt.repo)
			}
		})
	}
	if c := Resolve(inProject, nil); !reflect.DeepEqual(c.Levels(), []Level{LevelRepo, LevelGlobal}) {
		t.Fatalf("without hardening store: %v", c.Levels())
	}
}

func TestContextKey(t *testing.T) {
	if got := (Chain{}).Key(); got != "global" {
		t.Fatalf("global key = %q", got)
	}
	if got := (Chain{Project: &hardening.Workspace{ID: "w1"}}).Key(); got != "project:w1" {
		t.Fatalf("project key = %q", got)
	}
}

func TestVisibleResources(t *testing.T) {
	conns := []models.ConnectionProfile{{ID: "g", Global: true}, {ID: "p"}, {ID: "other"}}
	hosts := []models.SSHProfile{{ID: "gs", Global: true}, {ID: "ps"}, {ID: "xs"}}
	project := &hardening.Workspace{ID: "w", ConnectionIDs: []string{"p", "gone"}, SSHProfileIDs: []string{"ps"}}

	ids := func(c []models.ConnectionProfile) (out []string) {
		for _, x := range c {
			out = append(out, x.ID)
		}
		return
	}
	sids := func(c []models.SSHProfile) (out []string) {
		for _, x := range c {
			out = append(out, x.ID)
		}
		return
	}
	if got := ids(VisibleConnections(conns, nil)); !reflect.DeepEqual(got, []string{"g"}) {
		t.Fatalf("global context conns = %v", got)
	}
	if got := ids(VisibleConnections(conns, project)); !reflect.DeepEqual(got, []string{"g", "p"}) {
		t.Fatalf("project conns = %v", got)
	}
	if got := sids(VisibleSSH(hosts, project)); !reflect.DeepEqual(got, []string{"gs", "ps"}) {
		t.Fatalf("project hosts = %v", got)
	}
	if got := sids(VisibleSSH(hosts, nil)); !reflect.DeepEqual(got, []string{"gs"}) {
		t.Fatalf("global hosts = %v", got)
	}
}
