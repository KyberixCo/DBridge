//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"oramcp/backend/codeintel"
)

func TestResolveTypeScriptNarrowedReceivers(t *testing.T) {
	const classes = "class A { m(): void {} }\nclass B extends A { m(): void {} }\n"
	run := func(body string) string { return classes + "function run(x: A) { " + body + " }" }
	field := func(body string) string {
		return classes + "class H {\n  x: A;\n  run() { " + body + " }\n}"
	}
	runTypeScriptCases(t, []typeScriptCase{
		{"if", "", run("if (x instanceof B) { x.m(); }"), nil, "x.m>"},
		{"early return", "", run("if (!(x instanceof B)) return; x.m();"), nil, "x.m>"},
		{"ternary", "", run("x instanceof B ? x.m() : 0;"), nil, "x.m>"},
		{"and", "", run("x instanceof B && x.m();"), nil, "x.m>"},
		{"switch true", "", run("switch (true) { case x instanceof B: x.m(); }"), nil, "x.m>"},
		{"wrapped operand", "", run("if ((x as A) instanceof B) x.m();"), nil, "x.m>"},
		{"closure", "", run("if (x instanceof B) [1].forEach(() => x.m());"), nil, "x.m>"},
		{"top level", "", classes + "const x: A = make();\nif (x instanceof B) { function run() { x.m(); } }", nil, "x.m>"},
		{"constructor", "", run("if (x.constructor === B) x.m();"), nil, "x.m>"},
		{"constructor switch", "", run("switch (x.constructor) { case B: x.m(); }"), nil, "x.m>"},
		{"field", "", field("if (this.x instanceof B) this.x.m();"), nil, "this.x.m>"},
		{"field constructor", "", field("if (this.x.constructor === B) this.x.m();"), nil, "this.x.m>"},
		{"this", "", classes + "class H extends A {\n  m() {}\n  run() { if (this instanceof B) this.m(); }\n}", nil, "this.m>"},
		{"this narrows field", "", field("if (this instanceof B) this.x.m();"), nil, "this.x.m>"},
		{"other function", "", classes + "function other(x: A) { x instanceof B; }\nfunction run(x: A) { x.m(); }", nil, "x.m>main.ts:1"},
		{"other receiver", "", run("if (y instanceof B) x.m();"), nil, "x.m>main.ts:1"},
		{"this parameter", "", "class B { m() {} }\nclass H {\n  m() {}\n  run(this: B) { this.m(); }\n}", nil, "this.m>"},
		{"this parameter arrow", "", "class B { m() {} }\nclass H {\n  m() {}\n  run(this: B) { [1].forEach(() => this.m()); }\n}", nil, "this.m>"},
		{"static this parameter", "", "class B { static m() {} }\nclass H {\n  static m() {}\n  static run(this: typeof B) { this.m(); }\n}", nil, "this.m>"},
		{"this parameter field", "", "class B { m() {} }\nclass H {\n  a: B;\n  run(this: {a: H}) { this.a.m(); }\n  m() {}\n}", nil, "this.a.m>"},
	})
}

func TestResolveTypeScriptNamespaceAndBaseKeepCalls(t *testing.T) {
	lib := map[string]string{"lib.ts": "export class C { static make(): void {} }\nexport interface I {}\nexport function fn(): void {}"}
	const ns = "import * as api from './lib';\n"
	const named = "import {C} from './lib';\n"
	runTypeScriptCases(t, []typeScriptCase{
		{"type qualifier", "", ns + "function run(a: api.I) { api.fn(); }", lib, "api.fn>lib.ts:3"},
		{"heritage types", "", ns + "class B implements api.I {}\ninterface J extends api.I {}\nfunction run() { api.fn(); }", lib, "api.fn>lib.ts:3"},
		{"class base", "", ns + "class B extends api.C {}\nfunction run() { api.fn(); new api.C(); api.C.make(); }", lib, "api.fn>lib.ts:3 api.C>lib.ts:1 api.C.make>lib.ts:1"},
		{"named base", "", named + "class B extends C {}\nfunction run() { new C(); C.make(); }", lib, "C>lib.ts:1 C.make>lib.ts:1"},
		{"shadowed base still blocks", "", named + "function f(C) { class B extends C {} }\nfunction run(C) { new C(); C.make(); }", lib, "C> C.make>"},
		{"javascript namespace base unchanged", "main.js", "import * as api from './lib.js';\nclass B extends api.C {}\nfunction run() { api.fn(); }",
			map[string]string{"lib.js": "export class C {}\nexport function fn() {}"}, "api.fn>"},
		{"javascript named base unchanged", "main.js", "import {C} from './lib.js';\nclass B extends C {}\nfunction run() { new C(); }",
			map[string]string{"lib.js": "export class C {}"}, "C>"},
	})
}

func TestResolveTypeScriptFieldReceiversScale(t *testing.T) {
	const size = 4000
	var source strings.Builder
	source.WriteString("class C { m() {} }\nclass H {\n")
	for n := range size {
		fmt.Fprintf(&source, "  f%d: C;\n  g%d() { this.f%d.m(); }\n", n, n, n)
	}
	source.WriteString("}\n")
	start := time.Now()
	index, err := codeintel.Build(t.Context(), fstest.MapFS{"main.ts": {Data: []byte(source.String())}})
	if err != nil {
		t.Fatal(err)
	}
	// Rescanning the class for each call takes about 30s; one pass takes well
	// under a second, so the bound leaves room for slow or instrumented runs.
	if elapsed := time.Since(start); elapsed > 12*time.Second {
		t.Fatalf("indexing took %v", elapsed)
	}
	last := index.Calls(fmt.Sprintf("g%d", size-1))
	if len(last) != 1 || last[0].Target == nil || last[0].Target.Line != 1 {
		t.Fatalf("calls: %+v", last)
	}
}
