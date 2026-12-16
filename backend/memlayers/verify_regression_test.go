package memlayers

import (
	"testing"

	"oramcp/backend/contextchain"
	"oramcp/backend/memory"
)

func TestRegressionProposedTopicDoesNotShadow(t *testing.T) {
	f := newFixture(t, true, true)
	g := f.store(t, contextchain.LevelGlobal)
	p := f.store(t, contextchain.LevelProject)
	save(t, g, "global rule", "alpha content", "rules/x")
	// a *proposed* project-layer topic must not hide the active global one
	if _, err := p.Save(memory.SaveInput{Type: "decision", Title: "proposal", Content: "alpha beta", TopicKey: "rules/x", Proposed: true}); err != nil {
		t.Fatal(err)
	}
	hits, err := Search(f.layers, memory.SearchInput{Query: "alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Level != contextchain.LevelGlobal {
		t.Fatalf("hits: %+v", hits)
	}
	ctx, _ := Context(f.layers, 8000, false)
	if !contains(ctx, "global rule") || contains(ctx, "proposal") {
		t.Fatalf("ctx: %s", ctx)
	}
}
func contains(a, b string) bool { return len(b) > 0 && (len(a) >= len(b)) && (indexOf(a, b) >= 0) }
func indexOf(a, b string) int {
	for i := 0; i+len(b) <= len(a); i++ {
		if a[i:i+len(b)] == b {
			return i
		}
	}
	return -1
}
