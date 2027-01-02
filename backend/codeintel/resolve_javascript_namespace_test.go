//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptNamespaceCalls(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		resolved     bool
	}{
		{"relative namespace import", "import * as api from './module.mjs'; function run() { api.send(); }", true},
		{"shadowing parameter", "import * as api from './module.mjs'; function run(api) { api.send(); }", false},
		{"escaped shadowing parameter", `import * as api from './module.mjs'; function run(a\u0070i) { api.send(); }`, false},
		{"ambiguous import binding", "import * as api from './module.mjs'; import {other as api} from './other.mjs'; function run() { api.send(); }", false},
		{"unsupported import attribute", "import * as api from './module.mjs' with {type: 'json'}; function run() { api.send(); }", false},
		{"package import", "import * as api from 'module.mjs'; function run() { api.send(); }", false},
		{"namespace reassignment", "import * as api from './module.mjs'; function run() { api = other; api.send(); }", false},
		{"value is not a named function export", "import * as api from './other.mjs'; function run() { api.send(); }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.source)},
				"module.mjs": {Data: []byte("\nexport function send() {}")},
				"other.mjs":  {Data: []byte("export const send = 'not a function'; export function other() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, refs := range [][]codeintel.Reference{index.Calls("run"), index.References("api.send")} {
				if len(refs) != 1 || refs[0].Name != "api.send" || refs[0].Path != "main.mjs" || refs[0].Caller != "run" {
					t.Fatalf("namespace call: %+v", refs)
				}
				if tc.resolved {
					wantTarget(t, refs[0], "module.mjs", "send", "function", 2)
				} else if refs[0].Target != nil {
					t.Fatalf("incorrect namespace target: %+v", refs[0].Target)
				}
			}
		})
	}
}

func TestJavaScriptNamespaceReadDoesNotInvalidateDirectCall(t *testing.T) {
	for _, tc := range []struct {
		name, other string
		calls       int
	}{
		{"computed", "api['send']();", 1},
		{"optional receiver", "api?.send();", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte("import * as api from './module.mjs';\nfunction run() {\n api.send();\n " + tc.other + "\n}")},
				"module.mjs": {Data: []byte("\nexport function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != tc.calls || calls[0].Line != 3 || calls[0].Name != "api.send" {
				t.Fatalf("calls: %+v", calls)
			}
			wantTarget(t, calls[0], "module.mjs", "send", "function", 2)
			for _, call := range calls[1:] {
				if call.Target != nil {
					t.Fatalf("unexpected optional or computed destination: %+v", call.Target)
				}
			}
		})
	}
}
