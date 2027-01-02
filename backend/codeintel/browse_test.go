package codeintel

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRelationsKeepHomonymsApart(t *testing.T) {
	index := buildGraph(t, map[string]string{
		"a/a.go": "package a\nfunc Save() {}\nfunc UseA() { Save() }\nfunc Top() { UseA() }\n",
		"b/b.go": "package b\nfunc Save() {}\nfunc UseB() { Save() }\n",
		"c.py":   "def run(store):\n    store.Save()\n",
	})
	var first Symbol
	for _, symbol := range index.Symbols("Save") {
		if symbol.Path == "a/a.go" {
			first = symbol
		}
	}
	got := index.Relations(first, MaxImpactDepth)
	if len(got.Callers) != 1 || got.Callers[0].From.Name != "UseA" {
		t.Fatalf("callers = %+v", got.Callers)
	}
	if len(got.UnprovenCallers) != 1 || got.UnprovenCallers[0].Path != "c.py" || got.UnprovenCallers[0].Target != nil {
		t.Fatalf("unproven = %+v", got.UnprovenCallers)
	}
	if len(got.References) != 1 || got.References[0].Path != "a/a.go" {
		t.Fatalf("references = %+v", got.References)
	}
	var users []string
	for _, step := range got.Impact.Steps {
		users = append(users, step.From.Name)
	}
	if strings.Join(users, ",") != "UseA,Top" || len(got.Impact.Unproven) != 1 {
		t.Fatalf("impact = %v unproven=%d", users, len(got.Impact.Unproven))
	}
}

func TestRelationsSeparateOutgoingCalls(t *testing.T) {
	index := buildGraph(t, map[string]string{"a.go": "package a\nfunc Known() {}\nfunc Run(x T) { Known(); x.Unknown() }\n"})
	got := index.Relations(index.Symbols("Run")[0], 1)
	if len(got.Calls) != 1 || got.Calls[0].Target.Name != "Known" || len(got.UnresolvedCalls) != 1 || got.UnresolvedCalls[0].Target != nil {
		t.Fatalf("calls = %+v unresolved = %+v", got.Calls, got.UnresolvedCalls)
	}
}

func TestBrowseListsAFolderAndItsDeclarations(t *testing.T) {
	index, err := Build(context.Background(), fstest.MapFS{
		"top.go":       {Data: []byte("package a\nfunc Top() {}\n")},
		"pkg/one.go":   {Data: []byte("package p\nfunc One() {}\nfunc Two() {}\n")},
		"pkg/in/x.py":  {Data: []byte("def x():\n    pass\n")},
		"pkg/big.go":   {Data: []byte("package p\n" + strings.Repeat("// padding\n", 110000))},
		"pkgother.go":  {Data: []byte("package a\n")},
		"pkg/note.txt": {Data: []byte("not source")},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []FileEntry{
		{Path: "pkg/in", Directory: true, Files: 1},
		{Path: "pkg/big.go", Omitted: "file_size_limit"},
		{Path: "pkg/one.go", Declarations: 2},
	}
	got := index.List("pkg")
	if len(got) != len(want) {
		t.Fatalf("list = %+v", got)
	}
	for n := range want {
		if got[n] != want[n] {
			t.Fatalf("entry %d = %+v, want %+v", n, got[n], want[n])
		}
	}
	if root := index.List(""); len(root) != 3 || root[0].Path != "pkg" || root[0].Files != 3 {
		t.Fatalf("root = %+v", root)
	}
	if declared := index.Declarations("pkg/one.go"); len(declared) != 2 || declared[0].Name != "One" {
		t.Fatalf("declarations = %+v", declared)
	}
	counts := index.Counts()
	if counts.Files != 4 || counts.Declarations != 4 || counts.Omitted != 1 {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestMisparsedFilesAreReportedAsPartial(t *testing.T) {
	// Valid TSX that the embedded grammar misreads.
	tsx := "function F() {\n" + strings.Repeat("  u<A>(c);\n", 5) + "  g(() => {\n    f((k) => k + 1);\n  });\n}\n"
	files := fstest.MapFS{
		"page.tsx": {Data: []byte(tsx)},
		"ok.ts":    {Data: []byte("export function ok() {}\n")},
	}
	cache := NewRepositoryIndex(files)
	for range 2 { // The mark survives a cached refresh.
		index, err := cache.Refresh(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if got := index.Partial(); len(got) != 1 || got[0] != "page.tsx" || index.Counts().Partial != 1 {
			t.Fatalf("partial = %v", got)
		}
		// It is not an omission: MCP replies stay as they were.
		if len(index.SkippedSources()) != 0 {
			t.Fatalf("omitted = %v", index.SkippedSources())
		}
		for _, entry := range index.List("") {
			if entry.Partial != (entry.Path == "page.tsx") {
				t.Fatalf("entry = %+v", entry)
			}
		}
		for _, ref := range index.References("F") {
			t.Fatalf("unexpected reference %+v", ref)
		}
	}
}
