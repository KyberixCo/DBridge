//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptStaticCommonJS(t *testing.T) {
	const bind = "const api = require('./entry.cjs');\n"
	const call = "function run() { api.send(); }"
	const source = "function work() {}\nexports.send = work;"
	for _, tc := range []struct {
		name, mainPath, caller, provider string
		line                             int
		checkExport                      bool
	}{
		{"direct named export", "main.cjs", bind + call, source, 1, true},
		{"module exports and hoisted function", "main.cjs", bind + call, "module.exports.send = work;\nfunction work() {}", 2, true},
		{"receiver shadowed", "main.cjs", bind + "function run(api) { api.send(); }", source, 0, false},
		{"require shadowed", "main.cjs", "function require(name) {}\n" + bind + call, source, 0, false},
		{"require reassigned", "main.cjs", "require = custom;\n" + bind + call, source, 0, false},
		{"require escaped to another call", "main.cjs", "initialize(require);\n" + bind + call, source, 0, false},
		{"receiver not a const", "main.cjs", "let api = require('./entry.cjs');\n" + call, source, 0, false},
		{"dynamic require argument", "main.cjs", "const api = require(filename);\n" + call, source, 0, false},
		{"extensionless require is unsupported", "main.cjs", "const api = require('./entry');\n" + call, source, 0, false},
		{"plain JavaScript caller outside scope", "main.js", bind + call, source, 0, false},
		{"explicit duplicate outward export", "main.cjs", bind + call, source + "\nmodule.exports.send = 42;", 0, false},
		{"root export object replaced", "main.cjs", bind + call, source + "\nmodule.exports = {};", 0, false},
		{"export object escapes", "main.cjs", bind + call, source + "\nconfigure(exports);", 0, false},
		{"export object forwarded as a value", "main.cjs", bind + call, source + "\nexports.alias = exports;", 0, false},
		{"module object forwarded as a value", "main.cjs", bind + call, source + "\nexports.alias = module;", 0, false},
		{"export object via wrapper receiver", "main.cjs", bind + call, source + "\nthis.send = null;", 0, false},
		{"local function reassigned", "main.cjs", bind + call, "function work() {}\nwork = another;\nexports.send = work;", 0, false},
		{"conditional outward write", "main.cjs", bind + call, source + "\nif (flag) { exports.send = another; }", 0, false},
		{"consumer redeclares a wrapper binding", "main.cjs", "const module = require('./entry.cjs'); function run() { module.send(); }", source, 0, false},
		{"prototype setter is not a named export", "main.cjs", bind + "function run() { api.__proto__(); }", "function work() {}\nexports.__proto__ = work;", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				tc.mainPath: {Data: []byte(tc.caller)},
				"entry.cjs": {Data: []byte(tc.provider)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			wantCallee := "api.send"
			switch tc.name {
			case "consumer redeclares a wrapper binding":
				wantCallee = "module.send"
			case "prototype setter is not a named export":
				wantCallee = "api.__proto__"
			}
			if len(calls) != 1 || calls[0].Name != wantCallee || calls[0].Kind != "call" || calls[0].Path != tc.mainPath {
				t.Fatalf("unexpected call occurrence: %+v", calls)
			}
			if tc.line > 0 {
				wantTarget(t, calls[0], "entry.cjs", "work", "function", tc.line)
			} else if calls[0].Target != nil {
				t.Errorf("unexpected CommonJS destination: %+v", calls[0].Target)
			}
			if tc.checkExport {
				refs := index.References("send")
				if len(refs) != 1 || refs[0].Kind != "export" || refs[0].Path != "entry.cjs" {
					t.Fatalf("wrong named export occurrence: %+v", refs)
				}
				wantTarget(t, refs[0], "entry.cjs", "work", "function", tc.line)
			}
		})
	}
}
