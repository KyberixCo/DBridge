//go:build gotreesitter_no_copyleft

package mcp

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

const codeCallTargetRequest = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_calls","arguments":{"name":"run"}}}` + "\n"

func TestCodeTargetsThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.js":   "import {send as deliver} from './module.js';\nfunction run() { deliver(); unknown(); }\n",
		"module.js": "export function send() {}\n",
	})
	if len(matches) != 2 {
		t.Fatalf("invalid JavaScript matches: %s", payload)
	}
	first, second := matches[0], matches[1]
	if first.Name != "deliver" || first.Target == nil || first.Target.Path != "module.js" ||
		first.Target.Name != "send" || first.Target.Line != 1 || second.Name != "unknown" ||
		second.Target != nil || strings.Contains(payload, root) {
		t.Fatalf("incorrect target metadata: %s", payload)
	}
}

func TestJavaConstructorTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"Runner.java": "package app; import lib.Widget; class Runner { void run() { new Widget(); new Missing(); } }",
		"Widget.java": "package lib;\npublic class Widget {\n public Widget() {}\n}",
	})
	if len(matches) != 2 || matches[0].Name != "Widget" || matches[1].Name != "Missing" ||
		matches[1].Target != nil || strings.Contains(payload, root) {
		t.Fatalf("invalid Java matches: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "Widget" || got.Kind != "constructor" || got.Language != "java" || got.Line != 3 || got.Path != "Widget.java" {
		t.Fatalf("incorrect Java target metadata: %s", payload)
	}
}

func TestJavaTypeReferenceTargetThroughStdio(t *testing.T) {
	const request = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"Shape"}}}` + "\n"
	matches, payload, root := codeTargetMatchesThroughStdio(t, request, map[string]string{
		"Runner.java": "package app; import lib.Shape; class Runner { Shape field; }",
		"Shape.java":  "package lib;\npublic interface Shape {}",
	})
	if len(matches) != 1 || matches[0].Name != "Shape" || matches[0].Kind != "type" ||
		matches[0].Path != "Runner.java" || strings.Contains(payload, root) {
		t.Fatalf("invalid Java type reference: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "Shape" || got.Kind != "interface" || got.Language != "java" || got.Line != 2 || got.Path != "Shape.java" {
		t.Fatalf("incorrect Java type destination: %s", payload)
	}
}

func TestJavaFieldReferenceTargetThroughStdio(t *testing.T) {
	const request = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"this.count"}}}` + "\n"
	matches, payload, root := codeTargetMatchesThroughStdio(t, request, map[string]string{
		"Runner.java": "class Runner {\n private int count;\n int get() { return this.count; }\n}",
	})
	if len(matches) != 1 || matches[0].Name != "this.count" || matches[0].Kind != "field" ||
		matches[0].Path != "Runner.java" || matches[0].Line != 3 || strings.Contains(payload, root) {
		t.Fatalf("invalid Java field reference: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "count" || got.Kind != "variable" || got.Language != "java" || got.Line != 2 || got.Path != "Runner.java" {
		t.Fatalf("incorrect Java field destination: %s", payload)
	}
}

func TestJavaInstanceMethodTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"Runner.java": "class Runner {\n public void work() {}\n void run() { this.work(); work(); }\n}",
	})
	if len(matches) != 2 || matches[0].Name != "this.work" || matches[0].Kind != "call" ||
		matches[1].Name != "work" || matches[1].Target != nil || strings.Contains(payload, root) {
		t.Fatalf("invalid Java method calls: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "work" || got.Kind != "method" || got.Language != "java" || got.Line != 2 || got.Path != "Runner.java" {
		t.Fatalf("incorrect Java method destination: %s", payload)
	}
}

