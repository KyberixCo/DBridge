package memlayers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/contextchain"
	"oramcp/backend/hardening"
	"oramcp/backend/memory"
)

type fixture struct {
	mgr    *memory.Manager
	chain  contextchain.Chain
	layers []Layer
}

func newFixture(t *testing.T, withRepo, withProject bool) fixture {
	t.Helper()
	base := t.TempDir()
	mgr := memory.NewManager(filepath.Join(base, "data", "memory-projects.json"))
	t.Cleanup(mgr.CloseAll)
	chain := contextchain.Chain{Path: base}
	if withRepo {
		root := filepath.Join(base, "repo")
		if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		chain.Repo = &memory.Project{Root: root, Name: "repo"}
	}
	if withProject {
		chain.Project = &hardening.Workspace{ID: "ws1", Name: "Acme"}
	}
	layers, err := Open(mgr, chain)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return fixture{mgr: mgr, chain: chain, layers: layers}
}

func (f fixture) store(t *testing.T, level contextchain.Level) *memory.Store {
	t.Helper()
	for _, l := range f.layers {
		if l.Level == level {
			return l.Store
		}
	}
	t.Fatalf("no layer %s", level)
	return nil
}

func save(t *testing.T, s *memory.Store, title, content, topic string) {
	t.Helper()
	if _, err := s.Save(memory.SaveInput{Type: "decision", Title: title, Content: content, TopicKey: topic}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenOrdersLayersClosestFirst(t *testing.T) {
	f := newFixture(t, true, true)
	var got []contextchain.Level
	var names []string
	for _, l := range f.layers {
		got = append(got, l.Level)
		names = append(names, l.Name)
	}
	want := []contextchain.Level{contextchain.LevelRepo, contextchain.LevelProject, contextchain.LevelGlobal}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("levels = %v", got)
	}
	if names[0] != "repo" || names[1] != "Acme" {
		t.Fatalf("names = %v", names)
	}
	g := newFixture(t, false, false)
	if len(g.layers) != 1 || g.layers[0].Level != contextchain.LevelGlobal {
		t.Fatalf("global-only layers = %+v", g.layers)
	}
	if f.layers[0].Store == f.layers[1].Store || f.layers[1].Store == f.layers[2].Store {
		t.Fatal("layers must use distinct stores")
	}
}

func TestSearchAggregatesClosestFirst(t *testing.T) {
	f := newFixture(t, true, true)
	save(t, f.store(t, contextchain.LevelGlobal), "global deploy note", "deploy via pipeline", "")
	save(t, f.store(t, contextchain.LevelProject), "project deploy note", "deploy to staging first", "")
	save(t, f.store(t, contextchain.LevelRepo), "repo deploy note", "deploy with make", "")
	hits, err := Search(f.layers, memory.SearchInput{Query: "deploy"})
	if err != nil || len(hits) != 3 {
		t.Fatalf("hits = %+v, %v", hits, err)
	}
	for i, want := range []contextchain.Level{contextchain.LevelRepo, contextchain.LevelProject, contextchain.LevelGlobal} {
		if hits[i].Level != want {
			t.Fatalf("hit %d level = %s, want %s", i, hits[i].Level, want)
		}
	}
	limited, _ := Search(f.layers, memory.SearchInput{Query: "deploy", Limit: 2})
	if len(limited) != 2 || limited[0].Level != contextchain.LevelRepo || limited[1].Level != contextchain.LevelProject {
		t.Fatalf("limit applies after merge: %+v", limited)
	}
}

func TestCloserTopicShadowsFartherOnes(t *testing.T) {
	f := newFixture(t, true, true)
	save(t, f.store(t, contextchain.LevelGlobal), "global db policy", "policy shadowed", "policy/db")
	save(t, f.store(t, contextchain.LevelGlobal), "global other policy", "policy visible", "policy/other")
	save(t, f.store(t, contextchain.LevelRepo), "repo db policy", "policy override", "policy/db")
	hits, _ := Search(f.layers, memory.SearchInput{Query: "policy"})
	titles := []string{}
	for _, h := range hits {
		titles = append(titles, h.Title)
	}
	joined := strings.Join(titles, "|")
	if len(hits) != 2 || strings.Contains(joined, "global db policy") || !strings.Contains(joined, "repo db policy") || !strings.Contains(joined, "global other policy") {
		t.Fatalf("shadowing wrong: %v", titles)
	}
	items, _ := List(f.layers, memory.ListInput{})
	if len(items) != 2 {
		t.Fatalf("list must hide shadowed topic: %+v", items)
	}
	ctx, _ := Context(f.layers, 0, false)
	if strings.Contains(ctx, "global db policy") || !strings.Contains(ctx, "repo db policy") {
		t.Fatalf("context shadowing wrong:\n%s", ctx)
	}
}

func TestProposedGlobalNeverAggregated(t *testing.T) {
	f := newFixture(t, true, false)
	if _, err := f.store(t, contextchain.LevelGlobal).Save(memory.SaveInput{Type: "decision", Title: "secret proposal zeta", Content: "zeta", Proposed: true}); err != nil {
		t.Fatal(err)
	}
	if hits, _ := Search(f.layers, memory.SearchInput{Query: "zeta"}); len(hits) != 0 {
		t.Fatalf("proposal leaked into search: %+v", hits)
	}
	if items, _ := List(f.layers, memory.ListInput{}); len(items) != 0 {
		t.Fatalf("proposal leaked into list: %+v", items)
	}
	if ctx, _ := Context(f.layers, 0, false); strings.Contains(ctx, "zeta") {
		t.Fatalf("proposal leaked into context:\n%s", ctx)
	}
}

func TestListCarriesLevelAndLimit(t *testing.T) {
	f := newFixture(t, true, false)
	save(t, f.store(t, contextchain.LevelGlobal), "g1", "c", "")
	save(t, f.store(t, contextchain.LevelRepo), "r1", "c", "")
	save(t, f.store(t, contextchain.LevelRepo), "r2", "c2", "")
	items, err := List(f.layers, memory.ListInput{})
	if err != nil || len(items) != 3 {
		t.Fatalf("items = %+v, %v", items, err)
	}
	if items[0].Level != contextchain.LevelRepo || items[1].Level != contextchain.LevelRepo || items[2].Level != contextchain.LevelGlobal || items[2].Title != "g1" {
		t.Fatalf("order/levels wrong: %+v", items)
	}
	if two, _ := List(f.layers, memory.ListInput{Limit: 2}); len(two) != 2 {
		t.Fatalf("limit = %d", len(two))
	}
}

func TestContextSectionsAndBudget(t *testing.T) {
	f := newFixture(t, true, true)
	save(t, f.store(t, contextchain.LevelRepo), "repo fact", "c", "")
	save(t, f.store(t, contextchain.LevelProject), "project fact", "c", "")
	save(t, f.store(t, contextchain.LevelGlobal), "global fact", "c", "")
	out, err := Context(f.layers, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "# Memory context\n") {
		t.Fatalf("header: %q", out)
	}
	iRepo, iProj, iGlob := strings.Index(out, "## Repo: repo"), strings.Index(out, "## Project: Acme"), strings.Index(out, "## Global")
	if iRepo < 0 || !(iRepo < iProj && iProj < iGlob) {
		t.Fatalf("sections out of order:\n%s", out)
	}
	for _, w := range []string{"repo fact", "project fact", "global fact"} {
		if !strings.Contains(out, w) {
			t.Fatalf("missing %q:\n%s", w, out)
		}
	}
	// a tight budget is never exceeded
	small, _ := Context(f.layers, 1024, false)
	if len(small) > 1024 {
		t.Fatalf("budget exceeded: %d", len(small))
	}
}

func TestContextBudgetSplitAndCarryOver(t *testing.T) {
	f := newFixture(t, true, true)
	long := strings.Repeat("x", 250)
	for i := 0; i < 40; i++ {
		save(t, f.store(t, contextchain.LevelRepo), "repo item "+string(rune('a'+i%26))+string(rune('a'+i/26)), long+string(rune('a'+i)), "")
		save(t, f.store(t, contextchain.LevelGlobal), "global item "+string(rune('a'+i%26))+string(rune('a'+i/26)), long+string(rune('a'+i)), "")
	}
	// project layer is empty: its share must flow to the next layer (global)
	out, _ := Context(f.layers, 8192, false)
	if len(out) > 8192 {
		t.Fatalf("over budget: %d", len(out))
	}
	iGlob := strings.Index(out, "## Global")
	globalBytes := len(out) - iGlob
	if globalBytes <= 8192*20/100 {
		t.Fatalf("global should receive the unused project budget, got %d bytes of %d", globalBytes, len(out))
	}
	iRepo, iProj := strings.Index(out, "## Repo: repo"), strings.Index(out, "## Project: Acme")
	if repoBytes := iProj - iRepo; repoBytes > 8192*50/100 {
		t.Fatalf("repo section exceeds its 50%% share: %d", repoBytes)
	}
}

func TestGlobalOnlyContext(t *testing.T) {
	f := newFixture(t, false, false)
	save(t, f.store(t, contextchain.LevelGlobal), "only global", "c", "")
	out, _ := Context(f.layers, 0, false)
	if strings.Contains(out, "## Repo") || strings.Contains(out, "## Project") || !strings.Contains(out, "## Global") || !strings.Contains(out, "only global") {
		t.Fatalf("out = %s", out)
	}
}

func TestPromoteCopiesOneLevelUpAndSoftDeletesSource(t *testing.T) {
	f := newFixture(t, true, true)
	repo := f.store(t, contextchain.LevelRepo)
	res, err := repo.Save(memory.SaveInput{Type: "decision", Title: "promote me", Content: "body", TopicKey: "k/promote"})
	if err != nil {
		t.Fatal(err)
	}
	o, to, err := Promote(f.layers, contextchain.LevelRepo, res.Observation.ID)
	if err != nil || to != contextchain.LevelProject {
		t.Fatalf("promote = %+v, %s, %v", o, to, err)
	}
	if o.Title != "promote me" || o.Content != "body" || o.TopicKey != "k/promote" || o.Status != "active" {
		t.Fatalf("copy = %+v", o)
	}
	src, _ := repo.Get(res.Observation.ID)
	if src.Observation.DeletedAt == nil {
		t.Fatal("source must be soft-deleted")
	}
	// second hop: project -> global, active (operator action)
	g, to, err := Promote(f.layers, contextchain.LevelProject, o.ID)
	if err != nil || to != contextchain.LevelGlobal || g.Status != "active" {
		t.Fatalf("promote to global = %+v, %s, %v", g, to, err)
	}
	if list, _ := f.store(t, contextchain.LevelGlobal).List(memory.ListInput{}); len(list) != 1 || list[0].Title != "promote me" {
		t.Fatalf("global list = %+v", list)
	}
	// global cannot go further
	if _, _, err := Promote(f.layers, contextchain.LevelGlobal, g.ID); err == nil || !strings.Contains(err.Error(), "global") {
		t.Fatalf("global promote err = %v", err)
	}
}

func TestPromoteRepoWithoutProjectFails(t *testing.T) {
	f := newFixture(t, true, false)
	res, _ := f.store(t, contextchain.LevelRepo).Save(memory.SaveInput{Type: "decision", Title: "t", Content: "c"})
	_, _, err := Promote(f.layers, contextchain.LevelRepo, res.Observation.ID)
	if err == nil || !strings.Contains(err.Error(), "project") {
		t.Fatalf("err = %v", err)
	}
	if o, _ := f.store(t, contextchain.LevelRepo).Get(res.Observation.ID); o.Observation.DeletedAt != nil {
		t.Fatal("failed promote must not delete the source")
	}
	if _, _, err := Promote(f.layers, contextchain.LevelRepo, 9999); err == nil {
		t.Fatal("missing observation must fail")
	}
}
