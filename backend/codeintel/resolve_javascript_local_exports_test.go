//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptLocalExportLists(t *testing.T) {
	const named = "import {relay as invoke} from './entry.mjs'; function run() { invoke(); }"
	const def = "import invoke from './entry.mjs'; function run() { invoke(); }"
	const ns = "import * as api from './entry.mjs'; function run() { api.relay(); }"
	const origin = "export default function start() {}\nexport function work() {}"
	for _, tc := range []struct {
		name, main, entry, path, target, outward string
		line, exportRefs                         int
	}{
		{"declaration alias", named, "export {work as relay};\nfunction work() {}", "entry.mjs", "work", "relay", 2, 1},
		{"grouped const alias", ns, "const work = ((() => {}));\nexport {work as relay};", "entry.mjs", "work", "relay", 1, 1},
		{"local default alias", def, "function work() {}\nexport {work as default};", "entry.mjs", "work", "default", 1, 1},
		{"direct declaration with additional alias", named, "export function work() {}\nexport {work as relay};", "entry.mjs", "work", "relay", 1, 1},
		{"relative named import binding", named, "import {work as local} from './origin.mjs';\nexport {local as relay};", "origin.mjs", "work", "relay", 2, 1},
		{"relative default import binding", ns, "import local from './origin.mjs';\nexport {local as relay};", "origin.mjs", "start", "relay", 1, 1},
		{"named default import binding", ns, "import {default as local} from './origin.mjs';\nexport {local as relay};", "origin.mjs", "start", "relay", 1, 1},
		{"mutable binding", named, "let work = () => {};\nexport {work as relay};", "", "", "relay", 0, 1},
		{"nested binding", named, "function shell() { function work() {} }\nexport {work as relay};", "", "", "relay", 0, 1},
		{"ambiguous module binding", named, "const work = () => {};\nif (flag) { var work; }\nexport {work as relay};", "", "", "relay", 0, 1},
		{"unsupported package binding", named, "import {work as local} from 'external';\nexport {local as relay};", "", "", "relay", 0, 1},
		{"duplicate outward alias", named, "function work() {}\nexport {work as relay};\nexport {work as relay} from './origin.mjs';", "", "", "relay", 0, 2},
		{"direct outward collision", named, "export function relay() {}\nfunction work() {}\nexport {work as relay};", "", "", "relay", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.main)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"origin.mjs": {Data: []byte(origin)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("unexpected calls: %+v", calls)
			}
			check := func(ref codeintel.Reference) {
				t.Helper()
				if tc.line != 0 {
					wantTarget(t, ref, tc.path, tc.target, "function", tc.line)
				} else if ref.Target != nil {
					t.Errorf("unexpected target: %+v", ref.Target)
				}
			}
			check(calls[0])
			count := 0
			for _, ref := range index.References(tc.outward) {
				if ref.Path == "entry.mjs" && ref.Kind == "export" {
					check(ref)
					count++
				}
			}
			if count != tc.exportRefs {
				t.Fatalf("expected %d export occurrences, got %d", tc.exportRefs, count)
			}
		})
	}
}
