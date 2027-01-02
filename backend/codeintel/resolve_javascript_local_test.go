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

func TestResolveJavaScriptSameFileConstFunctions(t *testing.T) {
	for _, tc := range []struct {
		name, source, path string
		resolved           bool
	}{
		{"arrow function", "const spare = 0, send = () => {}; function run() { send(); }", "local.js", true},
		{"named function expression", "const send = function inner() {}; function run() { send(); }", "local.mjs", true},
		{"parenthesized arrow", "const send = (() => {}); function run() { send(); }", "local.js", true},
		{"nested parentheses and comments", "const send = (/* before */ (function inner() {}) /* after */); function run() { send(); }", "local.mjs", true},
		{"parameter shadow", "const send = () => {}; function run(send) { send(); }", "local.js", false},
		{"destructured shadow", "const send = () => {}; function run({send}) { send(); }", "local.js", false},
		{"escaped shadow", `const send = () => {}; function run(\u0073end) { send(); }`, "local.js", false},
		{"eval", `const send = () => {}; function run() { eval("var send"); send(); }`, "local.js", false},
		{"mutable binding", "let send = () => {}; function run() { send(); }", "local.js", false},
		{"parenthesized mutable binding", "let send = (() => {}); function run() { send(); }", "local.js", false},
		{"sequence is not just grouping", "const send = (0, () => {}); function run() { send(); }", "local.js", false},
		{"conditional is not just grouping", "const send = (flag ? () => 1 : () => 2); function run() { send(); }", "local.js", false},
		{"nonfunction initializer", "const send = make(); function run() { send(); }", "local.js", false},
		{"nested const", "function run() { const send = () => {}; send(); }", "local.js", false},
		{"commonjs extension", "const send = () => {}; function run() { send(); }", "local.cjs", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				tc.path:     {Data: []byte(tc.source)},
				"remote.js": {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References("send")
			if len(refs) != 1 || refs[0].Kind != "call" || refs[0].Caller != "run" || refs[0].Path != tc.path {
				t.Fatalf("syntactic calls: %+v", refs)
			}
			if tc.resolved {
				wantTarget(t, refs[0], tc.path, "send", "function", 1)
			} else if refs[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", refs[0].Target)
			}
		})
	}
}

func TestJavaScriptLocalConstScopeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		wantLine     int
	}{
		{"property and method names aren't local bindings", "const send = async () => {};\nconst obj = {send() { return send(); }};", 1},
		{"second declarator after comment", "const a = () => 0, /* next */\n send = function* () {};\nfunction run() { send(); }", 2},
		{"for of binding shadows", "const send = () => {};\nfunction run(list) { for (const send of list) { send(); } }", 0},
		{"renamed destructuring catch binding", "const send = () => {};\nfunction run() { try {} catch ({callback: send}) { send(); } }", 0},
		{"var hoists ahead of explicit declaration", "const send = () => {};\nfunction run() { send(); var send = console.log; }", 0},
		{"nested named class expression", "const send = () => {};\nconst inner = class send { constructor() { send(); } };", 0},
		{"earlier default parameter is shadowed", "const send = () => {};\nfunction run(send = () => {}, arg = send()) {}", 0},
		{"possible competition from import spelling", "import { send as other } from './other.mjs';\nconst send = () => {};\nfunction run() { send(); }", 0},
		{"previous named default remains local", "export default function send() {}\nfunction run() { send(); }", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":  {Data: []byte(tc.source)},
				"other.mjs": {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			var calls []codeintel.Reference
			for _, ref := range index.References("send") {
				if ref.Path == "main.mjs" && ref.Kind == "call" {
					calls = append(calls, ref)
				}
			}
			if len(calls) != 1 {
				t.Fatalf("wanted one local call, got %+v", calls)
			}
			if tc.wantLine == 0 {
				if calls[0].Target != nil {
					t.Fatalf("unexpected target %+v", calls[0].Target)
				}
				return
			}
			wantTarget(t, calls[0], "main.mjs", "send", "function", tc.wantLine)
		})
	}
}
