//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptStarAliasGraph(t *testing.T) {
	const namedImport = "import {publish as invoke} from './entry.mjs'; function entry() { invoke(); }"
	const defaultImport = "import invoke from './entry.mjs'; function entry() { invoke(); }"
	const namedOrigin = "export function publish() {}"
	type wildcard struct {
		path      string
		line, col int
	}
	tests := []struct {
		name, main, entry, hop, leaf, target string
		stars                                []wildcard
	}{
		{"explicit default above chain and named alias below", defaultImport,
			"export {publish as default} from './deep/first.mjs';",
			"/* header */\nexport /* comment */ * from './second.mjs'\n",
			"export default function implementation() {}",
			"implementation", []wildcard{{"deep/first.mjs", 2, 22}, {"deep/second.mjs", 1, 8}}},
		{"incoming wildcard cycle has no named target", namedImport,
			"export * from './deep/first.mjs';",
			"export * from './second.mjs';",
			namedOrigin,
			"", []wildcard{{"deep/first.mjs", 1, 8}, {"deep/second.mjs", 1, 8}, {"entry.mjs", 1, 8}}},
		{"default of the leaf is not visible", defaultImport,
			"export * from './deep/first.mjs';",
			"export * from '../origin.mjs';",
			"export default function implementation() {}",
			"", []wildcard{{"deep/first.mjs", 1, 8}, {"entry.mjs", 1, 8}}},
		{"ambiguous origin remains unresolved", namedImport,
			"export * from './deep/first.mjs';",
			"export * from '../origin.mjs';",
			"export function publish() {}\nconst another = 1;\nexport {another as publish};",
			"", []wildcard{{"deep/first.mjs", 1, 8}, {"entry.mjs", 1, 8}}},
		{"namespace on intermediate preserves the named wildcard", namedImport,
			"export * from './deep/first.mjs';",
			"export * from '../origin.mjs';\nexport * as nested from '../origin.mjs';",
			namedOrigin,
			"publish", []wildcard{{"deep/first.mjs", 1, 8}, {"entry.mjs", 1, 8}}},
		{"resource attribute stays unresolved", namedImport,
			"export * from './origin.mjs' with {type: 'json'};", "",
			namedOrigin, "", nil},
		{"preexisting import remains unchanged", namedImport,
			"export {publish} from './origin.mjs';", "",
			namedOrigin, "publish", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := fstest.MapFS{
				"main.mjs":       {Data: []byte(tt.main)},
				"entry.mjs":      {Data: []byte(tt.entry)},
				"origin.mjs":     {Data: []byte(tt.leaf)},
				"deep/first.mjs": {Data: []byte(tt.hop)},
			}
			switch tt.name {
			case "explicit default above chain and named alias below":
				files["deep/second.mjs"] = &fstest.MapFile{Data: []byte("export * from './names.mjs';")}
				files["deep/names.mjs"] = &fstest.MapFile{Data: []byte("export {default as publish} from '../origin.mjs';")}
			case "incoming wildcard cycle has no named target":
				files["deep/second.mjs"] = &fstest.MapFile{Data: []byte("export * from './first.mjs';")}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("entry")
			if len(calls) != 1 || calls[0].Path != "main.mjs" || calls[0].Name != "invoke" || calls[0].Kind != "call" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			if tt.target != "" {
				wantTarget(t, calls[0], "origin.mjs", tt.target, "function", 1)
			} else if calls[0].Target != nil {
				t.Errorf("unproven call has target: %+v", calls[0].Target)
			}
			var got []wildcard
			for _, ref := range index.References("*") {
				if ref.Kind != "export" || ref.Target != nil {
					t.Errorf("wrong wildcard metadata: %+v", ref)
				}
				got = append(got, wildcard{ref.Path, ref.Line, ref.Column})
			}
			if !slices.Equal(got, tt.stars) {
				t.Errorf("wildcards: got %+v, want %+v", got, tt.stars)
			}
		})
	}
}