func TestJavaNavigationThroughStdioRefresh(t *testing.T) {
	const symbols = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_symbols","arguments":{"name":"Widget"}}}` + "\n"
	const references = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"Widget"}}}` + "\n"
	const widget = "package lib;\npublic class Widget {\n public Widget() {}\n}"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"Runner.java": "package app; import lib.Widget; class Runner { void run() { new Widget(); this.work(); } public void work() {} }",
		"Viewer.java": "package app; import lib.Widget; class Viewer { Widget field; }",
		"Widget.java": widget,
	})
	read := func(t *testing.T, request string) []codeintel.Reference {
		t.Helper()
		matches, payload := readCodeTargetMatches(t, server, request)
		if strings.Contains(payload, root) {
			t.Fatalf("server returned absolute root: %s", payload)
		}
		return matches
	}
	for _, step := range []struct {
		name, source string
		classLine    int
	}{
		{"initial declarations", widget, 2},
		{"moved declarations", "\n" + widget, 3},
		{"deleted declarations", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			path := filepath.Join(root, "Widget.java")
			if step.classLine == 0 {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			declarations := read(t, symbols)
			if step.classLine == 0 {
				if len(declarations) != 0 {
					t.Fatalf("stale declarations: %+v", declarations)
				}
			} else if len(declarations) != 2 || declarations[0].Kind != "class" ||
				declarations[0].Path != "Widget.java" || declarations[0].Line != step.classLine ||
				declarations[1].Kind != "constructor" || declarations[1].Line != step.classLine+1 {
				t.Fatalf("wrong Java declarations: %+v", declarations)
			}
			refs := read(t, references)
			if len(refs) != 2 || refs[0].Kind != "call" || refs[0].Path != "Runner.java" ||
				refs[1].Kind != "type" || refs[1].Path != "Viewer.java" {
				t.Fatalf("wrong Java references: %+v", refs)
			}
			calls := read(t, codeCallTargetRequest)
			if len(calls) != 2 || calls[0].Name != "Widget" || calls[1].Name != "this.work" ||
				calls[1].Target == nil || calls[1].Target.Kind != "method" || calls[1].Target.Path != "Runner.java" {
				t.Fatalf("wrong Java calls: %+v", calls)
			}
			for _, check := range []struct {
				ref  codeintel.Reference
				kind string
				line int
			}{
				{refs[0], "constructor", step.classLine + 1},
				{refs[1], "class", step.classLine},
				{calls[0], "constructor", step.classLine + 1},
			} {
				target := check.ref.Target
				if step.classLine == 0 {
					if target != nil {
						t.Fatalf("stale Java destination: %+v", target)
					}
				} else if target == nil || target.Kind != check.kind || target.Name != "Widget" ||
					target.Language != "java" || target.Path != "Widget.java" || target.Line != check.line {
					t.Fatalf("wrong Java destination for %+v: %+v", check.ref, target)
				}
			}
		})
	}
}

func TestJavaScriptNamespaceTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.mjs": "import * as api from './io.mjs'; function run() { api.send(); api.missing(); }",
		"io.mjs":   "export function send() {}",
	})
	if len(matches) != 2 || matches[0].Name != "api.send" || matches[0].Kind != "call" ||
		matches[1].Name != "api.missing" || matches[1].Target != nil || strings.Contains(payload, root) {
		t.Fatalf("invalid JavaScript namespace calls: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "send" || got.Kind != "function" || got.Language != "javascript" || got.Path != "io.mjs" {
		t.Fatalf("incorrect JavaScript namespace destination: %s", payload)
	}
}

func TestJavaScriptConstExportTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.mjs": "import {send as deliver} from './io.mjs'; function run() { deliver(); }",
		"io.mjs":   "\nexport const send = () => {};",
	})
	if len(matches) != 1 || matches[0].Name != "deliver" || matches[0].Kind != "call" || strings.Contains(payload, root) {
		t.Fatalf("invalid JavaScript call: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "send" || got.Kind != "function" || got.Language != "javascript" || got.Path != "io.mjs" || got.Line != 2 {
		t.Fatalf("incorrect JavaScript export target: %s", payload)
	}
}

func TestJavaScriptDefaultExportTargetThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.mjs": "import deliver, * as api from './io.mjs'; function run() { deliver(); api.default(); }",
		"io.mjs":   "\nexport default function send() {}",
	})
	if len(matches) != 2 || matches[0].Name != "deliver" || matches[1].Name != "api.default" || strings.Contains(payload, root) {
		t.Fatalf("invalid JavaScript default calls: %s", payload)
	}
	for _, match := range matches {
		got := match.Target
		if match.Kind != "call" || got == nil || got.Name != "send" || got.Kind != "function" ||
			got.Language != "javascript" || got.Path != "io.mjs" || got.Line != 2 {
			t.Fatalf("incorrect JavaScript default destination: %s", payload)
		}
	}
}

func TestJavaScriptGroupedFunctionTargetsThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.mjs": "import {send as deliver} from './io.mjs';\n" +
			"const helper = (() => {});\nconst run = ((() => { helper(); deliver(); }));",
		"io.mjs": "export const send = (/* grouped */ function () {});",
	})
	if len(matches) != 2 || strings.Contains(payload, root) {
		t.Fatalf("invalid JavaScript call results: %s", payload)
	}
	for i, want := range []struct {
		call, name, path string
		line             int
	}{
		{"helper", "helper", "main.mjs", 2},
		{"deliver", "send", "io.mjs", 1},
	} {
		match := matches[i]
		got := match.Target
		if match.Name != want.call || match.Kind != "call" || match.Caller != "run" ||
			got == nil || got.Name != want.name || got.Kind != "function" ||
			got.Language != "javascript" || got.Path != want.path || got.Line != want.line {
			t.Fatalf("incorrect JavaScript destination for %s: %s", want.call, payload)
		}
	}
}

func codeTargetMatchesThroughStdio(t *testing.T, request string, sources map[string]string) ([]codeintel.Reference, string, string) {
	t.Helper()
	server, root := newCodeTargetTestServer(t, sources)
	matches, payload := readCodeTargetMatches(t, server, request)
	return matches, payload, root
}

func newCodeTargetTestServer(t *testing.T, sources map[string]string) (*MCPServer, string) {
	t.Helper()
	root := t.TempDir()
	codeTestGit(t, root, "init", "-q", "--template=")
	for name, body := range sources {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	server := NewMCPServer(nil, nil, nil)
	t.Cleanup(server.CloseCodeRepository)
	if err := server.ConfigureCodeRepository(root); err != nil {
		t.Fatal(err)
	}
	return server, root
}

func readCodeTargetMatches(t *testing.T, server *MCPServer, request string) ([]codeintel.Reference, string) {
	t.Helper()
	var output bytes.Buffer
	if err := server.runStdio(t.Context(), io.NopCloser(strings.NewReader(request)), &output); err != nil {
		t.Fatal(err)
	}
	var response codeToolReply
	if err := json.Unmarshal(output.Bytes(), &response); err != nil || response.failed() || len(response.Result.Content) != 1 {
		t.Fatalf("invalid response: %s", output.String())
	}
	var payload struct{ Matches []codeintel.Reference }
	if err := json.Unmarshal([]byte(response.Result.Content[0].Text), &payload); err != nil {
		t.Fatalf("invalid matches: %s", response.Result.Content[0].Text)
	}
	return payload.Matches, response.Result.Content[0].Text
}

func TestJavaScriptNavigationThroughStdioRefresh(t *testing.T) {
	const symbols = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_symbols","arguments":{"name":"send"}}}` + "\n"
	const references = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"helper"}}}` + "\n"
	const module = "export const send = () => {};\nexport default function load() {}"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs": "import load, * as api from './io.mjs';\n" +
			"import {send as deliver} from './io.mjs';\n" +
			"const helper = () => {};\nfunction run() { helper(); deliver(); api.send(); load(); }",
		"io.mjs": module,
	})
	read := func(t *testing.T, request string) []codeintel.Reference {
		t.Helper()
		matches, payload := readCodeTargetMatches(t, server, request)
		if strings.Contains(payload, root) {
			t.Fatalf("server returned absolute root: %s", payload)
		}
		return matches
	}
	for _, step := range []struct {
		name, source string
		line         int
	}{
		{"initial", module, 1},
		{"moved", "\n" + module, 2},
		{"deleted", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			path := filepath.Join(root, "io.mjs")
			if step.line == 0 {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			syms := read(t, symbols)
			if step.line == 0 {
				if len(syms) != 0 {
					t.Fatalf("stale symbols: %+v", syms)
				}
			} else if len(syms) != 1 || syms[0].Path != "io.mjs" || syms[0].Kind != "function" || syms[0].Line != step.line {
				t.Fatalf("wrong symbols: %+v", syms)
			}
			refs := read(t, references)
			if len(refs) != 1 || refs[0].Name != "helper" {
				t.Fatalf("wrong local references: %+v", refs)
			}
			calls := read(t, codeCallTargetRequest)
			if len(calls) != 4 {
				t.Fatalf("wrong calls: %+v", calls)
			}
			for i, check := range []struct {
				call, name, path string
				line             int
			}{
				{"helper", "helper", "main.mjs", 3},
				{"deliver", "send", "io.mjs", step.line},
				{"api.send", "send", "io.mjs", step.line},
				{"load", "load", "io.mjs", step.line + 1},
				{"helper", "helper", "main.mjs", 3},
			} {
				ref := refs[0]
				if i < len(calls) {
					ref = calls[i]
				}
				if ref.Kind != "call" || ref.Name != check.call || ref.Path != "main.mjs" {
					t.Fatalf("wrong occurrence: %+v", ref)
				}
				got := ref.Target
				if step.line == 0 && check.path == "io.mjs" {
					if got != nil {
						t.Fatalf("stale destination for %s: %+v", ref.Name, got)
					}
				} else if got == nil || got.Name != check.name || got.Kind != "function" ||
					got.Language != "javascript" || got.Path != check.path || got.Line != check.line {
					t.Fatalf("wrong destination for %s: %+v", ref.Name, got)
				}
			}
		})
	}
}

func TestJavaScriptLocalConstTargetThroughStdioRefresh(t *testing.T) {
	const getRefs = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"render"}}}` + "\n"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":  "const render = () => {};\nfunction run() { render(); }",
		"other.mjs": "export function render() {}",
	})
	for _, tc := range []struct {
		name, source string
		wantLine     int
	}{
		{"initial", "const render = () => {};\nfunction run() { render(); }", 1},
		{"moved within caller file", "// heading\nconst render = function () {};\nfunction run() { render(); }", 2},
		{"shadowed caller", "const render = () => {};\nfunction run({callback: render}) { render(); }", 0},
		{"deleted local declaration", "function run() { render(); }", 0},
		{"restored", "const render = () => {};\nfunction run() { render(); }", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "main.mjs"), []byte(tc.source), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, request := range []string{getRefs, codeCallTargetRequest} {
				matches, _ := readCodeTargetMatches(t, server, request)
				if len(matches) != 1 || matches[0].Name != "render" || matches[0].Caller != "run" || matches[0].Path != "main.mjs" {
					t.Fatalf("unexpected occurrences: %+v", matches)
				}
				got := matches[0].Target
				if tc.wantLine == 0 {
					if got != nil {
						t.Fatalf("stale or incorrect target: %+v", got)
					}
				} else if got == nil || got.Name != "render" || got.Kind != "function" || got.Path != "main.mjs" || got.Line != tc.wantLine {
					t.Fatalf("wanted main.mjs:%d, got %+v", tc.wantLine, got)
				}
			}
		})
	}
}

