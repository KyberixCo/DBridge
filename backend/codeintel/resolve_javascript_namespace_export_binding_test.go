//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptNamespaceReexportBindingProof(t *testing.T) {
	const bind = "import { tools as ops } from './api/facade.mjs';\n"
	const forward = "export /* facade */ * as tools from '../impl.mjs';"
	const leaf = "const push = async () => {};\nexport { push as dispatch };"
	const invoke = "function run() { ops.dispatch(); }"
	for _, tc := range []struct {
		name, main, facade, origin string
		callLine, exportCol        int
		wantTarget                 bool
	}{
		{"relative commented facade to local export alias", bind + invoke, forward, leaf, 2, 26, true},
		{"computed and optional sibling calls stay targetless", bind + "function run() {\n ops['dispatch']();\n ops?.dispatch();\n ops.dispatch?.();\n ops.dispatch();\n}", forward, leaf, 6, 26, true},
		{"optional computed sibling stays targetless", bind + "function run() {\n ops?.['dispatch']();\n ops.dispatch();\n}", forward, leaf, 4, 26, true},
		{"renamed destructuring catch shadows receiver", bind + "function run() { try {} catch ({binding: ops}) { ops.dispatch(); } }", forward, leaf, 2, 0, false},
		{"class name shadows receiver", bind + "function run() { class ops { static dispatch(){} } ops.dispatch(); }", forward, leaf, 2, 0, false},
		{"escaped lexical shadow shadows receiver", bind + `function run() { let o\u0070s; ops.dispatch(); }`, forward, leaf, 2, 0, false},
		{"default import collision shadows receiver", bind + "import ops from 'unindexed';\n" + invoke, forward, leaf, 3, 0, false},
		{"attributed export stays unresolved", bind + invoke, "export * as tools from '../impl.mjs' with {type:'json'};", leaf, 2, 0, false},
		{"multiple namespace exports stay unresolved", bind + invoke, forward + " export * as different from '../impl.mjs';", leaf, 2, 0, false},
		{"nested namespace origin stays unresolved", bind + "function run() { ops.deep.dispatch(); }", forward, "export * as deep from './leaf.mjs';", 0, 0, false},
		{"invalid leaf is not a declaration target", bind + invoke, forward, "export { missing as dispatch };", 2, 0, false},
		{"ordinary namespace imports remain unchanged", "import * as ops from './impl.mjs';\n" + invoke, "export {};", leaf, 2, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":       {Data: []byte(tc.main)},
				"api/facade.mjs": {Data: []byte(tc.facade)},
				"impl.mjs":       {Data: []byte(tc.origin)},
				"leaf.mjs":       {Data: []byte(leaf)},
			})
			if err != nil {
				t.Fatal(err)
			}

			calls := idx.Calls("run")
			if tc.callLine > 0 && len(calls) == 0 {
				t.Error("no call occurrences for run")
			}
			direct := 0
			for _, call := range calls {
				if call.Line != tc.callLine {
					if call.Target != nil {
						t.Errorf("unsupported call resolved: %+v -> %+v", call, *call.Target)
					}
					continue
				}
				direct++
				if tc.wantTarget {
					wantTarget(t, call, "impl.mjs", "push", "function", 1)
				} else if call.Target != nil {
					t.Errorf("unproven call resolved: %+v -> %+v", call, *call.Target)
				}
			}
			if tc.callLine > 0 && direct != 1 {
				t.Errorf("got %d call occurrences on line %d, want 1: %+v", direct, tc.callLine, calls)
			}
			if tc.exportCol > 0 {
				hits := 0
				for _, ref := range idx.References("tools") {
					if ref.Path != "api/facade.mjs" || ref.Kind != "export" {
						continue
					}
					hits++
					if ref.Line != 1 || ref.Column != tc.exportCol || ref.Target != nil {
						t.Errorf("unexpected namespace occurrence: %+v", ref)
					}
				}
				if hits != 1 {
					t.Errorf("got %d namespace export occurrences, want 1", hits)
				}
			}
			if symbols := idx.Symbols("tools"); len(symbols) != 0 {
				t.Errorf("fabricated namespace declaration: %+v", symbols)
			}
		})
	}
}
