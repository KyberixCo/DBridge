//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptImportUsedAsValue(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		resolves   bool
	}{
		{"argument", "x(send);", true},
		{"property value", "const o = {k: send};", true},
		{"assigned value", "el.on = send;", true},
		{"initializer", "const other = send;", true},
		{"array element", "const list = [send];", true},
		{"returned", "return send;", true},
		{"member read", "send.name;", true},
		{"compared", "if (x === send) {}", true},
		{"conditional", "x(y ? send : z);", true},
		{"JSX attribute", "return <div onClick={send}/>;", true},
		{"parameter shadows", "((send) => send())();", false},
		{"bare arrow parameter shadows", "(send => send())();", false},
		{"local const shadows", "{ const send = 1; }", false},
		{"initialized local shadows", "{ let send = x; }", false},
		{"array pattern writes", "[send] = x;", false},
		{"object pattern writes", "({k: send} = x);", false},
		{"nested object pattern writes", "({k: {j: send}} = x);", false},
		{"nested array pattern writes", "[[send]] = x;", false},
		{"object pattern in for-of writes", "for ({k: send} of x) {}", false},
		{"array pattern in for-of writes", "for ([send] of x) {}", false},
		{"destructured parameter shadows", "(({k: send}) => 0)(x);", false},
		{"array parameter shadows", "(([send]) => 0)(x);", false},
		{"destructured declaration shadows", "const {k: send} = x;", false},
		{"catch binding shadows", "try {} catch (send) {}", false},
		{"rest parameter shadows", "((...send) => 0)();", false},
		{"default parameter shadows", "((send = x) => 0)();", false},
		{"loop binding shadows", "for (const send of x) {}", false},
		{"assignment to the import", "send = x;", false},
		{"nested function shadows", "function send() {}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.jsx": {Data: []byte("import {send} from './lib.mjs';\nfunction run() { send(); " + tc.body + " }")},
				"lib.mjs":  {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, call := range index.Calls("run") {
				if call.Name != "send" {
					continue
				}
				found = true
				if tc.resolves {
					wantTarget(t, call, "lib.mjs", "send", "function", 1)
				} else if call.Target != nil {
					t.Fatalf("unexpected destination: %+v", call.Target)
				}
			}
			if !found {
				t.Fatal("call occurrence missing")
			}
		})
	}
}
