package hardening

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
)

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sub", "hardening.db")
	s, err := Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, p
}

// dir creates a directory under a temp dir and returns its resolved path.
func dir(t *testing.T, base string, parts ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{base}, parts...)...)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustWS(t *testing.T, s *Store, name string, roots ...string) Workspace {
	t.Helper()
	ws, err := s.SaveWorkspace(Workspace{Name: name, Roots: roots})
	if err != nil {
		t.Fatalf("SaveWorkspace(%s): %v", name, err)
	}
	return ws
}

func mustRule(t *testing.T, s *Store, r Rule) Rule {
	t.Helper()
	if r.Title == "" {
		r.Title = "t"
	}
	if r.Content == "" {
		r.Content = "c"
	}
	r.Enabled = true
	out, err := s.SaveRule(r)
	if err != nil {
		t.Fatalf("SaveRule(%+v): %v", r, err)
	}
	return out
}

func ids(es []EffectiveRule) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Rule.Title
	}
	return out
}

func TestWorkspaceCRUDAndValidation(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	root := dir(t, base, "a")

	tests := []struct {
		name    string
		ws      Workspace
		wantErr string
	}{
		{"missing name", Workspace{Roots: []string{root}}, "name"},
		{"no roots", Workspace{Name: "x"}, "root"},
		{"relative root", Workspace{Name: "x", Roots: []string{"rel/path"}}, "absolute"},
		{"ok", Workspace{Name: "Alpha", Description: "d", Roots: []string{root, root + string(filepath.Separator)}}, ""},
		{"duplicate name case-insensitive", Workspace{Name: "ALPHA", Roots: []string{root}}, "already exists"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.SaveWorkspace(tt.ws)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID == "" || got.CreatedAt.IsZero() {
				t.Fatalf("missing id/timestamps: %+v", got)
			}
			if !reflect.DeepEqual(got.Roots, []string{root}) {
				t.Fatalf("roots not cleaned/deduped: %v", got.Roots)
			}
		})
	}

	list, err := s.ListWorkspaces()
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v, %v", list, err)
	}
	ws := list[0]
	ws.Name = "Beta"
	upd, err := s.SaveWorkspace(ws)
	if err != nil || upd.Name != "Beta" || upd.ID != ws.ID || !upd.CreatedAt.Equal(ws.CreatedAt) {
		t.Fatalf("update = %+v, %v", upd, err)
	}
	got, err := s.GetWorkspace(ws.ID)
	if err != nil || got.Name != "Beta" {
		t.Fatalf("get = %+v, %v", got, err)
	}
	if _, err := s.GetWorkspace("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := s.SaveWorkspace(Workspace{ID: "ghost", Name: "g", Roots: []string{root}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update of unknown id: %v", err)
	}
	if err := s.DeleteWorkspace(ws.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteWorkspace(ws.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

func TestRuleCRUDAndValidation(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	ws := mustWS(t, s, "w", dir(t, base, "w"))
	abs := dir(t, base, "p")

	tests := []struct {
		name    string
		r       Rule
		wantErr string
	}{
		{"bad scope", Rule{Scope: "team", Title: "t", Content: "c"}, "scope"},
		{"missing title", Rule{Scope: "global", Content: "c"}, "title"},
		{"missing content", Rule{Scope: "global", Title: "t"}, "content"},
		{"bad severity", Rule{Scope: "global", Title: "t", Content: "c", Severity: "fatal"}, "severity"},
		{"global with workspace", Rule{Scope: "global", Title: "t", Content: "c", WorkspaceID: ws.ID}, "global"},
		{"global with path", Rule{Scope: "global", Title: "t", Content: "c", Path: abs}, "global"},
		{"workspace without id", Rule{Scope: "workspace", Title: "t", Content: "c"}, "workspace"},
		{"workspace unknown id", Rule{Scope: "workspace", Title: "t", Content: "c", WorkspaceID: "zzz"}, "workspace"},
		{"workspace with path", Rule{Scope: "workspace", Title: "t", Content: "c", WorkspaceID: ws.ID, Path: abs}, "path"},
		{"path relative", Rule{Scope: "path", Title: "t", Content: "c", Path: "rel"}, "absolute"},
		{"path missing", Rule{Scope: "path", Title: "t", Content: "c"}, "path"},
		{"path with workspace", Rule{Scope: "path", Title: "t", Content: "c", Path: abs, WorkspaceID: ws.ID}, "workspace"},
		{"bad key", Rule{Scope: "global", Title: "t", Content: "c", Key: "has space"}, "key"},
		{"ok global default severity", Rule{Scope: "global", Title: "t", Content: "c", Key: "  Sec-Key "}, ""},
		{"ok workspace", Rule{Scope: "workspace", Title: "t", Content: "c", WorkspaceID: ws.ID, Severity: "must", Tags: []string{" a ", "a", "b"}}, ""},
		{"ok path", Rule{Scope: "path", Title: "t", Content: "c", Path: abs + string(filepath.Separator) + ".", Severity: "info"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.r.Enabled = true
			got, err := s.SaveRule(tt.r)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ID == "" || got.Severity == "" {
				t.Fatalf("bad result %+v", got)
			}
			if tt.r.Key != "" && got.Key != "sec-key" {
				t.Fatalf("key = %q", got.Key)
			}
			if tt.r.Severity == "" && got.Severity != "should" {
				t.Fatalf("severity default = %q", got.Severity)
			}
			if tt.r.Scope == "path" && got.Path != abs {
				t.Fatalf("path = %q, want %q", got.Path, abs)
			}
			if tt.r.Scope == "workspace" && !reflect.DeepEqual(got.Tags, []string{"a", "b"}) {
				t.Fatalf("tags = %v", got.Tags)
			}
			back, err := s.GetRule(got.ID)
			if err != nil || !reflect.DeepEqual(back, got) {
				t.Fatalf("roundtrip = %+v / %+v (%v)", back, got, err)
			}
		})
	}

	r := mustRule(t, s, Rule{Scope: "global", Title: "orig"})
	r.Title = "changed"
	upd, err := s.SaveRule(r)
	if err != nil || upd.Title != "changed" || !upd.CreatedAt.Equal(r.CreatedAt) {
		t.Fatalf("update = %+v, %v", upd, err)
	}
	if err := s.SetRuleEnabled(r.ID, false); err != nil {
		t.Fatal(err)
	}
	g, _ := s.GetRule(r.ID)
	if g.Enabled {
		t.Fatal("expected disabled")
	}
	if err := s.SetRuleEnabled("nope", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetRuleEnabled unknown: %v", err)
	}
	if err := s.DeleteRule(r.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetRule(r.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
	if err := s.DeleteRule(r.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("double delete: %v", err)
	}
}

func TestWorkspaceDeleteCascadesRules(t *testing.T) {
	s, _ := newStore(t)
	ws := mustWS(t, s, "w", dir(t, t.TempDir(), "w"))
	r := mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: ws.ID})
	keep := mustRule(t, s, Rule{Scope: "global", Title: "keep"})
	if err := s.DeleteWorkspace(ws.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetRule(r.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("rule should be gone: %v", err)
	}
	if _, err := s.GetRule(keep.ID); err != nil {
		t.Fatalf("global rule must survive: %v", err)
	}
}

func TestEffective(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	rootA := dir(t, base, "a", "b")
	rootB := dir(t, base, "other")
	siblingPrefix := dir(t, base, "a", "bc")
	deep := dir(t, base, "a", "b", "c", "d")
	mid := filepath.Join(rootA, "c")

	wsA := mustWS(t, s, "ws-a", rootA, rootB)
	wsOther := mustWS(t, s, "ws-other", dir(t, base, "zzz"))

	mustRule(t, s, Rule{Scope: "global", Title: "G"})
	mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: wsA.ID, Title: "WA"})
	mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: wsOther.ID, Title: "WOther"})
	mustRule(t, s, Rule{Scope: "path", Path: mid, Title: "PMid"})
	mustRule(t, s, Rule{Scope: "path", Path: deep, Title: "PDeep"})
	mustRule(t, s, Rule{Scope: "path", Path: siblingPrefix, Title: "PSibling"})
	dis := mustRule(t, s, Rule{Scope: "global", Title: "Disabled"})
	if err := s.SetRuleEnabled(dis.ID, false); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		path   string
		want   []string
		wantWS []string
	}{
		{"root equal", rootA, []string{"G", "WA"}, []string{"ws-a"}},
		{"second root", filepath.Join(rootB, "x"), []string{"G", "WA"}, []string{"ws-a"}},
		{"descendant with path ancestors", deep, []string{"G", "WA", "PMid", "PDeep"}, []string{"ws-a"}},
		{"mid path only", filepath.Join(mid, "file.go"), []string{"G", "WA", "PMid"}, []string{"ws-a"}},
		{"sibling prefix not under", filepath.Join(siblingPrefix, "x"), []string{"G", "PSibling"}, nil},
		{"unrelated", filepath.Join(base, "nowhere"), []string{"G"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, err := s.Effective(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if got := ids(e.Rules); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("rules = %v, want %v", got, tt.want)
			}
			var gotWS []string
			for _, w := range e.Workspaces {
				gotWS = append(gotWS, w.Name)
			}
			if !reflect.DeepEqual(gotWS, tt.wantWS) {
				t.Fatalf("workspaces = %v, want %v", gotWS, tt.wantWS)
			}
			if !filepath.IsAbs(e.Path) || e.GeneratedAt.IsZero() {
				t.Fatalf("bad header: %+v", e)
			}
		})
	}
	e, _ := s.Effective(deep)
	wantSrc := []string{"global", "workspace:ws-a", "path:" + mid, "path:" + deep}
	for i, r := range e.Rules {
		if r.Source != wantSrc[i] {
			t.Fatalf("source[%d] = %q, want %q", i, r.Source, wantSrc[i])
		}
	}
}

