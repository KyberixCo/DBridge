//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

// typeScriptDestinations lists each call in run as "name>path:line", or
// "name>" when it has no destination.
func typeScriptDestinations(index *codeintel.Index) string {
	var out []string
	for _, call := range index.Calls("run") {
		target := ""
		if call.Target != nil {
			target = fmt.Sprintf("%s:%d", call.Target.Path, call.Target.Line)
		}
		out = append(out, call.Name+">"+target)
	}
	return strings.Join(out, " ")
}

type typeScriptCase struct {
	name, path, main string
	files            map[string]string
	want             string
}

func runTypeScriptCases(t *testing.T, cases []typeScriptCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := tc.path
			if path == "" {
				path = "main.ts"
			}
			files := fstest.MapFS{path: {Data: []byte(tc.main)}}
			for name, source := range tc.files {
				files[name] = &fstest.MapFile{Data: []byte(source)}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			if got := typeScriptDestinations(index); got != tc.want {
				t.Fatalf("destinations = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestResolveTypeScriptSpecifiers(t *testing.T) {
	const fn = "export function send(): void {}"
	call := func(specifier string) string {
		return "import {send} from '" + specifier + "'; function run() { send(); }"
	}
	lib := func(names ...string) map[string]string {
		files := map[string]string{}
		for _, name := range names {
			files[name] = fn
		}
		return files
	}
	runTypeScriptCases(t, []typeScriptCase{
		{"explicit ts", "", call("./lib.ts"), lib("lib.ts"), "send>lib.ts:1"},
		{"explicit tsx", "", call("./lib.tsx"), lib("lib.tsx"), "send>lib.tsx:1"},
		{"explicit mts", "main.mts", call("./lib.mts"), lib("lib.mts"), "send>lib.mts:1"},
		{"explicit cts", "main.cts", call("./lib.cts"), lib("lib.cts"), "send>lib.cts:1"},
		{"js maps to ts", "", call("./lib.js"), lib("lib.ts"), "send>lib.ts:1"},
		{"js maps to tsx", "", call("./lib.js"), lib("lib.tsx"), "send>lib.tsx:1"},
		{"jsx maps to tsx", "main.tsx", call("./lib.jsx"), lib("lib.tsx"), "send>lib.tsx:1"},
		{"mjs maps to mts", "main.mts", call("./lib.mjs"), lib("lib.mts"), "send>lib.mts:1"},
		{"cjs maps to cts", "", call("./lib.cjs"), lib("lib.cts"), "send>lib.cts:1"},
		{"extensionless", "", call("./lib"), lib("lib.ts"), "send>lib.ts:1"},
		{"dotted stem", "", call("./user.service"), lib("user.service.ts"), "send>user.service.ts:1"},
		{"directory", "main.tsx", call("./lib"), lib("lib/index.tsx"), "send>lib/index.tsx:1"},
		{"parent directory", "app/main.ts", call("../lib"), lib("lib.ts"), "send>lib.ts:1"},
		{"two candidates", "", call("./lib"), lib("lib.ts", "lib.tsx"), "send>"},
		{"two mapped candidates", "", call("./lib.js"), lib("lib.ts", "lib.tsx"), "send>"},
		{"file and index", "", call("./lib"), lib("lib.ts", "lib/index.ts"), "send>"},
		{"javascript is not mixed", "", call("./lib"), lib("lib.js"), "send>"},
		{"javascript rival", "", call("./lib"), lib("lib.ts", "lib.js"), "send>"},
		{"javascript rival of mapping", "", call("./lib.js"), lib("lib.ts", "lib.js"), "send>"},
		{"explicit javascript file", "", call("./lib.js"), lib("lib.js"), "send>"},
		{"declaration file rival", "", call("./lib"), map[string]string{"lib.ts": fn, "lib.d.ts": "export declare function send(): void;"}, "send>"},
		{"declaration file only", "", call("./lib"), map[string]string{"lib.d.ts": "export declare function send(): void;"}, "send>"},
		{"declaration file body", "", call("./lib.d.ts"), map[string]string{"lib.d.ts": fn}, "send>"},
		{"package manifest", "", call("./lib"), map[string]string{"lib/index.ts": fn, "lib/package.json": "{}"}, "send>"},
		{"bare specifier", "", call("lib"), lib("lib.ts"), "send>"},
		{"path alias", "", call("@/lib"), lib("lib.ts"), "send>"},
		{"mts requires extensions", "main.mts", call("./lib"), lib("lib.ts"), "send>"},
		{"javascript importer", "main.js", call("./lib.ts"), lib("lib.ts"), "send>"},
		{"javascript importer extensionless", "main.js", call("./lib"), lib("lib.ts"), "send>"},
	})
}

func TestResolveTypeScriptCallForms(t *testing.T) {
	lib := map[string]string{
		"lib.ts": "export function send<T>(value?: T): void {}\nexport default function boot(): void {}\n" +
			"export class Client {\n  static make(): Client { return new Client(); }\n}\nexport const stop = (): void => {};",
		"barrel.ts": "export * from './lib';\nexport {send as post} from './lib';\nexport * as api from './lib';\n" +
			"export interface Options { retry: number }\nexport type Mode = 'a' | 'b';\nexport enum Level { Low }",
	}
	runTypeScriptCases(t, []typeScriptCase{
		{"local generic", "", "function send<T>(v: T): void {}\nconst stop = <T,>(v: T): T => v;\nfunction run(): void { send<string>('a'); stop(1); }", nil, "send>main.ts:1 stop>main.ts:2"},
		{"tsx generic and jsx", "main.tsx", "import {send, stop} from './lib';\nfunction run() { send<string>('a'); return <div onClick={stop}>{stop()}</div>; }", lib, "send>lib.ts:1 stop>lib.ts:6"},
		{"named default namespace", "", "import boot, {send, stop as halt} from './lib';\nimport * as api from './lib';\nfunction run(): void { boot(); send(); halt(); api.send<number>(1); }", lib,
			"boot>lib.ts:2 send>lib.ts:1 halt>lib.ts:6 api.send>lib.ts:1"},
		{"barrel", "", "import {send, post, api} from './barrel';\nfunction run(): void { send(); post(); api.stop(); }", lib, "send>lib.ts:1 post>lib.ts:1 api.stop>lib.ts:6"},
		{"new and static", "", "import {Client} from './lib';\nimport * as api from './lib';\nfunction run(): void { new Client(); Client.make(); new api.Client(); api.Client.make(); }", lib,
			"Client>lib.ts:3 Client.make>lib.ts:4 api.Client>lib.ts:3 api.Client.make>lib.ts:4"},
		{"local class", "", "class Box<T> {\n  static of<T>(): Box<T> { return new Box<T>(); }\n}\nfunction run(): void { const b: Box<string> = new Box<string>(); Box.of<number>(); }", nil,
			"Box>main.ts:1 Box.of>main.ts:2"},
		{"this method", "", "export class A extends Base implements Runnable {\n  private send(): void {}\n  run(): void { this.send(); }\n}", nil, "this.send>main.ts:2"},
		{"abstract class this", "", "export abstract class A {\n  protected send(): void {}\n  run(): void { this.send(); }\n}", nil, "this.send>main.ts:2"},
		{"extends keeps local class", "", "class A { static make(): void {} }\nclass B extends A {}\nfunction run(): void { A.make(); new A(); }", nil, "A.make>main.ts:1 A>main.ts:1"},
		{"extensionless local export list", "", "import {send} from './lib';\nfunction run(): void { send(); }",
			map[string]string{"lib.ts": "function send(): void {}\nexport {send};"}, "send>lib.ts:1"},
		{"type only names beside values", "", "import {send} from './lib';\nimport type {Options} from './lib';\nfunction run(o: Options): void { send(); }", lib, "send>lib.ts:1"},
	})
}

func TestResolveTypeScriptUnresolvedForms(t *testing.T) {
	const fn = "export function send(): void {}"
	lib := map[string]string{"lib.ts": fn}
	imported := "import {send} from './lib';\nfunction run(): void { send(); }"
	with := func(source string) map[string]string { return map[string]string{"lib.ts": source} }
	const class = "import {A} from './lib';\nfunction run(): void { new A(); A.make(); }"
	runTypeScriptCases(t, []typeScriptCase{
		{"type import statement", "", "import type {send} from './lib';\nfunction run(): void { send(); }", lib, "send>"},
		{"type import specifier", "", "import {type send} from './lib';\nfunction run(): void { send(); }", lib, "send>"},
		{"type namespace import", "", "import type * as api from './lib';\nfunction run(): void { api.send(); }", lib, "api.send>"},
		{"type default import", "", "import type send from './lib';\nfunction run(): void { send(); }", with("export default function send(): void {}"), "send>"},
		{"type re-export statement", "", imported, map[string]string{"lib.ts": "export type {send} from './impl';", "impl.ts": fn}, "send>"},
		{"type re-export specifier", "", imported, map[string]string{"lib.ts": "export {type send} from './impl';", "impl.ts": fn}, "send>"},
		{"type local export", "", imported, with("function send(): void {}\nexport type {send};"), "send>"},
		{"type wildcard", "", imported, map[string]string{"lib.ts": "export type * from './impl';", "impl.ts": fn}, "send>"},
		{"type name competes in wildcards", "", imported, map[string]string{
			"lib.ts": "export * from './a';\nexport * from './b';", "a.ts": fn, "b.ts": "export interface send {}"}, "send>"},
		{"overload", "", imported, with("export function send(a: string): void;\nexport function send(a: unknown): void {}"), "send>"},
		{"local overload", "", "function send(a: string): void;\nfunction send(a: unknown): void {}\nfunction run(): void { send(''); }", nil, "send>"},
		{"default overload", "", "import send from './lib';\nfunction run(): void { send(); }", with("export default function send(a: string): void;\nexport default function send(a: unknown): void {}"), "send>"},
		{"method overload", "", "class A {\n  static make(a: string): void;\n  static make(a: unknown): void {}\n}\nfunction run(): void { A.make(''); }", nil, "A.make>"},
		{"declare function", "", "declare function send(): void;\nfunction run(): void { send(); }", nil, "send>"},
		{"declare beside function", "", "declare function send(): void;\nfunction send(): void {}\nfunction run(): void { send(); }", nil, "send>"},
		{"declare const", "", imported, with("export declare const send: () => void;"), "send>"},
		{"ambient module", "", "declare module 'x' {\n  export function send(): void { }\n}\nfunction run(): void { send(); }", nil, "send>"},
		{"namespace body", "", "function send(): void {}\nnamespace N {\n  export function run(): void { send(); }\n}", nil, "send>"},
		{"namespace member", "", "namespace N { export function send(): void {} }\nfunction run(): void { N.send(); send(); }", nil, "N.send> send>"},
		{"function namespace merge", "", imported, with("export function send(): void {}\nexport namespace send { export const x = 1; }"), "send>"},
		{"class namespace merge", "", class, with("export class A { static make(): void {} }\nexport namespace A { export const x = 1; }"), "A> A.make>"},
		{"class interface merge", "", class, with("export class A { static make(): void {} }\nexport interface A { extra(): void }"), "A> A.make>"},
		{"enum", "", class, with("export enum A { make }"), "A> A.make>"},
		{"abstract class construction", "", class, with("export abstract class A {}"), "A> A.make>"},
		{"abstract method", "", "abstract class A {\n  abstract send(): void;\n  run(): void { this.send(); }\n}", nil, "this.send>"},
		{"export assignment", "", "import send from './lib';\nfunction run(): void { send(); }", with("function send(): void {}\nexport = send;"), "send>"},
		{"import require", "", "import api = require('./lib');\nfunction run(): void { api.send(); }", lib, "api.send>"},
		{"import alias shadows", "", "import {send} from './lib';\nimport x = require('./lib');\nfunction run(): void { x.send(); }\nnamespace N { import send = x.send; }", lib, "x.send>"},
		{"parse error", "", "import {send} from './lib';\nfunction run(): void { send(); }\nconst = ;", lib, "send>"},
		{"local class shadows import", "", "import {A} from './lib';\nfunction run(): void { class A {} new A(); A.make(); }", with("export class A { static make(): void {} }"), "A> A.make>"},
		{"local abstract class shadows import", "", "import {A} from './lib';\nfunction run(): void { abstract class A {} new A(); A.make(); }", with("export class A { static make(): void {} }"), "A> A.make>"},
		{"inner class shadows local", "", "class A { static make(): void {} }\nfunction run(): void { class A {} new A(); A.make(); }", nil, "A> A.make>"},
		{"parameter property", "", "class A {\n  send(): void {}\n  constructor(private send: () => void) {}\n  run(): void { this.send(); }\n}", nil, "this.send>"},
		{"field", "", "class A {\n  send(): void {}\n  declare send: () => void;\n  run(): void { this.send(); }\n}", nil, "this.send>"},
		{"decorated class", "", "@dec\nclass A { static make(): void {} }\nfunction run(): void { A.make(); }", nil, "A.make>"},
		{"decorated method", "", "class A {\n  @dec() send(): void {}\n  run(): void { this.send(); }\n}", nil, "this.send>"},
		{"static on own line", "", "class A {\n  static\n  make(): void {}\n  run(): void { this.make(); }\n}", nil, "this.make>"},
	})
}

func TestResolveTypeScriptWrappedWrites(t *testing.T) {
	var cases []typeScriptCase
	for _, write := range []string{
		"(A as any).make = other;", "A!.make = other;", "(<any>A).make = other;",
		"(A satisfies object).make = other;", "(A.make as any) = other;", "A.make! = other;",
		"Object.assign(A as any, {make: other});", "(Object as any).assign(A, {make: other});",
		"[(A as any).make] = [other];",
	} {
		cases = append(cases, typeScriptCase{write, "", "class A { static make(): void {} }\n" + write +
			"\nfunction run(): void { A.make(); }", nil, "A.make>"})
	}
	cases = append(cases, typeScriptCase{"tsx construction", "main.tsx", "class A<T> {}\nfunction run() { new A<string>(); }", nil, "A>main.tsx:1"})
	for _, write := range []string{"(this as any).send = other;", "this!.send = other;", "(this.send as any) = other;"} {
		cases = append(cases, typeScriptCase{write, "", "class A {\n  send(): void {}\n  patch(): void { " + write +
			" }\n  run(): void { this.send(); }\n}", nil, "this.send>"})
	}
	for _, write := range []string{"(send as any) = other;", "send! = other;"} {
		cases = append(cases, typeScriptCase{write, "", "function send(): void {}\n" + write +
			"\nfunction run(): void { send(); }", nil, "send>"})
	}
	runTypeScriptCases(t, cases)
}

func TestTypeScriptOccurrencesOnlyGainTargets(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"main.ts": {Data: []byte("import {send} from './lib';\nexport {send as post} from './lib';\nexport * from './lib';\nfunction run(): void { send(); }")},
		"lib.ts":  {Data: []byte("export function send(): void {}")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{"send": 1, "post": 0, "*": 0} {
		refs := index.References(name)
		if len(refs) != want || slices.ContainsFunc(refs, func(r codeintel.Reference) bool { return r.Kind != "call" }) {
			t.Fatalf("%s references: %+v", name, refs)
		}
	}
}

func TestResolveTypeScriptRefresh(t *testing.T) {
	files := fstest.MapFS{
		"main.ts": {Data: []byte("import {send} from './pkg';\nfunction run(): void { send(); }")},
		"pkg.ts":  {Data: []byte("export * from './impl.js';")},
		"impl.ts": {Data: []byte("export function send(): void {}")},
	}
	repo := codeintel.NewRepositoryIndex(files)
	check := func(want string) {
		t.Helper()
		index, err := repo.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := typeScriptDestinations(index); got != want {
			t.Fatalf("destinations = %q; want %q", got, want)
		}
	}
	check("send>impl.ts:1")
	files["impl.ts"] = &fstest.MapFile{Data: []byte("\n\nexport function send(): void {}")}
	check("send>impl.ts:3")
	delete(files, "impl.ts")
	check("send>")
	files["impl.tsx"] = &fstest.MapFile{Data: []byte("export function send(): void {}")}
	check("send>impl.tsx:1")
	// A new competitor makes unchanged, cached importers ambiguous.
	files["impl.js"] = &fstest.MapFile{Data: []byte("export {};")}
	check("send>")
	delete(files, "impl.js")
	check("send>impl.tsx:1")
}
