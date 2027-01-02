//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptDestructuredCommonJS(t *testing.T) {
	const bind = "const {send: deliver} = require('./entry.cjs');\n"
	const invoke = "function run() { deliver(); }"
	const entry = "function work() {}\nexports.send = work;"
	for _, tc := range []struct {
		name, caller, provider, callee string
		resolved                       bool
	}{
		{"shorthand property", "const {send} = require('./entry.cjs'); function run() { send(); }", entry, "send", true},
		{"renamed property", bind + invoke, entry, "deliver", true},
		{"another static destructuring is safe", bind + "const {send: other} = require('./entry.cjs'); " + invoke, entry, "deliver", true},
		{"unused module receiver is safe", "const full = require('./entry.cjs'); " + bind + invoke, entry, "deliver", true},
		{"mixed plain and renamed properties", "const {halt, send: deliver} = require('./entry.cjs'); " + invoke, entry, "deliver", true},
		{"parameter shadow", bind + "function run(deliver) { deliver(); }", entry, "deliver", false},
		{"reassigned binding", bind + "deliver = replacement; " + invoke, entry, "deliver", false},
		{"shadowed require", "function require(name) {} " + bind + invoke, entry, "deliver", false},
		{"default initializer", "const {send: deliver = fallback} = require('./entry.cjs'); " + invoke, entry, "deliver", false},
		{"rest binding", "const {send: deliver, ...rest} = require('./entry.cjs'); " + invoke, entry, "deliver", false},
		{"nested binding", "const {group: {send: deliver}} = require('./entry.cjs'); " + invoke, entry, "deliver", false},
		{"computed property", "const {[key]: deliver} = require('./entry.cjs'); " + invoke, entry, "deliver", false},
		{"mutable declaration", "let {send: deliver} = require('./entry.cjs'); " + invoke, entry, "deliver", false},
		{"dynamic path", "const {send: deliver} = require(filename); " + invoke, entry, "deliver", false},
		{"non-relative module", "const {send: deliver} = require('entry.cjs'); " + invoke, entry, "deliver", false},
		{"optional call", bind + "function run() { deliver?.(); }", entry, "deliver", false},
		{"captured function is not a namespace", bind + "function run() { deliver.send(); }", entry, "deliver.send", false},
		{"same module changed through another receiver", "const full = require('./entry.cjs'); full.send = fallback; " + bind + invoke, entry, "deliver", false},
		{"same module changed through a raw require", "require('./entry.cjs').send = fallback; " + bind + invoke, entry, "deliver", false},
		{"ambiguous outward assignment", bind + invoke, entry + "\nexports.send = 0;", "deliver", false},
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
			if len(calls) != 1 || calls[0].Name != tc.callee || calls[0].Kind != "call" || calls[0].Path != "main.cjs" {
				t.Fatalf("wrong CommonJS call: %+v", calls)
			}
			if tc.resolved {
				wantTarget(t, calls[0], "entry.cjs", "work", "function", 1)
			} else if calls[0].Target != nil {
				t.Errorf("unsupported destructured call has target: %+v", calls[0].Target)
			}
		})
	}
}