func TestEffectiveKeyOverrideAndOrdering(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	root := dir(t, base, "r")
	sub := dir(t, base, "r", "sub")
	ws := mustWS(t, s, "w", root)

	g := mustRule(t, s, Rule{Scope: "global", Title: "G-key", Key: "style", Priority: 9})
	w := mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: ws.ID, Title: "W-key", Key: "style"})
	mustRule(t, s, Rule{Scope: "path", Path: sub, Title: "P-key", Key: "style"})
	other := mustRule(t, s, Rule{Scope: "global", Title: "Other", Key: "other"})
	mustRule(t, s, Rule{Scope: "global", Title: "B-low", Priority: 1})
	mustRule(t, s, Rule{Scope: "global", Title: "A-low", Priority: 1})
	mustRule(t, s, Rule{Scope: "global", Title: "Z-high", Priority: 5})

	e, err := s.Effective(sub)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Z-high", "A-low", "B-low", "Other", "P-key"}
	// Global level: priority desc then title; path level last.
	if got := ids(e.Rules); !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	last := e.Rules[len(e.Rules)-1]
	got := append([]string(nil), last.Overrides...)
	sort.Strings(got)
	wantOv := []string{g.ID, w.ID}
	sort.Strings(wantOv)
	if !reflect.DeepEqual(got, wantOv) {
		t.Fatalf("overrides = %v, want %v", got, wantOv)
	}
	_ = other

	// Workspace level only: workspace rule wins over global.
	e2, _ := s.Effective(root)
	found := false
	for _, r := range e2.Rules {
		if r.Rule.Key == "style" {
			found = true
			if r.Rule.ID != w.ID || !reflect.DeepEqual(r.Overrides, []string{g.ID}) {
				t.Fatalf("workspace winner = %+v", r)
			}
		}
	}
	if !found {
		t.Fatal("style rule missing")
	}

	// Same level collision keeps higher priority.
	s2, _ := newStore(t)
	lo := mustRule(t, s2, Rule{Scope: "global", Title: "lo", Key: "k", Priority: 1})
	hi := mustRule(t, s2, Rule{Scope: "global", Title: "hi", Key: "k", Priority: 7})
	e3, _ := s2.Effective(base)
	if len(e3.Rules) != 1 || e3.Rules[0].Rule.ID != hi.ID || !reflect.DeepEqual(e3.Rules[0].Overrides, []string{lo.ID}) {
		t.Fatalf("same-level collision: %+v", e3.Rules)
	}
}

