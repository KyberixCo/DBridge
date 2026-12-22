//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptExplicitReexports(t *testing.T) {
	const named = "import {send as deliver} from './barrel.mjs'; function run() { deliver(); }"
	const namespace = "import * as api from './barrel.mjs'; function run() { api.send(); }"
	const renamed = "export {work as send} from './origin.mjs';"
	const origin = "export const work = () => {};"
	for _, tc := range []struct {
		name, main, barrel, middle, origin, call string
		resolved                                 bool
	}{
		{"named alias", named, renamed, "", origin, "deliver", true},
		{"namespace alias", namespace, renamed, "", origin, "api.send", true},
		{"transitive alias", named, "export {forward as send} from './middle.mjs';", "export {work as forward} from './origin.mjs';", origin, "deliver", true},
		{"default source", named, "export {default as send} from './origin.mjs';", "", "export default function work() {}", "deliver", true},
		{"default alias", "import deliver from './barrel.mjs'; function run() { deliver(); }", "export {work as default} from './origin.mjs';", "", origin, "deliver", true},
		{"cycle", named, "export {forward as send} from './middle.mjs';", "export {send as forward} from './barrel.mjs';", origin, "deliver", false},
		{"duplicate outward name", named, renamed + renamed, "", origin, "deliver", false},
		{"star mixed into forwarding module", named, renamed + "export * from './origin.mjs';", "", origin, "deliver", false},
		{"missing source", named, "export {work as send} from './missing.mjs';", "", origin, "deliver", false},
		{"nonfunction origin", named, renamed, "", "export const work = 0;", "deliver", false},
		{"competing origin export", named, renamed, "", "export function work() {} export {other as work} from './middle.mjs';", "deliver", false},
		{"competing origin hoisted var", named, renamed, "", "export function work() {} if (true) { var work = 0; }", "deliver", false},
		{"competing origin loop var", named, renamed, "", "export function work() {} for (var work of []) {}", "deliver", false},
		{"competing default origin loop var", named, "export {default as send} from './origin.mjs';", "", "export default function work() {} for (var work in {}) {}", "deliver", false},
		{"unrelated origin hoisted var", named, renamed, "", "export function work() {} if (true) { var unrelated = 0; }", "deliver", true},
		{"cycle next to valid alias", named, renamed + "export {loop} from './barrel.mjs';", "", origin, "deliver", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.main)},
				"barrel.mjs": {Data: []byte(tc.barrel)},
				"middle.mjs": {Data: []byte(tc.middle)},
				"origin.mjs": {Data: []byte(tc.origin)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Name != tc.call || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("wrong syntactic calls: %+v", calls)
			}
			if tc.resolved {
				wantTarget(t, calls[0], "origin.mjs", "work", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", calls[0].Target)
			}
			if tc.name == "named alias" {
				refs := index.References("send")
				if len(refs) != 1 || refs[0].Kind != "export" || refs[0].Path != "barrel.mjs" {
					t.Fatalf("wrong re-export occurrence: %+v", refs)
				}
				wantTarget(t, refs[0], "origin.mjs", "work", "function", 1)
				refs = index.References("deliver")
				if len(refs) != 2 || refs[0].Kind != "import" {
					t.Fatalf("wrong import occurrence: %+v", refs)
				}
				wantTarget(t, refs[0], "origin.mjs", "work", "function", 1)
				if syms := index.Symbols("send"); len(syms) != 0 {
					t.Fatalf("invented declaration for alias: %+v", syms)
				}
			}
		})
	}
}
