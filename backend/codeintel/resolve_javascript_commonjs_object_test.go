//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptCommonJSObjectExports(t *testing.T) {
	const bind = "const api = require('./entry.cjs'); function run() { api.send(); }"
	const destructure = "const {send: deliver} = require('./entry.cjs'); function run() { deliver(); }"
	const work = "function work() {}\n"
	for _, tc := range []struct {
		name, caller, provider, target string
		line, exportRefs               int
	}{
		{"shorthand property", bind, "function send() {}\nmodule.exports = {send};", "send", 1, 1},
		{"renamed property with literal sibling", bind, work + "module.exports = {send: work, version: 1};", "work", 1, 1},
		{"destructured caller and hoisted definition", destructure, "module.exports = {send: work};\nfunction work() {}", "work", 2, 1},
		{"duplicate outward property", bind, work + "function other() {}\nmodule.exports = {send: work, send: other};", "", 0, 2},
		{"plain nonfunction property", bind, work + "module.exports = {send: 0};", "", 0, 1},
		{"unsupported value alias still visible", bind, work + "const alias = work; module.exports = {send: alias};", "", 0, 1},
		{"computed property", bind, work + "module.exports = {[name]: work};", "", 0, 0},
		{"spread property", bind, work + "module.exports = {...other, send: work};", "", 0, 0},
		{"method definition is not a declared value", bind, work + "module.exports = {send() {}};", "", 0, 0},
		{"wrapper object escapes through field", bind, work + "module.exports = {send: work, original: exports};", "", 0, 0},
		{"wrapper object escapes through shorthand", bind, work + "module.exports = {send: work, module};", "", 0, 0},
		{"mixed direct property writes", bind, work + "module.exports = {send: work}; exports.send = work;", "", 0, 0},
		{"repeated object replacement", bind, work + "module.exports = {send: work}; module.exports = {send: work};", "", 0, 0},
		{"conditional replacement", bind, work + "if (flag) { module.exports = {send: work}; }", "", 0, 0},
		{"reassigning exports does not replace module exports", bind, work + "exports = {send: work};", "", 0, 0},
		{"prototype-setting field is unsupported", bind, work + "module.exports = {__proto__: other, send: work};", "", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.cjs":  {Data: []byte(tc.caller)},
				"entry.cjs": {Data: []byte(tc.provider)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Path != "main.cjs" || calls[0].Kind != "call" {
				t.Fatalf("wrong CommonJS call occurrence: %+v", calls)
			}
			check := func(ref codeintel.Reference) {
				t.Helper()
				if tc.line > 0 {
					wantTarget(t, ref, "entry.cjs", tc.target, "function", tc.line)
				} else if ref.Target != nil {
					t.Errorf("unsupported object property has target: %+v", ref.Target)
				}
			}
			check(calls[0])
			count := 0
			for _, ref := range index.References("send") {
				if ref.Path == "entry.cjs" && ref.Kind == "export" {
					count++
					check(ref)
				}
			}
			if count != tc.exportRefs {
				t.Fatalf("got %d export occurrences, want %d", count, tc.exportRefs)
			}
		})
	}
}
