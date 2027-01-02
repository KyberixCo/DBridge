//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptMixedStarExports(t *testing.T) {
	const caller = "import {send as invoke} from './entry.mjs'; function run() { invoke(); }"
	const def = "import invoke from './entry.mjs'; function run() { invoke(); }"
	const star = "export * from './origin.mjs';\n"
	const origin = "export function send() {}\nexport default function start() {}"
	for _, tc := range []struct {
		name, main, entry, middle, target, symbol string
		line                                      int
	}{
		{"unreserved reaches origin", caller, star + "export const local = () => {};", "", "origin.mjs", "send", 1},
		{"direct const takes precedence", caller, star + "export const send = () => {};", "", "entry.mjs", "send", 2},
		{"nonfunction reserves outward slot", caller, star + "export const send = 0;", "", "", "", 0},
		{"class reserves outward slot", caller, star + "export class send {}", "", "", "", 0},
		{"missing explicit alias does not fall through", caller, star + "export {missing as send} from './absent.mjs';", "", "", "", 0},
		{"unsupported local binding still reserves slot", caller, star + "let work = () => {}; export {work as send};", "", "", "", 0},
		{"explicit relative alias overrides star", caller, star + "export {other as send} from './middle.mjs';", "export function other() {}", "middle.mjs", "other", 1},
		{"empty explicit list reserves no names", caller, star + "export {};", "", "origin.mjs", "send", 1},
		{"chain through two mixed modules", caller, "export * from './middle.mjs'; export const first = 0;", star + "export const second = 0;", "origin.mjs", "send", 1},
		{"standalone before mixed module", caller, "export * from './middle.mjs';", star + "export const local = 0;", "origin.mjs", "send", 1},
		{"mixed cycle without requested slot", caller, "export * from './middle.mjs'; export const first = 0;", "export * from './entry.mjs'; export const second = 0;", "", "", 0},
		{"explicit slot terminates mixed cycle", caller, "export * from './middle.mjs'; export const first = 0;", "export * from './entry.mjs';\nexport const send = () => {};", "middle.mjs", "send", 2},
		{"default does not fall through", def, star + "export const local = 0;", "", "", "", 0},
		{"explicit named default still works", def, star + "export default function chosen() {}", "", "entry.mjs", "chosen", 2},
		{"named namespace consumes mixed origin", "import {api} from './entry.mjs'; function run() { api.send(); }", "export * as api from './middle.mjs';", star + "export const own = 0;", "origin.mjs", "send", 1},
		{"multiple competing stars stay unresolved", caller, star + "export * from './middle.mjs';", "export function send() {}", "", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.main)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"middle.mjs": {Data: []byte(tc.middle)},
				"origin.mjs": {Data: []byte(origin)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			if tc.line > 0 {
				wantTarget(t, calls[0], tc.target, tc.symbol, "function", tc.line)
			} else if calls[0].Target != nil {
				t.Fatalf("wrong destination: %+v", calls[0].Target)
			}
			for _, ref := range index.References("*") {
				if ref.Kind != "export" || ref.Target != nil {
					t.Fatalf("wildcard is not a function: %+v", ref)
				}
			}
		})
	}
}
