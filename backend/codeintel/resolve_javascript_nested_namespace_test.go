//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptNestedNamespace(t *testing.T) {
	const named = "import {api as tools} from './entry.mjs'; "
	const star = "import * as tools from './entry.mjs'; "
	const facade = "export * as api from './middle.mjs';"
	const middle = "export * as io from './leaf.mjs';"
	for _, tc := range []struct {
		name, bind, call, entry, middle string
		resolved                        bool
	}{
		{"named namespace chain", named, "tools.io.send()", facade, middle, true},
		{"namespace import chain", star, "tools.api.io.send()", facade, middle, true},
		{"explicit namespace through a pure wildcard", named, "tools.io.send()", "export * from './facade.mjs';", middle, true},
		{"reject optional intermediate", named, "tools?.io.send()", facade, middle, false},
		{"reject nonnamespace intermediate", named, "tools.io.send()", facade, "export const io = {send() {}};", false},
		{"reject unresolved intermediate", named, "tools.io.send()", facade, "export * as io from './missing.mjs';", false},
		{"reject shadowed namespace", named, "tools.io.send()", facade, middle, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			main := tc.bind + "function run() { " + tc.call + "; }"
			if tc.name == "reject shadowed namespace" {
				main = tc.bind + "function run(tools) { " + tc.call + "; }"
			}
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(main)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"facade.mjs": {Data: []byte(facade)},
				"middle.mjs": {Data: []byte(tc.middle)},
				"leaf.mjs":   {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			if tc.resolved {
				wantTarget(t, calls[0], "leaf.mjs", "send", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", calls[0].Target)
			}
		})
	}
}