func TestJavaScriptReexportTargetThroughStdioRefresh(t *testing.T) {
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":   "import * as api from './barrel.mjs'; function run() { api.send(); }",
		"barrel.mjs": "export {work as send} from './first.mjs';",
		"first.mjs":  "export function work() {}",
		"second.mjs": "\nexport function work() {}",
	})
	path := filepath.Join(root, "barrel.mjs")
	for _, step := range []struct {
		name, content, target string
		line                  int
	}{
		{"initial", "export {work as send} from './first.mjs';", "first.mjs", 1},
		{"retargeted alias", "export {work as send} from './second.mjs';", "second.mjs", 2},
		{"deleted alias file", "", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			if step.line == 0 {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte(step.content), 0o600); err != nil {
				t.Fatal(err)
			}
			matches, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(matches) != 1 || matches[0].Name != "api.send" || matches[0].Kind != "call" ||
				strings.Contains(payload, root) {
				t.Fatalf("wrong calls: %s", payload)
			}
			got := matches[0].Target
			if step.line == 0 {
				if got != nil {
					t.Fatalf("stale re-export target: %+v", got)
				}
			} else if got == nil || got.Name != "work" || got.Kind != "function" ||
				got.Language != "javascript" || got.Path != step.target || got.Line != step.line {
				t.Fatalf("wrong re-export destination: %s", payload)
			}
		})
	}
}