func TestWithinFold(t *testing.T) {
	tests := []struct {
		root, p string
		fold    bool
		want    bool
	}{
		{"/a/b", "/a/b", false, true},
		{"/a/b", "/a/b/c", false, true},
		{"/a/b", "/a/bc", false, false},
		{"/a/b", "/a", false, false},
		{"/a/B", "/a/b/c", false, false},
		{"/a/B", "/a/b/c", true, true},
	}
	for _, tt := range tests {
		if got := within(tt.root, tt.p, tt.fold); got != tt.want {
			t.Errorf("within(%q,%q,%v) = %v, want %v", tt.root, tt.p, tt.fold, got, tt.want)
		}
	}
}

func TestListRulesFilters(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	p := dir(t, base, "p")
	ws := mustWS(t, s, "w", dir(t, base, "w"))
	g := mustRule(t, s, Rule{Scope: "global", Title: "Use TLS", Content: "always", Tags: []string{"security"}})
	w := mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: ws.ID, Title: "Naming", Content: "snake_case"})
	pr := mustRule(t, s, Rule{Scope: "path", Path: p, Title: "Tests", Content: "table driven"})
	d := mustRule(t, s, Rule{Scope: "global", Title: "Old", Content: "x"})
	_ = s.SetRuleEnabled(d.ID, false)

	tests := []struct {
		name string
		f    RuleFilter
		want []string
	}{
		{"enabled only", RuleFilter{}, []string{g.ID, w.ID, pr.ID}},
		{"include disabled", RuleFilter{IncludeDisabled: true}, []string{g.ID, w.ID, pr.ID, d.ID}},
		{"scope global", RuleFilter{Scope: "global"}, []string{g.ID}},
		{"workspace", RuleFilter{WorkspaceID: ws.ID}, []string{w.ID}},
		{"path", RuleFilter{Path: p}, []string{pr.ID}},
		{"query title", RuleFilter{Query: "tls"}, []string{g.ID}},
		{"query content", RuleFilter{Query: "SNAKE"}, []string{w.ID}},
		{"query tag", RuleFilter{Query: "secur"}, []string{g.ID}},
		{"query none", RuleFilter{Query: "zzz"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.ListRules(tt.f)
			if err != nil {
				t.Fatal(err)
			}
			var gotIDs []string
			for _, r := range got {
				gotIDs = append(gotIDs, r.ID)
			}
			sort.Strings(gotIDs)
			want := append([]string(nil), tt.want...)
			sort.Strings(want)
			if !reflect.DeepEqual(gotIDs, want) {
				t.Fatalf("got %v, want %v", gotIDs, want)
			}
		})
	}
	if _, err := s.ListRules(RuleFilter{Scope: "bogus"}); err == nil {
		t.Fatal("expected invalid scope filter error")
	}
}

