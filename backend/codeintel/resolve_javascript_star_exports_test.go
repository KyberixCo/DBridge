//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptStandaloneStarExports(t *testing.T) {
	const consume = "import {send as deliver} from './entry.mjs'; function run() { deliver(); }"
	const star = "export * from './origin.mjs';"
	const origin = "export default function start() {}\nexport function send() {}"
	for _, tc := range []struct {
		name, main, entry, mid, origin string
		targetLine, stars              int
	}{
		{"named import through star", consume, star, "", origin, 2, 1},
		{"namespace call through star", "import * as api from './entry.mjs'; function run() { api.send(); }", star, "", origin, 2, 1},
		{"two consecutive stars", consume, "export * from './mid.mjs';", star, origin, 2, 2},
		{"explicit alias then star", consume, "export {send} from './mid.mjs';", star, origin, 2, 1},
		{"star then explicit alias", consume, "export * from './mid.mjs';", "export {send} from './origin.mjs';", origin, 2, 1},
		{"star then local alias", consume, star, "", "const work = () => {}; export {work as send};", 1, 1},
		{"default import stays unresolved", "import deliver from './entry.mjs'; function run() { deliver(); }", star, "", origin, 0, 1},
		{"namespace default stays unresolved", "import * as api from './entry.mjs'; function run() { api.default(); }", star, "", origin, 0, 1},
		{"explicit default through star stays unresolved", consume, "export {default as send} from './mid.mjs';", star, origin, 0, 1},
		{"star cycle", consume, "export * from './mid.mjs';", "export * from './entry.mjs';", origin, 0, 2},
		{"alias and star cycle", consume, "export {send} from './mid.mjs';", "export * from './entry.mjs';", origin, 0, 1},
		{"missing leaf", consume, "export * from './missing.mjs';", "", origin, 0, 1},
		{"unproven origin", consume, star, "", "export function send() {} if (flag) { var send; }", 0, 1},
		{"multiple stars with one empty origin", consume, star + "export * from './mid.mjs';", "", origin, 2, 2},
		{"mixed star outside scope", consume, star + "export const {other} = source;", "", origin, 0, 0},
		{"namespace forwarding outside scope", consume, "export * as send from './origin.mjs';", "", origin, 0, 0},
		{"bare package outside scope", consume, "export * from 'external';", "", origin, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.main)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"mid.mjs":    {Data: []byte(tc.mid)},
				"origin.mjs": {Data: []byte(tc.origin)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Path != "main.mjs" || calls[0].Kind != "call" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			if tc.targetLine > 0 {
				wantName := "send"
				if tc.name == "star then local alias" {
					wantName = "work"
				}
				wantTarget(t, calls[0], "origin.mjs", wantName, "function", tc.targetLine)
			} else if calls[0].Target != nil {
				t.Errorf("unexpected destination: %+v", calls[0].Target)
			}
			wildcards := index.References("*")
			if len(wildcards) != tc.stars {
				t.Fatalf("wanted %d wildcard occurrences, got %+v", tc.stars, wildcards)
			}
			for _, ref := range wildcards {
				if ref.Kind != "export" || ref.Target != nil {
					t.Errorf("unexpected wildcard occurrence: %+v", ref)
				}
			}
		})
	}
}
