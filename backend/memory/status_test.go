package memory

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationV1ToV2KeepsData(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "memory.db")
	raw, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(schemaV1); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO observations(type,title,content,scope,topic_key,normalized_hash,created_at,updated_at,last_seen_at)
		VALUES ('decision','legacy title','legacy content','project','legacy/topic','h',1,1,1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open v1 db: %v", err)
	}
	defer s.Close()
	var v int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil || v != 2 {
		t.Fatalf("user_version = %d, %v; want 2", v, err)
	}
	list, err := s.List(ListInput{})
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if list[0].Title != "legacy title" || list[0].Status != "active" {
		t.Fatalf("migrated row = %+v", list[0])
	}
	hits, err := s.Search(SearchInput{Query: "legacy"})
	if err != nil || len(hits) != 1 {
		t.Fatalf("search after migration = %+v, %v", hits, err)
	}
}

func TestProposedHiddenFromActiveViews(t *testing.T) {
	s, _ := newStore(t)
	mustSave(t, s, SaveInput{Title: "active alpha", Content: "alpha body"})
	p := mustSave(t, s, SaveInput{Title: "proposed alpha", Content: "alpha proposal", Proposed: true})
	if p.Observation.Status != "proposed" {
		t.Fatalf("status = %q", p.Observation.Status)
	}
	hits, _ := s.Search(SearchInput{Query: "alpha"})
	if len(hits) != 1 || hits[0].Title != "active alpha" {
		t.Fatalf("search hits = %+v", hits)
	}
	list, _ := s.List(ListInput{})
	if len(list) != 1 || list[0].Status != "active" {
		t.Fatalf("default list = %+v", list)
	}
	list, _ = s.List(ListInput{Status: "proposed"})
	if len(list) != 1 || list[0].ID != p.Observation.ID {
		t.Fatalf("proposed list = %+v", list)
	}
	list, _ = s.List(ListInput{Status: "all"})
	if len(list) != 2 {
		t.Fatalf("all list = %+v", list)
	}
	if _, err := s.List(ListInput{Status: "bogus"}); err == nil || !strings.Contains(err.Error(), "unknown status") {
		t.Fatalf("bogus status err = %v", err)
	}
	ctx, _ := s.Context(ContextInput{})
	if strings.Contains(ctx, "proposed alpha") || !strings.Contains(ctx, "active alpha") {
		t.Fatalf("context = %q", ctx)
	}
	st, _ := s.Stats()
	if st.Observations != 1 || st.Proposed != 1 {
		t.Fatalf("stats = %+v", st)
	}
}

func TestProposalNeverOverwritesActiveTopic(t *testing.T) {
	s, _ := newStore(t)
	a := mustSave(t, s, SaveInput{Title: "rule", Content: "active content", TopicKey: "policy/x"})
	p := mustSave(t, s, SaveInput{Title: "rule", Content: "proposed content", TopicKey: "policy/x", Proposed: true})
	if p.Observation.ID == a.Observation.ID || p.Action != "created" {
		t.Fatalf("proposal merged into active: %+v", p)
	}
	got, _ := s.Get(a.Observation.ID)
	if got.Observation.Content != "active content" {
		t.Fatalf("active overwritten: %q", got.Observation.Content)
	}
	// a second proposal on the same topic upserts the proposal, not the active one
	p2 := mustSave(t, s, SaveInput{Title: "rule", Content: "proposed v2", TopicKey: "policy/x", Proposed: true})
	if p2.Observation.ID != p.Observation.ID || p2.Action != "updated" {
		t.Fatalf("second proposal = %+v", p2)
	}
	// an active save with the same topic updates the active one only
	a2 := mustSave(t, s, SaveInput{Title: "rule", Content: "active v2", TopicKey: "policy/x"})
	if a2.Observation.ID != a.Observation.ID || a2.Action != "updated" {
		t.Fatalf("active upsert = %+v", a2)
	}
}

