//go:build gotreesitter_no_copyleft

package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

// JavaScript completion gate: one server and cache answer symbols, references
// and calls while the declarations behind them move, disappear and return.
func TestJavaScriptAcceptanceThroughStdio(t *testing.T) {
	providers := map[string]string{
		"lib/index.js":  "export * from './io';\nexport * from './extra';\nexport * as extra from './extra';",
		"lib/io.js":     "export function send() {}",
		"lib/extra.js":  "export const work = () => {};",
		"lib/widget.js": "export default class Widget { static make() {} render() {} }",
		"legacy.cjs":    "function load() {}; exports.load = load;",
	}
	server, root := newCodeTargetTestServer(t, map[string]string{
		"main.js": `import {send, work, extra} from './lib';
import Widget from './lib/widget';
import * as api from './lib/io';
function local() {}
class Runner {
 helper() {}
 run() {
  local(); send(); work(); extra.work(); api.send(); register(send);
  new Widget(); Widget.make(); this.helper();
  const w = new Widget(); w.render(); o.a(); import('./lib/io').then(m => m.send());
 }
}`,
		"legacy_main.cjs": "const {load} = require('./legacy.cjs'); function run() { load(); }",
	})
	write := func(t *testing.T, name, body string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(t *testing.T, tool, name string) []codeintel.Reference {
		t.Helper()
		request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":{"name":%q}}}`+"\n", tool, name)
		matches, payload := readCodeTargetMatches(t, server, request)
		if strings.Contains(payload, root) {
			t.Fatalf("server returned absolute root: %s", payload)
		}
		return matches
	}
	destination := func(target *codeintel.Symbol) string {
		if target == nil {
			return ""
		}
		return fmt.Sprintf("%s:%d %s %s", target.Path, target.Line, target.Kind, target.Name)
	}
	// Call name to the file, kind and declared name of its destination; an
	// empty entry is a form this stage documents as unresolved.
	want := map[string][3]string{
		"local":       {"main.js", "function", "local"},
		"send":        {"lib/io.js", "function", "send"},
		"work":        {"lib/extra.js", "function", "work"},
		"extra.work":  {"lib/extra.js", "function", "work"},
		"api.send":    {"lib/io.js", "function", "send"},
		"Widget":      {"lib/widget.js", "class", "Widget"},
		"Widget.make": {"lib/widget.js", "method", "make"},
		"this.helper": {"main.js", "method", "helper"},
		"load":        {"legacy.cjs", "function", "load"},
		"register":    {},
		"w.render":    {},
		"o.a":         {},
		"m.send":      {},
	}
	for _, step := range []struct {
		name    string
		shift   int
		deleted bool
	}{
		{"initial", 0, false},
		{"moved", 1, false},
		{"deleted", 0, true},
		{"restored", 0, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			for name, body := range providers {
				if step.deleted && name != "lib/index.js" {
					if err := os.Remove(filepath.Join(root, filepath.FromSlash(name))); err != nil {
						t.Fatal(err)
					}
					continue
				}
				write(t, name, strings.Repeat("\n", step.shift)+body)
			}

			declarations := read(t, "code_symbols", "send")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "lib/io.js" || declarations[0].Line != 1+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}

			expected := func(name string) string {
				entry := want[name]
				if entry[0] == "" || (step.deleted && entry[0] != "main.js") {
					return ""
				}
				line := 1 + step.shift
				switch name {
				case "local":
					line = 4
				case "this.helper":
					line = 6
				}
				return fmt.Sprintf("%s:%d %s %s", entry[0], line, entry[1], entry[2])
			}
			seen := map[string]bool{}
			for _, call := range read(t, "code_calls", "run") {
				seen[call.Name] = true
				if _, known := want[call.Name]; !known {
					continue // Chained calls on a dynamic import result.
				}
				if got := destination(call.Target); got != expected(call.Name) {
					t.Errorf("%s destination = %q; want %q", call.Name, got, expected(call.Name))
				}
			}
			for name := range want {
				if !seen[name] {
					t.Errorf("call %s missing", name)
				}
			}

			var calls int
			for _, ref := range read(t, "code_references", "send") {
				if ref.Kind == "call" {
					calls++
					if got := destination(ref.Target); got != expected("send") {
						t.Errorf("send reference destination = %q", got)
					}
				}
			}
			if calls != 1 {
				t.Errorf("send call references = %d", calls)
			}
		})
	}
}
