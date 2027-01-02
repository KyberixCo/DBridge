//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptSameFileFunctions(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		resolved     bool
	}{
		{"plain function", "function send() {}\nfunction run() { send(); }", true},
		{"named export", "export function send() {}\nfunction run() { send(); }", true},
		{"parameter shadow", "function send() {}\nfunction run(send) { send(); }", false},
		{"local binding", "function send() {}\nfunction run() { const send = () => {}; send(); }", false},
		{"escaped parameter", `function send() {} function run(\u0073end) { send(); }`, false},
		{"duplicate declaration", "function send() {} function send() {} function run() { send(); }", false},
		{"direct eval", `function send() {} function run() { eval("var send"); send(); }`, false},
		{"with scope", "function send() {} function run(obj) { with (obj) { send(); } }", false},
		{"no repository-wide fallback", "function run() { send(); }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"local.js": {Data: []byte(tc.source)},
				"other.js": {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References("send")
			if len(refs) != 1 || refs[0].Kind != "call" || refs[0].Caller != "run" {
				t.Fatalf("syntactic calls: %+v", refs)
			}
			if tc.resolved {
				wantTarget(t, refs[0], "local.js", "send", "function", 1)
			} else if refs[0].Target != nil {
				t.Fatalf("unexpected target: %+v", refs[0].Target)
			}
		})
	}
}