func TestApproveProposal(t *testing.T) {
	s, _ := newStore(t)
	p := mustSave(t, s, SaveInput{Title: "new thing", Content: "body", TopicKey: "t/new", Proposed: true})
	o, err := s.Approve(p.Observation.ID)
	if err != nil || o.Status != "active" || o.ID != p.Observation.ID {
		t.Fatalf("approve = %+v, %v", o, err)
	}
	if hits, _ := s.Search(SearchInput{Query: "new thing"}); len(hits) != 1 {
		t.Fatalf("approved not searchable: %+v", hits)
	}
	if _, err := s.Approve(o.ID); err == nil || !strings.Contains(err.Error(), "not a proposal") {
		t.Fatalf("approve active err = %v", err)
	}
	if _, err := s.Approve(9999); err == nil {
		t.Fatal("approve missing must fail")
	}
}

func TestApproveMergesIntoActiveTopic(t *testing.T) {
	s, _ := newStore(t)
	a := mustSave(t, s, SaveInput{Title: "rule", Content: "old", TopicKey: "policy/x"})
	p := mustSave(t, s, SaveInput{Title: "rule v2", Content: "new content", TopicKey: "policy/x", Proposed: true})
	o, err := s.Approve(p.Observation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if o.ID != a.Observation.ID || o.Content != "new content" || o.Title != "rule v2" || o.RevisionCount != 2 {
		t.Fatalf("merged = %+v", o)
	}
	if _, err := s.Get(p.Observation.ID); err == nil {
		t.Fatal("proposal row must be deleted after merge")
	}
	d, _ := s.Get(a.Observation.ID)
	if len(d.Versions) != 1 || d.Versions[0].Content != "old" {
		t.Fatalf("versions = %+v", d.Versions)
	}
}

func TestRejectProposal(t *testing.T) {
	s, _ := newStore(t)
	p := mustSave(t, s, SaveInput{Title: "nope", Content: "x", Proposed: true})
	a := mustSave(t, s, SaveInput{Title: "keep", Content: "y"})
	if err := s.Reject(a.Observation.ID); err == nil || !strings.Contains(err.Error(), "not a proposal") {
		t.Fatalf("reject active err = %v", err)
	}
	if err := s.Reject(p.Observation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(p.Observation.ID); err == nil {
		t.Fatal("rejected proposal must be hard-deleted")
	}
}

func TestContextTitleAndExcludeTopics(t *testing.T) {
	s, _ := newStore(t)
	mustSave(t, s, SaveInput{Title: "kept one", Content: "c", TopicKey: "a/keep"})
	mustSave(t, s, SaveInput{Title: "hidden one", Content: "c", TopicKey: "a/hide"})
	out, _ := s.Context(ContextInput{Title: "## Repo: demo", ExcludeTopics: map[string]bool{"a/hide": true}})
	if !strings.HasPrefix(out, "## Repo: demo\n") || !strings.Contains(out, "kept one") || strings.Contains(out, "hidden one") {
		t.Fatalf("context = %q", out)
	}
	// default header unchanged
	def, _ := s.Context(ContextInput{})
	if !strings.HasPrefix(def, "# Project memory") {
		t.Fatalf("default header = %q", def)
	}
}

func TestManagerLayerStores(t *testing.T) {
	base := t.TempDir()
	reg := filepath.Join(base, "data", "memory-projects.json")
	m := NewManager(reg)
	defer m.CloseAll()
	g, err := m.OpenGlobal()
	if err != nil {
		t.Fatal(err)
	}
	g2, _ := m.OpenGlobal()
	if g != g2 {
		t.Fatal("global store must be cached")
	}
	if _, err := os.Stat(filepath.Join(base, "data", "memory", "global.db")); err != nil {
		t.Fatalf("global.db: %v", err)
	}
	ps, err := m.OpenProjectLayer("ws_1-a")
	if err != nil || ps == g {
		t.Fatalf("project layer: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "data", "memory", "projects", "ws_1-a.db")); err != nil {
		t.Fatalf("project db: %v", err)
	}
	for _, bad := range []string{"", "../x", "a/b", "a b", "a.b"} {
		if _, err := m.OpenProjectLayer(bad); err == nil {
			t.Fatalf("id %q must be rejected", bad)
		}
	}
	if list, _ := m.Projects(); len(list) != 0 {
		t.Fatalf("layer stores must not enter the repo registry: %+v", list)
	}
}
