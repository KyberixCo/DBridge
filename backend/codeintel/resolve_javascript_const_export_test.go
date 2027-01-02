//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptExportedConstFunctions(t *testing.T) {
	const named = "import {send as deliver} from './module.mjs'; function run() { deliver(); }"
	const namespace = "import * as api from './module.mjs'; function run() { api.send(); }"
	for _, tc := range []struct {
		name, caller, declaration, query string
		resolved                         bool
	}{
		{"named arrow function", named, "export const send = () => {};", "deliver", true},
		{"namespace function expression", namespace, "export const send = function internal() {};", "api.send", true},
		{"parenthesized named arrow", named, "export const send = (() => {});", "deliver", true},
		{"parenthesized namespace generator", namespace, "export const send = ((function* () {}));", "api.send", true},
		{"parenthesized export with competing binding", named, "export const send = (() => {}); export const send = 42;", "deliver", false},
		{"multiple declarators", named, "export const unrelated = 1, send = () => {};", "deliver", true},
		{"duplicate nonfunction export", named, "export const send = () => {}; export const send = 42;", "deliver", false},
		{"competing re-export", named, "export const send = () => {}; export {other as send} from './other.mjs';", "deliver", false},
		{"duplicate escaped spelling", named, `export const send = () => {}; export const s\u0065nd = () => {};`, "deliver", false},
		{"mutable binding", named, "export let send = () => {};", "deliver", false},
		{"not exported directly", named, "const send = () => {}; export {send};", "deliver", false},
		{"not a function", namespace, "export const send = 0;", "api.send", false},
		{"shadowed alias", "import {send as deliver} from './module.mjs'; function run(deliver) { deliver(); }", "export const send = () => {};", "deliver", false},
		{"attributed import", "import {send as deliver} from './module.mjs' with {type: 'json'}; function run() { deliver(); }", "export const send = () => {};", "deliver", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.caller)},
				"module.mjs": {Data: []byte("\n" + tc.declaration)},
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.query == "deliver" {
				refs := index.References("deliver")
				if len(refs) != 2 || refs[0].Kind != "import" || refs[1].Kind != "call" {
					t.Fatalf("named references: %+v", refs)
				}
				if tc.resolved {
					wantTarget(t, refs[0], "module.mjs", "send", "function", 2)
				} else if tc.name == "attributed import" && refs[0].Target != nil {
					t.Fatalf("incorrect attributed import destination: %+v", refs[0].Target)
				}
			}
			refs := index.Calls("run")
			if len(refs) != 1 || refs[0].Name != tc.query || refs[0].Kind != "call" || refs[0].Path != "main.mjs" {
				t.Fatalf("calls: %+v", refs)
			}
			if tc.resolved {
				wantTarget(t, refs[0], "module.mjs", "send", "function", 2)
			} else if refs[0].Target != nil {
				t.Fatalf("incorrect export destination: %+v", refs[0].Target)
			}
		})
	}
}