func TestJavaScriptReexportOriginThroughStdioRefresh(t *testing.T) {
	server, root := newCodeTargetTestServer(t, map[string]string{
		"caller.mjs":   "import go from './api.mjs'; function run() { go(); }",
		"api.mjs":      "export {send as default} from './dispatch.mjs';",
		"dispatch.mjs": "export {work as send} from './origin.mjs';",
		"origin.mjs":   "export function work() {}",
	})
	origin := filepath.Join(root, "origin.mjs")
	for _, step := range []struct {
		name    string
		content string
		line    int
	}{
		{"initial", "export function work() {}", 1},
		{"moved", "\n\nexport function work() {}", 3},
		{"removed", "", 0},
		{"restored", "\nexport function work() {}", 2},
	} {
		t.Run(step.name, func(t *testing.T) {
			if step.content == "" {
				if err := os.Remove(origin); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(origin, []byte(step.content), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, req := range []string{codeCallTargetRequest, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"send"}}}` + "\n"} {
				matches, payload := readCodeTargetMatches(t, server, req)
				if len(matches) != 1 {
					t.Fatalf("expected one retained occurrence: %s", payload)
				}
				target := matches[0].Target
				if step.line == 0 {
					if target != nil {
						t.Fatalf("stale destination: %s", payload)
					}
				} else if target == nil || target.Path != "origin.mjs" || target.Line != step.line || target.Name != "work" || target.Kind != "function" {
					t.Fatalf("wrong destination: %s", payload)
				}
			}
		})
	}
}

func TestJavaScriptMixedExportsThroughStdioRefresh(t *testing.T) {
	const bridge = "export const own = () => {};\nexport {work as relay} from './origin.mjs';"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":   "import * as api from './mixed.mjs'; function run() { api.own(); api.relay(); }",
		"mixed.mjs":  bridge,
		"origin.mjs": "export function work() {}",
	})
	for _, step := range []struct {
		name, source string
		resolved     bool
	}{
		{"disjoint exports", bridge, true},
		{"local conflict added", bridge + "\nexport class relay {}", false},
		{"local conflict removed", bridge, true},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "mixed.mjs"), []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 2 || calls[0].Name != "api.own" || calls[1].Name != "api.relay" ||
				strings.Contains(payload, root) {
				t.Fatalf("wrong calls: %s", payload)
			}
			if got := calls[0].Target; got == nil || got.Path != "mixed.mjs" || got.Name != "own" || got.Line != 1 {
				t.Fatalf("wrong direct destination: %s", payload)
			}
			got := calls[1].Target
			if step.resolved {
				if got == nil || got.Path != "origin.mjs" || got.Name != "work" || got.Line != 1 {
					t.Fatalf("wrong forwarded destination: %s", payload)
				}
			} else if got != nil {
				t.Fatalf("conflicting forwarding destination: %s", payload)
			}
		})
	}
}

func TestJavaScriptLocalExportListThroughStdioRefresh(t *testing.T) {
	const refsRequest = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"relay"}}}` + "\n"
	const forward = "export {send as relay};"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":  "import {relay as invoke} from './entry.mjs'; function run() { invoke(); }",
		"entry.mjs": "const send = () => {};\n" + forward,
	})
	for _, step := range []struct {
		name, source string
		line         int
	}{
		{"initial local declaration", "const send = () => {};\n" + forward, 1},
		{"removed local declaration", forward, 0},
		{"restored at a new line", "\nconst send = () => {};\n" + forward, 2},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "entry.mjs"), []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, req := range []struct {
				json, kind, name string
			}{
				{codeCallTargetRequest, "call", "invoke"},
				{refsRequest, "export", "relay"},
			} {
				matches, payload := readCodeTargetMatches(t, server, req.json)
				if len(matches) != 1 || matches[0].Kind != req.kind || matches[0].Name != req.name ||
					strings.Contains(payload, root) {
					t.Fatalf("unexpected occurrence: %s", payload)
				}
				got := matches[0].Target
				if step.line == 0 {
					if got != nil {
						t.Fatalf("stale local target: %s", payload)
					}
				} else if got == nil || got.Name != "send" || got.Kind != "function" ||
					got.Language != "javascript" || got.Path != "entry.mjs" || got.Line != step.line {
					t.Fatalf("wrong local export target: %s", payload)
				}
			}
		})
	}
}

