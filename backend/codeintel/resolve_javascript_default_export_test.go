//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptDefaultFunctionExports(t *testing.T) {
	const caller = "import deliver from './module.mjs'; function run() { deliver(); }"
	const module = "\nexport default function send() {}\nfunction local() { send(); }"
	for _, tc := range []struct {
		name, caller, module     string
		importTarget, callTarget bool
	}{
		{"named default declaration", caller, module, true, true},
		{"shadowed alias", "import deliver from './module.mjs'; function run(deliver) { deliver(); }", module, true, false},
		{"competing unsupported import path", "import deliver from './module.mjs'; import {send as deliver} from 'external'; function run() { deliver(); }", module, true, false},
		{"competing hoisted variable", caller, module + " if (false) { var send; }", false, false},
		{"unrelated export list", caller, module + " export {local};", true, true},
		{"unrelated bare star export", caller, module + " export * from './other.mjs';", true, true},
		{"duplicate default declaration", caller, module + "\nexport default function another() {}", false, false},
		{"competing default export expression", caller, module + "\nexport default 7;", false, false},
		{"competing default export alias", caller, module + "\nexport {local as default};", false, false},
		{"default expression unsupported", caller, "\nconst send = () => {}; export default send;", false, false},
		{"anonymous default unsupported", caller, "\nexport default function () {}", false, false},
		{"attributed import", "import deliver from './module.mjs' with {type: 'json'}; function run() { deliver(); }", module, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.caller)},
				"module.mjs": {Data: []byte(tc.module)},
			})
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References("deliver")
			if len(refs) != 2 || refs[0].Kind != "import" || refs[1].Kind != "call" || refs[0].Path != "main.mjs" || refs[1].Caller != "run" {
				t.Fatalf("default import and call: %+v", refs)
			}
			for i, expected := range []bool{tc.importTarget, tc.callTarget} {
				if expected {
					wantTarget(t, refs[i], "module.mjs", "send", "function", 2)
				} else if refs[i].Target != nil {
					t.Fatalf("incorrect default destination: %+v", refs[i].Target)
				}
			}
			if tc.name == "named default declaration" {
				local := index.Calls("local")
				if len(local) != 1 || local[0].Name != "send" {
					t.Fatalf("local call: %+v", local)
				}
				wantTarget(t, local[0], "module.mjs", "send", "function", 2)
			}
		})
	}
}
