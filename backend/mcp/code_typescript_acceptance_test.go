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

// TypeScript completion gate: one server and cache answer symbols, references
// and calls while the declarations behind them move, disappear and return.
func TestTypeScriptAcceptanceThroughStdio(t *testing.T) {
	providers := map[string]string{
		"store.ts": "export interface Options {}\nexport class Store {\n  get(): void {}\n  static open(): void {}\n}\nexport function send(): void {}",
		"types.ts": "export type Mode = 'a';\nexport enum Level { Low }",
	}
	fixtures := map[string]string{
		"main.ts": `import {Store, send} from './store';
import type {Options} from './store';
import {type send as typeSend} from './store';
import * as api from './store';
import * as types from './store';
import {Mode, Level} from './types.js';
import {over} from './over';
import {merged} from './merged';
import {Shape} from './shape';
import {ambient} from './ambient';
import {starred} from './starred';
import assigned from './assigned';
import req = require('./store');
import {aliased} from '@/store';
import {packaged} from 'pkg';
import {scripted} from './script';
import {rival} from './rival';
import {broken} from './broken';
declare function declared(): void;
abstract class Base { run(): void {} }
class Child extends types.Store implements Options {}
interface Runner { go(): void }
class Box<T> { put(): void {} }
namespace NS { function run() { nested(); } }
declare module 'm' { export function hidden(): void }
function run(store: Store, q: types.Store, o: Options, m: Mode, l: Level,
  u: Store | null, n: Store & Runner, list: Store[], box: Box<string>, base: Base, r: Runner,
  child: Child, maybe?: Store, again: Store = null, shadowed: Store = null) {
  send(); store.get(); q.open(); Store.open(); const made = new Store(); made.get();
  typeSend(); over(); merged(); Shape.make(); ambient(); declared(); starred();
  assigned(); req.send(); aliased(); packaged(); scripted(); rival(); broken();
  u.toU(); n.toN(); list.toList(); box.put(); base.run(); r.go(); child.get();
  maybe.toMaybe(); store?.toChain(); again = other; again.toAgain();
  [0].map(shadowed => shadowed.toShadow());
  let later = new Store(); later.toLater();
  const inferred = api.send(); inferred.toInferred();
}`,
		"over.ts":      "export function over(a: string): void;\nexport function over(a: unknown): void {}",
		"merged.ts":    "export function merged(): void {}\nexport namespace merged { export const x = 1; }",
		"shape.ts":     "export class Shape { static make(): void {} }\nexport interface Shape {}",
		"ambient.d.ts": "export declare function ambient(): void;",
		"starred.ts":   "export type * from './impl';",
		"impl.ts":      "export function starred(): void {}",
		"assigned.ts":  "function assigned(): void {}\nexport = assigned;",
		"script.js":    "export function scripted() {}",
		"rival.ts":     "export function rival(): void {}",
		"rival.js":     "export function rival() {}",
		"broken.ts":    "export function broken(): void {}\nconst = ;",
	}
	server, root := newCodeTargetTestServer(t, fixtures)
	write := func(t *testing.T, name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(t *testing.T, tool, name string) []codeintel.Reference {
		t.Helper()
		request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":{"name":%q,"limit":100}}}`+"\n", tool, name)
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
	for _, step := range []struct {
		name    string
		shift   int
		deleted bool
	}{
		{"initial", 0, false},
		{"moved", 2, false},
		{"deleted", 0, true},
		{"restored", 0, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			for name, body := range providers {
				if step.deleted {
					if err := os.Remove(filepath.Join(root, name)); err != nil {
						t.Fatal(err)
					}
					continue
				}
				write(t, name, strings.Repeat("\n", step.shift)+body)
			}
			at := func(file string, line int, rest string) string {
				if step.deleted {
					return ""
				}
				return fmt.Sprintf("%s:%d %s", file, line+step.shift, rest)
			}

			declarations := read(t, "code_symbols", "Store")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "store.ts" || declarations[0].Line != 2+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}

			// An empty entry is a form documented as unresolved.
			want := map[string]string{
				"send":                at("store.ts", 6, "function send"),
				"api.send":            at("store.ts", 6, "function send"),
				"store.get":           at("store.ts", 3, "method get"),
				"made.get":            at("store.ts", 3, "method get"),
				"Store":               at("store.ts", 2, "class Store"),
				"Store.open":          at("store.ts", 4, "method open"),
				"q.open":              "", // Static method through an instance.
				"typeSend":            "", // Type-only import used as a value.
				"over":                "", // Overload.
				"merged":              "", // Namespace merge.
				"Shape.make":          "", // Class and interface merge.
				"ambient":             "", // .d.ts value.
				"declared":            "", // declare value.
				"nested":              "", // Call inside a namespace.
				"starred":             "", // export type *.
				"assigned":            "", // export =.
				"req.send":            "", // import = require().
				"aliased":             "", // Path alias.
				"packaged":            "", // Package.
				"scripted":            "", // JavaScript from TypeScript.
				"rival":               "", // Competing JavaScript file.
				"broken":              "", // Syntax error.
				"u.toU":               "",
				"n.toN":               "",
				"list.toList":         "",
				"box.put":             "", // Generic.
				"base.run":            "", // Abstract receiver.
				"r.go":                "", // Interface receiver.
				"child.get":           "", // Inherited.
				"maybe.toMaybe":       "",
				"store.toChain":       "",
				"again.toAgain":       "",
				"shadowed.toShadow":   "",
				"later.toLater":       "",
				"inferred.toInferred": "",
			}
			seen := map[string]bool{}
			for _, call := range read(t, "code_calls", "run") {
				seen[call.Name] = true
				expected, known := want[call.Name]
				if !known {
					t.Errorf("unexpected call %s", call.Name)
				} else if got := destination(call.Target); got != expected {
					t.Errorf("%s destination = %q; want %q", call.Name, got, expected)
				}
			}
			for name := range want {
				if !seen[name] {
					t.Errorf("call %s missing", name)
				}
			}

			for name, expected := range map[string]string{
				"Store":       at("store.ts", 2, "class Store"),
				"types.Store": at("store.ts", 2, "class Store"),
				"Options":     at("store.ts", 1, "interface Options"),
				"Mode":        at("types.ts", 1, "type Mode"),
				"Level":       at("types.ts", 2, "enum Level"),
			} {
				var uses int
				for _, ref := range read(t, "code_references", name) {
					if ref.Kind != "type" {
						continue
					}
					uses++
					if got := destination(ref.Target); got != expected {
						t.Errorf("%s:%d type %s destination = %q; want %q", ref.Path, ref.Line, name, got, expected)
					}
				}
				if uses == 0 {
					t.Errorf("no type uses of %s", name)
				}
			}
		})
	}
}