func TestJavaScriptStarExportThroughStdioRefresh(t *testing.T) {
	const stars = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"*"}}}` + "\n"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":   "import * as api from './entry.mjs'; function run() { api.send(); }",
		"entry.mjs":  "export * from './bridge.mjs';",
		"bridge.mjs": "export * from './origin.mjs';",
		"origin.mjs": "export function send() {}",
	})
	for _, step := range []struct {
		name, content string
		line          int
	}{
		{"initial", "export function send() {}", 1},
		{"retargeted leaf", "export * from './other.mjs';", 2},
		{"cyclic leaf", "export * from './entry.mjs';", 0},
		{"restored leaf", "\n\nexport function send() {}", 3},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "origin.mjs"), []byte(step.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if step.name == "retargeted leaf" {
				if err := os.WriteFile(filepath.Join(root, "other.mjs"), []byte("\nexport function send() {}"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			matches, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(matches) != 1 || matches[0].Name != "api.send" || matches[0].Kind != "call" ||
				strings.Contains(payload, root) {
				t.Fatalf("unexpected calls: %s", payload)
			}
			got := matches[0].Target
			if step.line == 0 {
				if got != nil {
					t.Fatalf("unexpected cyclic target: %s", payload)
				}
			} else {
				path := "origin.mjs"
				if step.name == "retargeted leaf" {
					path = "other.mjs"
				}
				if got == nil || got.Path != path || got.Name != "send" || got.Line != step.line {
					t.Fatalf("wrong wildcard target: %s", payload)
				}
			}
			refs, _ := readCodeTargetMatches(t, server, stars)
			want := 2
			if step.name == "retargeted leaf" || step.name == "cyclic leaf" {
				want++
			}
			if len(refs) != want {
				t.Fatalf("wanted %d wildcard references: %+v", want, refs)
			}
			for _, ref := range refs {
				if ref.Name != "*" || ref.Kind != "export" || ref.Target != nil {
					t.Errorf("wrong wildcard reference: %+v", ref)
				}
			}
		})
	}
}

func TestJavaScriptNamedDefaultImportThroughStdio(t *testing.T) {
	matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
		"main.mjs":   "import {default as deliver} from './origin.mjs'; function run() { deliver(); }",
		"origin.mjs": "export default function work() {}",
	})
	if len(matches) != 1 || matches[0].Name != "deliver" || matches[0].Kind != "call" ||
		strings.Contains(payload, root) {
		t.Fatalf("wrong named-default call: %s", payload)
	}
	got := matches[0].Target
	if got == nil || got.Name != "work" || got.Kind != "function" ||
		got.Language != "javascript" || got.Path != "origin.mjs" || got.Line != 1 {
		t.Fatalf("wrong named-default target: %s", payload)
	}
}

func TestJavaScriptNamespaceReexportThroughStdioRefresh(t *testing.T) {
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":   "import {service as api} from './entry.mjs'; function run() { api.send(); }",
		"entry.mjs":  "export * as service from './origin.mjs';",
		"origin.mjs": "export function send() {}",
		"other.mjs":  "\nexport function send() {}",
		"alias.mjs":  "export * as actual from './other.mjs';",
		"named.mjs":  "export * as service from './other.mjs';",
	})
	for _, step := range []struct {
		name, content, target string
		line                  int
	}{
		{"initial", "export * as service from './origin.mjs';", "origin.mjs", 1},
		{"repointed mixed namespace", "export * as service from './other.mjs'; export const version = 1;", "other.mjs", 2},
		{"forwarded namespace alias", "export {actual as service} from './alias.mjs';", "other.mjs", 2},
		{"namespace through two wildcards", "export * from './named.mjs'; export * from './alias.mjs';", "other.mjs", 2},
		{"colliding namespace", "export * as service from './other.mjs'; export function service() {}", "", 0},
		{"removed namespace", "export {};", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "entry.mjs"), []byte(step.content), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Name != "api.send" ||
				strings.Contains(payload, root) {
				t.Fatalf("unexpected namespace call: %s", payload)
			}
			got := calls[0].Target
			if step.line == 0 {
				if got != nil {
					t.Fatalf("stale namespace target: %s", payload)
				}
			} else if got == nil || got.Name != "send" || got.Kind != "function" ||
				got.Language != "javascript" || got.Path != step.target || got.Line != step.line {
				t.Fatalf("wrong namespace target: %s", payload)
			}
		})
	}
}

func TestJavaScriptMixedStarExportThroughStdioRefresh(t *testing.T) {
	const star = "export * from './origin.mjs';\n"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":   "import * as api from './entry.mjs'; function run() { api.send(); }",
		"entry.mjs":  star + "export const unrelated = 0;",
		"origin.mjs": "export function send() {}",
	})
	for _, step := range []struct {
		name, declaration, target string
		line                      int
	}{
		{"unreserved", "export const unrelated = 0;", "origin.mjs", 1},
		{"direct override", "export const send = () => {};", "entry.mjs", 2},
		{"nonfunction override", "export const send = 0;", "", 0},
		{"unreserved again", "export {};", "origin.mjs", 1},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "entry.mjs"), []byte(star+step.declaration), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 1 || calls[0].Name != "api.send" || calls[0].Kind != "call" ||
				strings.Contains(payload, root) {
				t.Fatalf("wrong call: %s", payload)
			}
			got := calls[0].Target
			if step.line == 0 {
				if got != nil {
					t.Fatalf("nonfunction fell through wildcard: %s", payload)
				}
			} else if got == nil || got.Path != step.target || got.Name != "send" || got.Line != step.line {
				t.Fatalf("wrong mixed wildcard target: %s", payload)
			}
		})
	}
}

func TestJavaScriptCommonJSExportThroughStdioRefresh(t *testing.T) {
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.cjs":  "const api = require('./entry.cjs'); function run() { api.send(); }",
		"entry.cjs": "function work() {}\nexports.send = work;",
	})
	for _, step := range []struct {
		name, source, target string
		line                 int
	}{
		{"initial", "function work() {}\nexports.send = work;", "work", 1},
		{"repointed export", "module.exports.send = replacement;\nfunction replacement() {}", "replacement", 2},
		{"outward function removed", "module.exports.send = 0;", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "entry.cjs"), []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 1 || calls[0].Name != "api.send" || calls[0].Kind != "call" ||
				strings.Contains(payload, root) {
				t.Fatalf("unexpected CommonJS call: %s", payload)
			}
			got := calls[0].Target
			if step.line == 0 {
				if got != nil {
					t.Fatalf("stale CommonJS destination: %s", payload)
				}
			} else if got == nil || got.Name != step.target || got.Line != step.line ||
				got.Path != "entry.cjs" || got.Kind != "function" || got.Language != "javascript" {
				t.Fatalf("wrong CommonJS destination: %s", payload)
			}
		})
	}
}

func TestJavaScriptCommonJSDestructuredRequireThroughStdioRefresh(t *testing.T) {
	const caller = "const {send: deliver} = require('./entry.cjs'); function run() { deliver(); }"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.cjs":  caller,
		"entry.cjs": "function work() {}\nexports.send = work;",
	})
	for _, step := range []struct {
		name, source, function string
		line                   int
	}{
		{"initial function", "function work() {}\nexports.send = work;", "work", 1},
		{"repointed property", "\nfunction other() {}\nmodule.exports.send = other;", "other", 2},
		{"removed function", "exports.send = 0;", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "entry.cjs"), []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 1 || calls[0].Name != "deliver" || calls[0].Kind != "call" ||
				strings.Contains(payload, root) {
				t.Fatalf("wrong CommonJS call: %s", payload)
			}
			got := calls[0].Target
			if step.line == 0 {
				if got != nil {
					t.Fatalf("stale CommonJS destination: %s", payload)
				}
			} else if got == nil || got.Name != step.function || got.Path != "entry.cjs" ||
				got.Line != step.line || got.Kind != "function" || got.Language != "javascript" {
				t.Fatalf("wrong CommonJS destination: %s", payload)
			}
		})
	}
}

func TestJavaScriptCommonJSObjectExportThroughStdioRefresh(t *testing.T) {
	const refs = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"code_references","arguments":{"name":"send"}}}` + "\n"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.cjs":  "const {send: invoke} = require('./entry.cjs'); function run() { invoke(); }",
		"entry.cjs": "function work() {}\nmodule.exports = {send: work};",
	})
	for _, step := range []struct {
		name, source, target string
		line                 int
	}{
		{"aliased export", "function work() {}\nmodule.exports = {send: work};", "work", 1},
		{"shorthand export", "\nfunction send() {}\nmodule.exports = {send};", "send", 2},
		{"nonfunction replaces export", "module.exports = {send: 0};", "", 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "entry.cjs"), []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, req := range []struct{ request, name, kind string }{
				{codeCallTargetRequest, "invoke", "call"},
				{refs, "send", "export"},
			} {
				matches, payload := readCodeTargetMatches(t, server, req.request)
				if len(matches) != 1 || matches[0].Name != req.name || matches[0].Kind != req.kind ||
					strings.Contains(payload, root) {
					t.Fatalf("unexpected CommonJS occurrence: %s", payload)
				}
				got := matches[0].Target
				if step.line == 0 {
					if got != nil {
						t.Fatalf("stale CommonJS object export target: %s", payload)
					}
				} else if got == nil || got.Name != step.target || got.Path != "entry.cjs" ||
					got.Line != step.line || got.Kind != "function" || got.Language != "javascript" {
					t.Fatalf("wrong CommonJS object export target: %s", payload)
				}
			}
		})
	}
}

