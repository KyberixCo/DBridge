//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaReferencesAndPrivateCalls(t *testing.T) {
	files := fstest.MapFS{
		"app/Runner.java":     {Data: []byte("package app;\nimport fixture.Widget;\nclass Runner {\n  private void work() {}\n  private void mixed() {}\n  private void mixed(int n) {}\n  void run() { this.work(); work(); mixed(); other.work(); }\n}\n")},
		"fixture/Widget.java": {Data: []byte("package fixture;\npublic class Widget {}\n")},
		"other/Widget.java":   {Data: []byte("package other;\npublic class Widget {}\n")},
	}
	index, err := codeintel.Build(context.Background(), files)
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("run")
	if len(calls) != 4 {
		t.Fatalf("calls: %+v", calls)
	}
	for _, call := range calls[:2] {
		wantTarget(t, call, "app/Runner.java", "work", "method", 4)
	}
	for _, call := range calls[2:] {
		if call.Target != nil {
			t.Fatalf("guessed target for overloaded/dynamic call: %+v", call)
		}
	}
	imports := index.References("fixture.Widget")
	if len(imports) != 1 || imports[0].Kind != "import" {
		t.Fatalf("imports: %+v", imports)
	}
	wantTarget(t, imports[0], "fixture/Widget.java", "Widget", "class", 2)
	files["fixture/Duplicate.java"] = &fstest.MapFile{Data: []byte("package fixture; class Widget {}")}
	index, err = codeintel.Build(context.Background(), files)
	if err != nil {
		t.Fatal(err)
	}
	if refs := index.References("fixture.Widget"); len(refs) != 1 || refs[0].Target != nil {
		t.Fatalf("ambiguous import: %+v", refs)
	}
}

func TestResolveJavaPrivateCallsWithComments(t *testing.T) {
	files := fstest.MapFS{
		"Runner.java": {Data: []byte(`class Runner {
  private void work(/* no parameters */) {}
  void run() { this.work(/* no arguments */); work(); }
}`)},
	}
	index, err := codeintel.Build(t.Context(), files)
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("run")
	if len(calls) != 2 {
		t.Fatalf("calls: %+v", calls)
	}
	for _, call := range calls {
		wantTarget(t, call, "Runner.java", "work", "method", 2)
	}
	refs := index.References("this.work")
	if len(refs) != 1 {
		t.Fatalf("references: %+v", refs)
	}
	wantTarget(t, refs[0], "Runner.java", "work", "method", 2)
}

func TestResolveJavaScriptImportsAndRefreshTargets(t *testing.T) {
	files := fstest.MapFS{
		"src/main.js":      {Data: []byte("import {send as deliver} from './lib.js';\nimport {send as blocked} from './lib.js';\nexport function run() { deliver(); }\nfunction shadow(blocked) { blocked(); }\n")},
		"src/lib.js":       {Data: []byte("export function send() {}\n")},
		"unrelated/lib.js": {Data: []byte("export function send() {}\n")},
	}
	cache := codeintel.NewRepositoryIndex(files)
	index, err := cache.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("run")
	if len(calls) != 1 {
		t.Fatalf("calls: %+v", calls)
	}
	wantTarget(t, calls[0], "src/lib.js", "send", "function", 1)
	refs := index.References("deliver")
	if len(refs) != 2 || refs[0].Kind != "import" || refs[1].Kind != "call" {
		t.Fatalf("references: %+v", refs)
	}
	for _, ref := range refs {
		wantTarget(t, ref, "src/lib.js", "send", "function", 1)
	}
	if shadowed := index.Calls("shadow"); len(shadowed) != 1 || shadowed[0].Target != nil {
		t.Fatalf("guessed destination despite a shadowing parameter: %+v", shadowed)
	}

	files["src/lib.js"].Data = []byte("\nexport function send() {}\n")
	updated, err := cache.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	wantTarget(t, updated.Calls("run")[0], "src/lib.js", "send", "function", 2)
	call := updated.Calls("run")[0]
	call.Target.Name = "modified by client"
	wantTarget(t, updated.Calls("run")[0], "src/lib.js", "send", "function", 2)
	delete(files, "src/lib.js")
	deleted, err := cache.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := deleted.Calls("run"); len(got) != 1 || got[0].Target != nil {
		t.Fatalf("removed import fell back to an unrelated declaration: %+v", got)
	}
	wantTarget(t, index.Calls("run")[0], "src/lib.js", "send", "function", 1)
}

func wantTarget(t *testing.T, ref codeintel.Reference, path, name, kind string, line int) {
	t.Helper()
	target := ref.Target
	if target == nil || target.Path != path || target.Name != name || target.Kind != kind || target.Line != line || target.Column < 1 {
		t.Fatalf("destination: %+v (want %s:%d %s %s)", target, path, line, kind, name)
	}
}

func TestJavaScriptDoesNotResolveEscapedShadowOrDirectoryImport(t *testing.T) {
	cases := []struct{ name, source string }{
		{"escaped parameter", `import {send as a} from './lib.mjs'; export function run(\u0061) { a(); }`},
		{"trailing slash", `import {send as a} from './lib.mjs/'; export function run() { a(); }`},
		{"trailing dot segment", `import {send as a} from './lib.mjs/.'; export function run() { a(); }`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(context.Background(), fstest.MapFS{
				"src/main.mjs": {Data: []byte(tc.source)},
				"src/lib.mjs":  {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			if calls := index.Calls("run"); len(calls) != 1 || calls[0].Target != nil {
				t.Fatalf("guessed target for unsupported call: %+v", calls)
			}
		})
	}
}

func TestResolveJavaImportWithEmbeddedComments(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{
		"Runner.java": {Data: []byte("package app;\nimport fixture./* request note */tools.// second note\nWidget;\nclass Runner {}")},
		"Widget.java": {Data: []byte("package fixture./* declaration note */tools;\npublic class Widget {}")},
	})
	if err != nil {
		t.Fatal(err)
	}
	refs := index.References("fixture.tools.Widget")
	if len(refs) != 1 || refs[0].Kind != "import" || refs[0].Line != 2 {
		t.Fatalf("canonical import: %+v", refs)
	}
	wantTarget(t, refs[0], "Widget.java", "Widget", "class", 2)
	if leaked := index.References("fixture./*requestnote*/tools.//secondnoteWidget"); len(leaked) != 0 {
		t.Fatalf("comment text was indexed: %+v", leaked)
	}
	data, err := json.Marshal(refs)
	if err != nil || strings.Contains(string(data), "note") {
		t.Fatalf("comment text in reference metadata: %s, %v", data, err)
	}
}
