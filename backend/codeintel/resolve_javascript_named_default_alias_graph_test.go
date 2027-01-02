//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptDefaultImportAliasBoundaries(t *testing.T) {
	const named = "import {default as send} from './origin.mjs';\n"
	const ordinary = "import send from './origin.mjs';\n"
	const call = "function run() { send(); }\n"
	for _, tc := range []struct {
		name, main, nameQuery                 string
		importFound, importTarget, callTarget bool
	}{
		{"ordinary_control", ordinary + call, "send", true, true, true},
		{"competing_ordinary_external", named + "import send from 'third-party';\n" + call, "send", true, true, false},
		{"competing_nonnamed_unindexed", "import send from './fixtures/data.mjs?variant=2';\n" + named + call, "send", true, true, false},
		{"competing_named_string_unindexed", named + "import {'out-name' as send} from 'third-party';\n" + call, "send", true, true, false},
		{"ordinary_competing_named_default_external", ordinary + "import {default as send} from 'third-party';\n" + call, "send", true, true, false},
		{"attribute_control", "import {default as send} from './origin.mjs' with {type:'json'};\n" + call, "send", true, false, false},
		{"combined_clause_ordinary", "import standard, {default as send} from './origin.mjs';\nfunction run(){ standard(); send(); }", "standard", true, true, true},
		{"combined_clause_named", "import standard, {default as send} from './origin.mjs';\nfunction run(){ standard(); send(); }", "send", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"origin.mjs": {Data: []byte("\nexport default function originSend() {}\n")},
				"main.mjs":   {Data: []byte(tc.main)},
			})
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References(tc.nameQuery)
			foundImport, foundCall := 0, 0
			for _, ref := range refs {
				want := false
				switch ref.Kind {
				case "import":
					foundImport++
					want = tc.importTarget
				case "call":
					foundCall++
					want = tc.callTarget
				default:
					t.Errorf("unexpected occurrence: %+v", ref)
				}
				if want {
					wantTarget(t, ref, "origin.mjs", "originSend", "function", 2)
				} else if ref.Target != nil {
					t.Errorf("unexpected target for %s: %+v", ref.Kind, ref.Target)
				}
			}
			if (foundImport == 1) != tc.importFound || foundImport > 1 || foundCall != 1 {
				t.Errorf("wrong occurrences: %+v", refs)
			}
		})
	}
}

func TestJavaScriptNamedDefaultImportForwarding(t *testing.T) {
	for _, tc := range []struct {
		name, sources, origin string
		targets               bool
	}{
		{"ordinary_control", "import send from './origin.mjs';\nexport {send as deliver};", "export default function source() {}", true},
		{"named", "import {default as send} from './origin.mjs';\nexport {send as deliver};", "export default function source() {}", true},
		{"attributed", "import {default as send} from './origin.mjs' with {type:'json'};\nexport {send as deliver};", "export default function source() {}", false},
		{"duplicate_external", "import {default as send} from './origin.mjs';\nimport send from 'external';\nexport {send as deliver};", "export default function source() {}", false},
		{"anonymous", "import {default as send} from './origin.mjs';\nexport {send as deliver};", "export default function() {}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"origin.mjs": {Data: []byte(tc.origin)},
				"barrel.mjs": {Data: []byte(tc.sources)},
				"relay.mjs":  {Data: []byte("export {deliver as default} from './barrel.mjs';")},
				"main.mjs":   {Data: []byte("import use from './relay.mjs'; function run() { use(); }")},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, query := range []string{"deliver", "default", "use"} {
				refs := index.References(query)
				want := 1
				if query == "use" {
					want = 2
				}
				if got := len(refs); got != want {
					t.Errorf("%s has %d occurrences, want %d: %+v", query, got, want, refs)
				}
				for _, ref := range refs {
					if tc.targets {
						wantTarget(t, ref, "origin.mjs", "source", "function", 1)
					} else if ref.Target != nil {
						t.Errorf("unexpected target for %s: %+v", query, ref.Target)
					}
				}
			}
		})
	}
}