func TestPersistenceAcrossReopen(t *testing.T) {
	s, p := newStore(t)
	r := mustRule(t, s, Rule{Scope: "global", Title: "persist"})
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	got, err := s2.GetRule(r.ID)
	if err != nil || got.Title != "persist" {
		t.Fatalf("reopen: %+v %v", got, err)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	ws := mustWS(t, s, "w", dir(t, base, "w"))
	mustRule(t, s, Rule{Scope: "global", Title: "g", Key: "k", Tags: []string{"x"}, Severity: "must"})
	mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: ws.ID, Title: "w"})
	mustRule(t, s, Rule{Scope: "path", Path: dir(t, base, "p"), Title: "p"})
	off := mustRule(t, s, Rule{Scope: "global", Title: "off"})
	_ = s.SetRuleEnabled(off.ID, false)

	data, err := s.ExportJSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{`"version": 1`, `"exportedAt"`, `"workspaces"`, `"rules"`, `"workspaceId"`} {
		if !strings.Contains(strings.ReplaceAll(string(data), `":1`, `": 1`), k) {
			t.Fatalf("export missing %s:\n%s", k, data)
		}
	}

	s2, _ := newStore(t)
	res, err := s2.ImportJSON(data, false)
	if err != nil || res.Workspaces != 1 || res.Rules != 4 || res.Path != "" {
		t.Fatalf("import = %+v, %v", res, err)
	}
	wantWS, _ := s.ListWorkspaces()
	gotWS, _ := s2.ListWorkspaces()
	if !reflect.DeepEqual(wantWS, gotWS) {
		t.Fatalf("workspaces differ:\n%+v\n%+v", wantWS, gotWS)
	}
	f := RuleFilter{IncludeDisabled: true}
	wantR, _ := s.ListRules(f)
	gotR, _ := s2.ListRules(f)
	if !reflect.DeepEqual(wantR, gotR) {
		t.Fatalf("rules differ:\n%+v\n%+v", wantR, gotR)
	}
	// Merge import is idempotent.
	if _, err := s2.ImportJSON(data, false); err != nil {
		t.Fatal(err)
	}
	again, _ := s2.ListRules(f)
	if len(again) != 4 {
		t.Fatalf("merge duplicated rules: %d", len(again))
	}
}

