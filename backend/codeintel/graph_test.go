//go:build gotreesitter_no_copyleft

package codeintel

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func buildGraph(t *testing.T, files map[string]string) *Index {
	t.Helper()
	repository := fstest.MapFS{}
	for name, source := range files {
		repository[name] = &fstest.MapFile{Data: []byte(source)}
	}
	index, err := Build(context.Background(), repository)
	if err != nil {
		t.Fatal(err)
	}
	return index
}

const chainSource = "def leaf():\n    pass\n\ndef middle():\n    leaf()\n\ndef top():\n    middle()\n    obj.leaf()\n\ntop()\n"

func sites(rows []Caller) []string {
	out := []string{}
	for _, row := range rows {
		from := "-"
		if row.From != nil {
			from = row.From.Name
		}
		out = append(out, fmt.Sprintf("%s:%d:%v", from, row.Line, row.Target != nil))
	}
	return out
}

func TestCallersNameTheCallingDeclaration(t *testing.T) {
	index := buildGraph(t, map[string]string{"a.py": chainSource})
	if got := sites(index.Callers("leaf")); !slices.Equal(got, []string{"middle:5:true", "top:9:false"}) {
		t.Fatalf("callers of leaf = %v", got)
	}
	if got := sites(index.Callers("top")); !slices.Equal(got, []string{"-:11:true"}) {
		t.Fatalf("callers of top = %v", got)
	}
}

func TestImpactFollowsOnlyProvenDestinationsToTheRequestedDepth(t *testing.T) {
	index := buildGraph(t, map[string]string{"a.py": chainSource})
	show := func(impact Impact) string {
		var out []string
		for _, step := range impact.Steps {
			from := "-"
			if step.From != nil {
				from = step.From.Name
			}
			out = append(out, fmt.Sprintf("%d:%s->%s", step.Depth, from, step.Target.Name))
		}
		return strings.Join(out, " ") + fmt.Sprintf(" unproven=%d", len(impact.Unproven))
	}
	if got := show(index.Impact("leaf", 1)); got != "1:middle->leaf unproven=1" {
		t.Fatalf("depth 1 = %q", got)
	}
	if got := show(index.Impact("leaf", 5)); got != "1:middle->leaf 2:top->middle 3:-->top unproven=1" {
		t.Fatalf("depth 5 = %q", got)
	}
}

func TestImpactStopsOnRecursion(t *testing.T) {
	index := buildGraph(t, map[string]string{"a.py": "def a():\n    b()\n\ndef b():\n    a()\n"})
	if got := len(index.Impact("a", 5).Steps); got != 2 {
		t.Fatalf("steps = %d", got)
	}
}

func TestExploreReturnsDeclarationsNeighborsAndPaths(t *testing.T) {
	index := buildGraph(t, map[string]string{"a.py": chainSource, "b.py": "def other():\n    pass\n"})
	result := index.Explore("how does top reach leaf?")
	var names []string
	for _, entry := range result.Declarations {
		names = append(names, entry.Name)
	}
	if !slices.Equal(names, []string{"top", "leaf"}) || result.Truncated {
		t.Fatalf("declarations = %v truncated=%v", names, result.Truncated)
	}
	if len(result.Declarations[0].Calls) != 1 || result.Declarations[0].Calls[0].Name != "middle" ||
		len(result.Declarations[1].Callers) != 2 {
		t.Fatalf("neighbors = %+v", result.Declarations)
	}
	if len(result.Paths) != 1 || len(result.Paths[0]) != 3 || result.Paths[0][1].Name != "middle" {
		t.Fatalf("paths = %+v", result.Paths)
	}
	if got := index.Explore("oth"); len(got.Declarations) != 1 || got.Declarations[0].Name != "other" {
		t.Fatalf("partial word = %+v", got.Declarations)
	}
	if got := index.Explore("zzz"); len(got.Declarations) != 0 {
		t.Fatalf("no match = %+v", got.Declarations)
	}
}

func TestCallerLookupStaysLinearForRepeatedDeclarations(t *testing.T) {
	index := buildGraph(t, map[string]string{"a.py": strings.Repeat("def f():\n    g()\n", 10000) + "def g():\n    pass\n"})
	// A loaded machine can exhaust the parser's time limit, which omits the
	// file. That says nothing about the lookup this test measures.
	for _, skipped := range index.SkippedSources() {
		if skipped.Reason == "parser_resource_limit" {
			t.Skipf("fixture not parsed: %s", skipped.Reason)
		}
	}
	start := time.Now()
	if got := len(index.Callers("g")); got != 10000 {
		t.Fatalf("callers = %d", got)
	}
	index.Explore("g")
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("caller lookup took %v", elapsed)
	}
}
