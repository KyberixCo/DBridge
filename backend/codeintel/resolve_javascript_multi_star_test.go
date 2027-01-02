//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptMultiStarExports(t *testing.T) {
	const bind = "import {send as invoke} from './entry.mjs'; function run() { invoke(); }"
	const multi = "export * from './a.mjs'; export * from './b.mjs';"
	const send = "export function send() {}"
	const halt = "export function halt() {}"
	for _, tc := range []struct {
		name, main, entry, a, b, target string
	}{
		{"unique name among disjoint catalogs", bind, multi, send, halt, "a.mjs"},
		{"right branch supplies the name", bind, multi, halt, send, "b.mjs"},
		{"empty source has no competing name", bind, multi, send, "", "a.mjs"},
		{"empty local export list is a closed empty catalog", bind, multi, send, "export {};", "a.mjs"},
		{"different functions compete", bind, multi, send, send, ""},
		{"nonfunction export still competes", bind, multi, send, "export const send = 0;", ""},
		{"opaque branch is not absent", bind, multi, send, "const send = () => {}; export {send};", ""},
		{"missing branch is not absent", bind, "export * from './a.mjs'; export * from './missing.mjs';", send, halt, ""},
		{"same canonical origin is not ambiguous", bind, multi, "export * from './leaf.mjs';", "export * from './leaf.mjs';", "leaf.mjs"},
		{"cycle with a unique exiting origin", bind, "export * from './entry.mjs'; export * from './leaf.mjs';", "", "", "leaf.mjs"},
		{"cycle without the name stays unresolved", bind, multi, "export * from './entry.mjs';", halt, ""},
		{"ordinary namespace sees the unique export", "import * as ns from './entry.mjs'; function run() { ns.send(); }", multi, send, halt, "a.mjs"},
		{"explicit forwarding can consume the result", "import {send as invoke} from './bridge.mjs'; function run() { invoke(); }", multi, send, halt, "a.mjs"},
		{"default does not cross the wildcards", "import invoke from './entry.mjs'; function run() { invoke(); }", multi, "export default function send() {}", halt, ""},
		{"unrelated explicit slot preserves wildcard lookup", bind, multi + "export const version = 1;", send, halt, "a.mjs"},
		{"explicit callable wins over two wildcards", bind, multi + send, send, send, "entry.mjs"},
		{"explicit forwarding wins over two wildcards", bind, multi + "export {send} from './leaf.mjs';", send, send, "leaf.mjs"},
		{"explicit nonfunction masks two wildcards", bind, multi + "export const send = 0;", send, halt, ""},
		{"unresolved explicit forwarding masks two wildcards", bind, multi + "export {send} from './missing.mjs';", send, halt, ""},
		{"nested explicit callable wins before merging", bind, multi, "export * from './leaf.mjs';" + send, halt, "a.mjs"},
		{"nested explicit nonfunction competes", bind, multi, "export * from './leaf.mjs'; export const send = 0;", send, ""},
		{"nested mixed single with unrelated slot shares origin", bind, multi, "export * from './leaf.mjs'; export const version = 1;", "export * from './leaf.mjs';", "leaf.mjs"},
		{"nested mixed multiple with unrelated slot shares origin", bind, multi, "export * from './leaf.mjs'; export * from './empty.mjs'; export const version = 1;", "export * from './leaf.mjs';", "leaf.mjs"},
		{"unrelated local export list does not compete", bind, multi + "export const version = 1;", send, "const x = () => {}; export {x};", "a.mjs"},
		{"mixed wildcard does not bypass an opaque branch", bind, multi + "export const version = 1;", send, "export const {x} = {};", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.main)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"a.mjs":      {Data: []byte(tc.a)},
				"b.mjs":      {Data: []byte(tc.b)},
				"leaf.mjs":   {Data: []byte(send)},
				"empty.mjs":  {Data: []byte("")},
				"bridge.mjs": {Data: []byte("export {send} from './entry.mjs';")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			if tc.target != "" {
				wantTarget(t, calls[0], tc.target, "send", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", calls[0].Target)
			}
			var exported int
			for _, ref := range index.References("*") {
				if ref.Path == "entry.mjs" {
					if ref.Kind != "export" || ref.Target != nil {
						t.Errorf("wildcard is not a function: %+v", ref)
					}
					exported++
				}
			}
			want := 2
			if exported != want || len(index.References("")) != 0 {
				t.Errorf("wildcard count %d, want %d; no private metadata should be visible", exported, want)
			}
		})
	}
}
