//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptCommonJSBindingAndExposure(t *testing.T) {
	const bind = "const api = require('../lib/sender.cjs');\n"
	const call = "function run() { api.flush(); }"
	const provider = "function send() {}\nexports.flush = send;\n"
	for _, tc := range []struct {
		name, caller, source string
		line                 int
	}{
		{"parent-relative async generator", "const api = require(/* local */ '../lib/sender.cjs');\n" + call, "\nasync function* send() { yield 1; }\nmodule.exports.flush = send;", 2},
		{"receiver destructuring shadow", bind + "function run({api}) { api.flush(); }", provider, 0},
		{"duplicate function binding", bind + call, provider + "function send() {}", 0},
		{"conditional property write", bind + call, provider + "if (flag) { exports.flush = fallback; }", 0},
		{"provider object escapes through shorthand", bind + call, provider + "const settings = {exports};\nsettings.exports.flush = fallback;", 0},
		{"consumer object escapes through shorthand", bind + "const settings = {api};\nsettings.api.flush = fallback;\n" + call, provider, 0},
		{"provider module escapes through shorthand", bind + call, provider + "const settings = {module};\nsettings.module.exports.flush = fallback;", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx, err := codeintel.Build(t.Context(), fstest.MapFS{
				"bin/main.cjs":   {Data: []byte(tc.caller)},
				"lib/sender.cjs": {Data: []byte(tc.source)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := idx.Calls("run")
			if len(calls) != 1 || calls[0].Name != "api.flush" || calls[0].Kind != "call" || calls[0].Path != "bin/main.cjs" {
				t.Fatalf("unexpected call occurrence: %+v", calls)
			}
			if tc.line == 0 {
				if calls[0].Target != nil {
					t.Errorf("expected unresolved call, got %+v", calls[0].Target)
				}
				return
			}
			wantTarget(t, calls[0], "lib/sender.cjs", "send", "function", tc.line)
		})
	}
}
