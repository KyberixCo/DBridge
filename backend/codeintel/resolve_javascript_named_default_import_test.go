//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptNamedDefaultImports(t *testing.T) {
	const stmt = "import {default as deliver} from './origin.mjs';"
	for _, tc := range []struct {
		name, caller          string
		importFound, imported bool
		called                bool
	}{
		{"named default form", stmt + "function run() { deliver(); }", true, true, true},
		{"parameter shadows binding", stmt + "function run(deliver) { deliver(); }", true, true, false},
		{"unindexed competing named binding", "import {other as deliver} from 'external';" + stmt + "function run() { deliver(); }", true, true, false},
		{"unindexed competing namespace", "import * as deliver from 'external';" + stmt + "function run() { deliver(); }", true, true, false},
		{"attributed import", "import {default as deliver} from './origin.mjs' with {type: 'json'}; function run() { deliver(); }", true, false, false},
		{"query path is unsupported", "import {default as deliver} from './origin.mjs?query'; function run() { deliver(); }", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.caller)},
				"origin.mjs": {Data: []byte("export default function work() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References("deliver")
			want := 1
			if tc.importFound {
				want++
			}
			if len(refs) != want || refs[len(refs)-1].Kind != "call" || (tc.importFound && refs[0].Kind != "import") {
				t.Fatalf("wrong import and call occurrences: %+v", refs)
			}
			for _, ref := range refs {
				resolved := tc.called
				if ref.Kind == "import" {
					resolved = tc.imported
				}
				if resolved {
					wantTarget(t, ref, "origin.mjs", "work", "function", 1)
				} else if ref.Target != nil {
					t.Errorf("unexpected destination on %s: %+v", ref.Kind, ref.Target)
				}
			}
		})
	}
}
