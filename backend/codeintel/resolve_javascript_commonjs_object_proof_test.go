//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptCommonJSObjectExportProof(t *testing.T) {
	const member = "const api = require('../lib/entry.cjs');\nfunction run() { api.send(); }"
	const destructure = "const {send: publish} = require('../lib/entry.cjs');\nfunction run() { publish(); }"
	const work = "function work() {}\n"
	for _, tc := range []struct {
		name, consumer, provider, target string
		line, column, exports            int
	}{
		{"relative member and commented named field", member, "async function* transmit() {}\nconst version = 2;\nmodule.exports = {\n  version,\n  /* outward */ send: /* source */ transmit,\n};", "transmit", 1, 17, 1},
		{"relative renamed capture of shorthand", destructure, "module.exports = {\n  send,\n  enabled: true,\n};\nfunction send() {}", "send", 5, 3, 1},
		{"duplicate shorthand and nonfunction", destructure, "function send() {}\nmodule.exports = {send, send: null};", "", 0, 0, 2},
		{"dynamic sibling invalidates proof", destructure, work + "module.exports = {version: Date.now(), send: work};", "", 0, 0, 0},
		{"quoted key is unmodeled", member, work + "module.exports = {'send': work};", "", 0, 0, 0},
		{"method sibling invalidates proof", member, work + "module.exports = {describe() {}, send: work};", "", 0, 0, 0},
		{"exposed wrapper can replace object", destructure, work + "module.exports = {send: work};\nconst wrapper = {module};\nwrapper.module.exports = {send: () => {}};", "", 0, 0, 0},
		{"nested destructure exposes wrapper", member, work + "module.exports = {send: work};\nconst {module: receiver} = {module};\nreceiver.exports.send = () => {};", "", 0, 0, 0},
		{"mutable declaration binding", member, work + "work = () => {};\nmodule.exports = {send: work};", "", 0, 0, 1},
		{"module parameter reassigned with var", destructure, work + "var module = {};\nmodule.exports = {send: work};", "", 0, 0, 0},
		{"mixed writes before object", member, work + "module.exports.other = work;\nmodule.exports = {send: work};", "", 0, 0, 0},
		{"mixed computed write after object", member, work + "module.exports = {send: work};\nmodule.exports['send'] = 0;", "", 0, 0, 0},
		{"old member write", member, work + "module.exports.send = work;", "work", 1, 16, 1},
		{"old member write and capture", destructure, work + "exports.send = work;", "work", 1, 9, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx, err := codeintel.Build(t.Context(), fstest.MapFS{
				"app/main.cjs":  {Data: []byte(tc.consumer)},
				"lib/entry.cjs": {Data: []byte(tc.provider)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := idx.Calls("run")
			callName := "api.send"
			if tc.consumer == destructure {
				callName = "publish"
			}
			if len(calls) != 1 || calls[0].Path != "app/main.cjs" || calls[0].Line != 2 || calls[0].Column != 18 ||
				calls[0].Name != callName || calls[0].Kind != "call" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			check := func(ref codeintel.Reference) {
				t.Helper()
				if tc.line > 0 {
					wantTarget(t, ref, "lib/entry.cjs", tc.target, "function", tc.line)
				} else if ref.Target != nil {
					t.Errorf("unproven reference resolved: %+v", ref.Target)
				}
			}
			check(calls[0])
			count := 0
			for _, ref := range idx.References("send") {
				if ref.Path == "lib/entry.cjs" && ref.Kind == "export" {
					count++
					if tc.column != 0 && ref.Column != tc.column {
						t.Errorf("reference column: got %d, want %d", ref.Column, tc.column)
					}
					check(ref)
				}
			}
			if count != tc.exports {
				t.Errorf("export occurrence count: got %d, want %d", count, tc.exports)
			}
		})
	}
}
