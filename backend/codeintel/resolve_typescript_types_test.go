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

// typeDestinations lists each type use of the names, in source order, as
// "name>path:line", or "name>" when it has no destination.
func typeDestinations(index *codeintel.Index, names string) string {
	var refs []codeintel.Reference
	for _, name := range strings.Fields(names) {
		for _, ref := range index.References(name) {
			if ref.Kind == "type" && ref.Path == "main.ts" {
				refs = append(refs, ref)
			}
		}
	}
	slices.SortFunc(refs, func(a, b codeintel.Reference) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.Column - b.Column
	})
	var out []string
	for _, ref := range refs {
		target := ""
		if ref.Target != nil {
			target = fmt.Sprintf("%s:%d", ref.Target.Path, ref.Target.Line)
		}
		out = append(out, ref.Name+">"+target)
	}
	return strings.Join(out, " ")
}

func TestResolveTypeScriptTypeUses(t *testing.T) {
	lib := map[string]string{
		"lib.ts":    "export interface Opts {}\nexport type Mode = 'a';\nexport class Box<T> {}\nexport enum Level { Low }\nexport default interface Main {}",
		"barrel.ts": "export * from './lib';\nexport type {Opts as Config} from './lib';",
	}
	with := func(source string) map[string]string { return map[string]string{"lib.ts": source} }
	const use = "import {A} from './lib';\nlet a: A;"
	for _, tc := range []struct {
		name, main string
		files      map[string]string
		names      string
		want       string
	}{
		{"local declarations", "interface I {}\ntype T = I;\nclass C {}\nenum E { X }\nfunction f(a: I, b: T, c: C): E { return E.X; }", nil, "I T C E",
			"I>main.ts:1 I>main.ts:1 T>main.ts:2 C>main.ts:3 E>main.ts:4"},
		{"imported, type only, default", "import Main, {Opts, type Mode} from './lib';\nimport type {Box, Level} from './lib';\nlet a: Opts, b: Mode, c: Box<Opts>[], d: Level | Main;", lib, "Opts Mode Box Level Main",
			"Opts>lib.ts:1 Mode>lib.ts:2 Box>lib.ts:3 Opts>lib.ts:1 Level>lib.ts:4 Main>lib.ts:5"},
		{"qualified and barrel", "import * as api from './lib';\nimport {Config, Mode} from './barrel';\nlet a: api.Opts, b: Config, c: Mode, d: api.Nope, e: api.deep.Opts;", lib, "api.Opts Config Mode api.Nope api.deep.Opts",
			"api.Opts>lib.ts:1 Config>lib.ts:1 Mode>lib.ts:2 api.Nope> api.deep.Opts>"},
		{"heritage", "import {A, I} from './lib';\ninterface J extends I {}\nclass B extends A implements I, J {}", with("export class A {}\nexport interface I {}"), "A I J",
			"I>lib.ts:2 A>lib.ts:1 I>lib.ts:2 J>main.ts:2"},
		{"qualified base", "import * as api from './lib';\nlet a: api.I;\nclass B extends api.A implements api.I {}", with("export class A {}\nexport interface I {}"), "api.A api.I",
			"api.I>lib.ts:2 api.A>lib.ts:1 api.I>lib.ts:2"},
		{"base through type import", "import type {A} from './lib';\nclass B extends A {}\nlet a: A;", with("export class A {}"), "A", "A> A>lib.ts:1"},
		{"base shadowed", "import {A} from './lib';\nfunction f(A: any) { class B extends A {} }", with("export class A {}"), "A", "A>"},
		{"base is not a class", "interface A {}\nclass B extends A {}", nil, "A", "A>"},
		{"value and type share a name", "const A = 1;\ntype A = string;\nlet a: A;", nil, "A", "A>main.ts:2"},
		{"value only", "import {A} from './lib';\nlet a: A;", with("export const A = 1;"), "A", "A>"},
		{"type parameter shadows", "class T {}\nfunction f<T>(a: T): void {}\nlet b: T;", nil, "T", "T> T>"},
		{"infer and mapped shadow", "class K {}\ninterface U {}\ntype M = {[K in keyof U]: K};\ntype F<V> = V extends Array<infer U> ? U : never;", nil, "K U", "U> K> U>"},
		{"local declaration shadows", "import {A} from './lib';\nfunction f() { interface A {} let a: A; }", with("export interface A {}"), "A", "A>"},
		{"merged interfaces", use, with("export interface A {}\nexport interface A {}"), "A", "A>"},
		{"class interface merge", use, with("export class A {}\nexport interface A {}"), "A", "A>"},
		{"namespace merge", use, with("export class A {}\nexport namespace A {}"), "A", "A>"},
		{"declare", use, with("export declare class A {}"), "A", "A>"},
		{"declaration file", use, map[string]string{"lib.d.ts": "export interface A {}"}, "A", "A>"},
		{"unimported", "let a: A;", with("export interface A {}"), "A", "A>"},
		{"inside namespace", "interface A {}\nnamespace N { let a: A; }", nil, "A", "A>"},
		{"ambiguous wildcards", use, map[string]string{"lib.ts": "export * from './a';\nexport * from './b';", "a.ts": "export interface A {}", "b.ts": "export const A = 1;"}, "A", "A>"},
		{"unknown wildcard", use, map[string]string{"lib.ts": "export * from './a';\nexport * from 'pkg';", "a.ts": "export interface A {}"}, "A", "A>"},
		{"class expression shadows", "class A {}\nconst X = class A { m(a: A) {} };", nil, "A", "A>"},
		{"as const and satisfies", "interface A {}\nconst x = {} as const;\nconst y = {} satisfies A;\nconst z = <const>['a'];", nil, "A const", "A>main.ts:1"},
		{"export assignment", use, with("export interface A {}\nexport = A;"), "A", "A>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"main.ts": {Data: []byte(tc.main)}}
			for name, source := range tc.files {
				files[name] = &fstest.MapFile{Data: []byte(source)}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			if got := typeDestinations(index, tc.names); got != tc.want {
				t.Fatalf("types = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestResolveTypeScriptTypedReceivers(t *testing.T) {
	lib := map[string]string{"lib.ts": "export class C {\n  send(): void {}\n  static make(): void {}\n}"}
	const imp = "import {C} from './lib';\n"
	const hit, miss = "x.send>lib.ts:2", "x.send>"
	run := func(body string) string { return imp + "function run(" + body }
	runTypeScriptCases(t, []typeScriptCase{
		{"annotation", "", run("x: C) { x.send(); }"), lib, hit},
		{"type only annotation", "", "import type {C} from './lib';\nfunction run(x: C) { x.send(); }", lib, hit},
		{"qualified", "", "import * as api from './lib';\nfunction run(x: api.C) { x.send(); }", lib, hit},
		{"const new", "", run(") { const x = new C(); x.send(); }"), lib, "C>lib.ts:1 " + hit},
		{"annotated const", "", run(") { const x: C = make(); x.send(); }"), lib, "make> " + hit},
		{"module const", "", imp + "const x = new C();\nfunction run() { x.send(); }", lib, hit},
		{"same name in siblings", "", imp + "function other(x: number) {}\nfunction run(x: C) { x.send(); }", lib, hit},
		{"fields", "", imp + "class A {\n  b: C;\n  constructor(private a: C, b: C) { this.b = b; }\n  run() { this.a.send(); this.b.send(); }\n}", lib, "this.a.send>lib.ts:2 this.b.send>lib.ts:2"},
		{"type only new", "", "import type {C} from './lib';\nfunction run() { const x = new C(); x.send(); }", lib, "C> " + miss},
		{"let new", "", run(") { let x = new C(); x.send(); }"), lib, "C>lib.ts:1 " + miss},
		{"union", "", run("x: C | null) { x.send(); }"), lib, miss},
		{"intersection", "", run("x: C & D) { x.send(); }"), lib, miss},
		{"array", "", run("x: C[]) { x.send(); }"), lib, miss},
		{"generic", "", run("x: C<string>) { x.send(); }"), lib, miss},
		{"optional parameter", "", run("x?: C) { x.send(); }"), lib, miss},
		{"optional chain", "", run("x: C) { x?.send(); }"), lib, miss},
		{"static is not instance", "", run("x: C) { x.make(); }"), lib, "x.make>"},
		{"reassigned", "", run("x: C) { x = other(); x.send(); }"), lib, "other> " + miss},
		{"shadowed", "", run("x: C) { [1].forEach(x => x.send()); }"), lib, miss},
		{"destructured shadow", "", run("x: C) { { const {x} = other; x.send(); } }"), lib, miss},
		{"catch shadow", "", run("x: C) { try {} catch (x) { x.send(); } }"), lib, miss},
		{"signature parameter", "", run("x: number, f: (x: C) => void) { x.send(); }"), lib, miss},
		{"member replaced", "", run("x: C) { x.send = other; x.send(); }"), lib, miss},
		{"type parameter", "", imp + "function run<C>(x: C) { x.send(); }", lib, miss},
		{"interface", "", "interface C { send(): void }\nfunction run(x: C) { x.send(); }", nil, miss},
		{"inherited", "", "class B { send() {} }\nclass C extends B {}\nfunction run(x: C) { x.send(); }", nil, miss},
		{"abstract", "", "abstract class C { send() {} }\nfunction run(x: C) { x.send(); }", nil, miss},
		{"declaration merge", "", "class C { send() {} }\ninterface C {}\nfunction run(x: C) { x.send(); }", nil, miss},
		{"inferred", "", run(") { const x = make(); x.send(); }"), lib, "make> " + miss},
		{"field rewritten", "", imp + "class A {\n  a: C;\n  set(v) { this.a = v; }\n  run() { this.a.send(); }\n}", lib, "this.a.send>"},
		{"field missing or static", "", imp + "class A {\n  static a: C;\n  run() { this.a.send(); this.b.send(); }\n}", lib, "this.a.send> this.b.send>"},
		{"declare const", "", imp + "declare const x: C;\nfunction run() { x.send(); }", lib, miss},
		{"loop shadow of module const", "", imp + "const x = new C();\nfunction run() { for (const x of list) x.send(); }", lib, miss},
		{"eval", "", run("x: C) { eval(''); x.send(); }"), lib, "eval> " + miss},
	})
}

func TestResolveTypeScriptTypesRefresh(t *testing.T) {
	files := fstest.MapFS{
		"main.ts": {Data: []byte("import {C} from './pkg';\nfunction run(x: C) { x.send(); }")},
		"pkg.ts":  {Data: []byte("export * from './impl';")},
		"impl.ts": {Data: []byte("export class C { send() {} }")},
	}
	repo := codeintel.NewRepositoryIndex(files)
	check := func(call, types string) {
		t.Helper()
		index, err := repo.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := typeScriptDestinations(index); got != call {
			t.Fatalf("call = %q; want %q", got, call)
		}
		if got := typeDestinations(index, "C"); got != types {
			t.Fatalf("types = %q; want %q", got, types)
		}
	}
	check("x.send>impl.ts:1", "C>impl.ts:1")
	files["impl.ts"] = &fstest.MapFile{Data: []byte("\n\nexport class C { send() {} }")}
	check("x.send>impl.ts:3", "C>impl.ts:3")
	delete(files, "impl.ts")
	check("x.send>", "C>")
	files["impl.tsx"] = &fstest.MapFile{Data: []byte("export class C { send() {} }")}
	check("x.send>impl.tsx:1", "C>impl.tsx:1")
	files["impl.js"] = &fstest.MapFile{Data: []byte("export {};")}
	check("x.send>", "C>")
}