func TestJavaScriptMultiStarExportThroughStdioRefresh(t *testing.T) {
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":      "import {send as invoke} from './bridge.mjs'; function run() { invoke(); }",
		"bridge.mjs":    "export * from './primary.mjs'; export * from './secondary.mjs';",
		"primary.mjs":   "export function send() {}",
		"secondary.mjs": "export function alternate() {}",
	})
	for _, step := range []struct {
		name, source string
		resolved     bool
	}{
		{"unique origin", "export function alternate() {}", true},
		{"second function competes", "export function send() {}", false},
		{"nonfunction still competes", "export const send = 0;", false},
		{"name no longer competes", "export function alternate() {}", true},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "secondary.mjs"), []byte(step.source), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Name != "invoke" ||
				strings.Contains(payload, root) {
				t.Fatalf("wrong call: %s", payload)
			}
			got := calls[0].Target
			if step.resolved {
				if got == nil || got.Name != "send" || got.Path != "primary.mjs" || got.Line != 1 {
					t.Fatalf("wrong resolved wildcard target: %s", payload)
				}
			} else if got != nil {
				t.Fatalf("ambiguous wildcard retained a destination: %s", payload)
			}
		})
	}
}

func TestJavaScriptMixedMultiStarExportThroughStdioRefresh(t *testing.T) {
	const wildcards = "export * from './primary.mjs'; export * from './secondary.mjs';\n"
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.mjs":      "import {send as invoke} from './bridge.mjs'; function run() { invoke(); }",
		"bridge.mjs":    wildcards,
		"primary.mjs":   "export function send() {}",
		"secondary.mjs": "export function alternate() {}",
	})
	for _, step := range []struct {
		name, explicit, path string
		line                 int
	}{
		{"unrelated explicit slot", "export const version = 1;", "primary.mjs", 1},
		{"explicit const function wins", "export const send = () => {};", "bridge.mjs", 2},
		{"nonfunction masks wildcard", "export const send = 0;", "", 0},
		{"removing slot restores wildcard", "", "primary.mjs", 1},
	} {
		t.Run(step.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "bridge.mjs"), []byte(wildcards+step.explicit), 0o600); err != nil {
				t.Fatal(err)
			}
			calls, payload := readCodeTargetMatches(t, server, codeCallTargetRequest)
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Name != "invoke" ||
				strings.Contains(payload, root) {
				t.Fatalf("wrong call: %s", payload)
			}
			got := calls[0].Target
			if step.path == "" {
				if got != nil {
					t.Fatalf("masked wildcard retained a destination: %s", payload)
				}
			} else if got == nil || got.Name != "send" || got.Path != step.path || got.Line != step.line {
				t.Fatalf("wrong explicit or wildcard target: %s", payload)
			}
		})
	}
}
