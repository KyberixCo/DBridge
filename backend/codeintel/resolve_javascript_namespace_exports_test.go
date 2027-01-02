//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptNamespaceReexports(t *testing.T) {
	const bind = "import {service as api} from './entry.mjs'; "
	const stmt = "export * as service from './origin.mjs';"
	const origin = "export default function start() {}\nexport function send() {}"
	for _, tc := range []struct {
		name, caller, entry, source, target string
		line, exportRefs                    int
	}{
		{"aliased namespace import", bind + "function run() { api.send(); }", stmt, origin, "send", 2, 1},
		{"same-spelling namespace import", "import {service} from './entry.mjs'; function run() { service.send(); }", stmt, origin, "send", 2, 1},
		{"default is a namespace member", bind + "function run() { api.default(); }", stmt, origin, "start", 1, 1},
		{"disjoint namespace preserves explicit default", bind + "function run() { api.default(); }", stmt, origin + " export * as utils from './other.mjs';", "start", 1, 1},
		{"named member through a bare star", bind + "function run() { api.send(); }", "export * as service from './star.mjs';", origin, "send", 2, 1},
		{"bare star cannot supply default", bind + "function run() { api.default(); }", "export * as service from './star.mjs';", origin, "", 0, 1},
		{"other imported source spelling is not a binding", "import {api as elsewhere} from './other.mjs'; " + bind + "function run() { api.send(); }", stmt, origin, "send", 2, 1},
		{"parameter shadows the namespace", bind + "function run(api) { api.send(); }", stmt, origin, "", 0, 1},
		{"unindexed competing alias", "import {x as api} from 'outside'; " + bind + "function run() { api.send(); }", stmt, origin, "", 0, 1},
		{"attributed consumer", "import {service as api} from './entry.mjs' with {type:'json'}; function run() { api.send(); }", stmt, origin, "", 0, 1},
		{"ordinary function does not supply members", bind + "function run() { api.send(); }", "export function service() {}", origin, "", 0, 0},
		{"origin has ambiguous named export", bind + "function run() { api.send(); }", stmt, "export function send() {} if (ok) { var send; }", "", 0, 1},
		{"mixed namespace with direct function", bind + "function run() { api.send(); }", stmt + "export function unrelated() {}", origin, "send", 2, 1},
		{"mixed namespace with named forwarding", bind + "function run() { api.send(); }", stmt + "export {send as relay} from './origin.mjs';", origin, "send", 2, 1},
		{"namespace masks wildcard function", bind + "function run() { api.send(); }", stmt + "export * from './other.mjs';", origin, "send", 2, 1},
		{"duplicate namespace is ambiguous", bind + "function run() { api.send(); }", stmt + stmt, origin, "", 0, 2},
		{"namespace collides with a direct export", bind + "function run() { api.send(); }", stmt + "export function service() {}", origin, "", 0, 1},
		{"namespace collides with an explicit alias", bind + "function run() { api.send(); }", stmt + "export {send as service} from './origin.mjs';", origin, "", 0, 2},
		{"missing origin stays unresolved", bind + "function run() { api.send(); }", "export * as service from './missing.mjs';", origin, "", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.caller)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"origin.mjs": {Data: []byte(tc.source)},
				"other.mjs":  {Data: []byte("export function api() {} export function service() {}")},
				"star.mjs":   {Data: []byte("export * from './origin.mjs';")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("unexpected call occurrence: %+v", calls)
			}
			if tc.line > 0 {
				wantTarget(t, calls[0], "origin.mjs", tc.target, "function", tc.line)
			} else if calls[0].Target != nil {
				t.Errorf("unexpected call destination: %+v", calls[0].Target)
			}
			exports := 0
			for _, ref := range index.References("service") {
				if ref.Path == "entry.mjs" && ref.Kind == "export" {
					exports++
					if ref.Target != nil {
						t.Errorf("namespace occurrence is not a function target: %+v", ref.Target)
					}
				}
			}
			if exports != tc.exportRefs {
				t.Fatalf("got %d namespace export occurrences, want %d", exports, tc.exportRefs)
			}
		})
	}
}