func TestImportReplaceAndRollback(t *testing.T) {
	src, _ := newStore(t)
	mustRule(t, src, Rule{Scope: "global", Title: "from-src"})
	data, _ := src.ExportJSON()

	dst, _ := newStore(t)
	base := t.TempDir()
	ws := mustWS(t, dst, "old", dir(t, base, "old"))
	mustRule(t, dst, Rule{Scope: "workspace", WorkspaceID: ws.ID, Title: "old-rule"})
	mustRule(t, dst, Rule{Scope: "global", Title: "old-global"})

	// Invalid import (replace) must leave the database untouched.
	bad := `{"version":1,"workspaces":[],"rules":[{"id":"x","scope":"global","title":"ok","content":"c","severity":"should","enabled":true},{"id":"y","scope":"nope","title":"t","content":"c"}]}`
	for _, replace := range []bool{false, true} {
		if _, err := dst.ImportJSON([]byte(bad), replace); err == nil {
			t.Fatalf("replace=%v: expected error", replace)
		}
	}
	if _, err := dst.ImportJSON([]byte(`not json`), true); err == nil {
		t.Fatal("expected json error")
	}
	if _, err := dst.ImportJSON([]byte(`{"version":2}`), true); err == nil {
		t.Fatal("expected version error")
	}
	rs, _ := dst.ListRules(RuleFilter{IncludeDisabled: true})
	if len(rs) != 2 {
		t.Fatalf("rollback failed, rules = %d", len(rs))
	}
	if w, _ := dst.ListWorkspaces(); len(w) != 1 {
		t.Fatalf("rollback failed, workspaces = %d", len(w))
	}

	res, err := dst.ImportJSON(data, true)
	if err != nil || res.Rules != 1 || res.Workspaces != 0 {
		t.Fatalf("replace import = %+v, %v", res, err)
	}
	rs, _ = dst.ListRules(RuleFilter{IncludeDisabled: true})
	if len(rs) != 1 || rs[0].Title != "from-src" {
		t.Fatalf("replace result = %+v", rs)
	}
	if w, _ := dst.ListWorkspaces(); len(w) != 0 {
		t.Fatal("workspaces should be cleared")
	}
}

func TestRenderMarkdown(t *testing.T) {
	s, _ := newStore(t)
	base := t.TempDir()
	root := dir(t, base, "r")
	ws := mustWS(t, s, "myws", root)
	mustRule(t, s, Rule{Scope: "global", Title: "Never leak", Severity: "must", Category: "security", Key: "leak", Content: "line1\nline2"})
	mustRule(t, s, Rule{Scope: "workspace", WorkspaceID: ws.ID, Title: "Prefer small", Severity: "should"})
	mustRule(t, s, Rule{Scope: "global", Title: "FYI", Severity: "info"})

	e, _ := s.Effective(root)
	md := RenderMarkdown(e)
	for _, want := range []string{root, "myws", "MUST", "SHOULD", "INFO", "Never leak", "global", "security", "leak", "line2", "workspace:myws"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q:\n%s", want, md)
		}
	}
	if strings.Index(md, "MUST") > strings.Index(md, "SHOULD") || strings.Index(md, "SHOULD") > strings.Index(md, "INFO") {
		t.Errorf("sections out of order:\n%s", md)
	}

	empty, _ := newStore(t)
	e2, _ := empty.Effective(root)
	md2 := RenderMarkdown(e2)
	if !strings.Contains(strings.ToLower(md2), "no rules") || strings.Contains(md2, "MUST") {
		t.Errorf("empty markdown = %q", md2)
	}
}

func TestConcurrentWrites(t *testing.T) {
	s, _ := newStore(t)
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.SaveRule(Rule{Scope: "global", Title: "t", Content: "c", Enabled: true})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	rs, _ := s.ListRules(RuleFilter{})
	if len(rs) != 20 {
		t.Fatalf("rules = %d", len(rs))
	}
}

func TestDefaultPath(t *testing.T) {
	if p := DefaultPath(); !strings.HasSuffix(p, filepath.Join(".oramcp", "hardening.db")) {
		t.Fatalf("DefaultPath = %q", p)
	}
}
