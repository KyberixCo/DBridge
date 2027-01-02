package codeintel_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"oramcp/backend/codeintel"
)

type goFiles map[string]string

func (f goFiles) mapFS() fstest.MapFS {
	out := fstest.MapFS{}
	for name, body := range f {
		out[name] = &fstest.MapFile{Data: []byte(body)}
	}
	return out
}

func goDestinations(refs []codeintel.Reference, file, kind string) []string {
	var out []string
	for _, ref := range refs {
		if ref.Path != file || ref.Kind != kind {
			continue
		}
		destination := ""
		if t := ref.Target; t != nil {
			destination = fmt.Sprintf("%s:%d %s %s", t.Path, t.Line, t.Kind, t.Name)
		}
		out = append(out, destination)
	}
	return out
}

// goCase expects every occurrence of each "name" (calls) or "type:name" (type
// uses) in main.go, or in the file named by from, to have the destination.
type goCase struct {
	name  string
	from  string
	files goFiles
	want  map[string]string
}

func runGoCases(t *testing.T, cases []goCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from := tc.from
			if from == "" {
				from = "main.go"
				if _, root := tc.files[from]; !root {
					from = "p/main.go"
				}
			}
			index, err := codeintel.Build(t.Context(), tc.files.mapFS())
			if err != nil {
				t.Fatal(err)
			}
			for key, want := range tc.want {
				name, kind := key, "call"
				if rest, ok := strings.CutPrefix(key, "type:"); ok {
					name, kind = rest, "type"
				}
				got := goDestinations(index.References(name), from, kind)
				if len(got) == 0 || slices.ContainsFunc(got, func(d string) bool { return d != want }) {
					t.Errorf("%s: destinations %q; want %q", key, got, want)
				}
			}
		})
	}
}

func TestResolveGoPackageFunctions(t *testing.T) {
	const f = "p/f.go:2 function F"
	const def = "package p\nfunc F() {}"
	body := func(code string) goFiles {
		return goFiles{"p/main.go": "package p\n" + code, "p/f.go": def}
	}
	cases := []goCase{
		{name: "same package other file", files: body("func run() { F(); (F)() }"), want: map[string]string{"F": f}},
		{name: "package value", files: body("var v = F()"), want: map[string]string{"F": f}},
		{name: "before shadow", files: body("func run() { F(); F := 1; _ = F }"), want: map[string]string{"F": f}},
		{name: "after inner scope", files: body("func run() { if true { F := 1; _ = F }; { var F int; _ = F }; F() }"), want: map[string]string{"F": f}},
		{name: "label does not shadow", files: body("func run() {\nF:\n for { F(); break F } }"), want: map[string]string{"F": f}},
		{name: "field and method names do not shadow", files: body("type S struct{ F int }\nfunc (S) F() {}\nfunc run() { F() }"), want: map[string]string{"F": f}},
		{name: "generic function", files: goFiles{"p/main.go": "package p\nfunc run() { G[int](); H[int, string](); G(1) }", "p/g.go": "package p\nfunc G[T any](...T) {}\nfunc H[A, B any]() {}"},
			want: map[string]string{"G": "p/g.go:2 function G", "H": "p/g.go:3 function H"}},
		{name: "duplicate declaration", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/a.go": def, "p/b.go": def}, want: map[string]string{"F": ""}},
		{name: "conflicting variable", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/a.go": def, "p/b.go": "package p\nvar F = 1"}, want: map[string]string{"F": ""}},
		{name: "variable is not a function", files: goFiles{"p/main.go": "package p\nvar F func()\nfunc run() { F() }"}, want: map[string]string{"F": ""}},
		{name: "other directory", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "q/f.go": def}, want: map[string]string{"F": ""}},
		{name: "other package clause", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/f.go": "package other\nfunc F() {}"}, want: map[string]string{"F": ""}},
		{name: "test declaration invisible to production", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/f_test.go": def}, want: map[string]string{"F": ""}},
		{name: "internal test sees package", from: "p/f_test.go", files: goFiles{"p/f.go": def, "p/f_test.go": "package p\nfunc run() { F(); helper() }\nfunc helper() {}"},
			want: map[string]string{"F": f, "helper": "p/f_test.go:3 function helper"}},
		{name: "external test package is separate", from: "p/f_test.go", files: goFiles{"p/f.go": def, "p/f_test.go": "package p_test\nfunc run() { F() }"}, want: map[string]string{"F": ""}},
		{name: "dot import", files: body("import . \"fmt\"\nfunc run() { F() }"), want: map[string]string{"F": ""}},
		{name: "blank import", files: body("import _ \"fmt\"\nfunc run() { F() }"), want: map[string]string{"F": f}},
		{name: "parse error in caller", files: body("func run() { F() }\nfunc ("), want: map[string]string{"F": ""}},
		{name: "parse error in declaration", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/f.go": "package p\nfunc F() {}\nfunc ("}, want: map[string]string{"F": ""}},
		{name: "oversized sibling may hide duplicates", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/f.go": def, "p/big.go": "package p\n" + strings.Repeat("\n", 1<<20)}, want: map[string]string{"F": ""}},
		{name: "underscore file is ignored by go", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/_f.go": def}, want: map[string]string{"F": ""}},
		{name: "testdata has its own directory", from: "p/testdata/main.go", files: goFiles{"p/testdata/main.go": "package p\nfunc run() { F() }", "p/f.go": def}, want: map[string]string{"F": ""}},
	}
	for name, code := range map[string]string{
		"parameter":        "func run(F func()) { F() }",
		"result":           "func run() (F func()) { F(); return }",
		"receiver":         "type S func()\nfunc (F S) run() { F() }",
		"short variable":   "func run() { F := func() {}; F() }",
		"var":              "func run() { var F func(); F() }",
		"const":            "func run() { const F = 1; F() }",
		"local type":       "func run() { type F int; _ = F(1) }",
		"range":            "func run(x []func()) { for _, F := range x { F() } }",
		"type switch":      "func run(x any) { switch F := x.(type) { case func(): F() } }",
		"type parameter":   "func run[F ~func()](x F) { _ = F(x) }",
		"closure param":    "func run() { _ = func(F func()) { F() } }",
		"closure capture":  "func run(F func()) { _ = func() { F() } }",
		"if init":          "func run() { if F := func() {}; true { F() } else { F() } }",
		"for init":         "func run() { for F := func() {}; ; { F() } }",
		"switch init":      "func run() { switch F := func() {}; { default: F() } }",
		"case local":       "func run() { switch { default: F := func() {}; F() } }",
		"select receive":   "func run(c chan func()) { select { case F := <-c: F() } }",
		"package closure":  "var v = func(F func()) { F() }",
		"generic receiver": "type S[T any] struct{}\nfunc (S[F]) run() { _ = F(nil) }",
	} {
		cases = append(cases, goCase{name: "shadowed by " + name, files: body(code), want: map[string]string{"F": ""}})
	}
	runGoCases(t, cases)
}

func TestResolveGoImportedFunctions(t *testing.T) {
	const mod = "module example.com/app // main\n\ngo 1.22\n"
	const lib = "package store\nfunc Open() {}\nfunc hidden() {}"
	const open = "lib/store.go:2 function Open"
	files := func(main string, extra ...string) goFiles {
		out := goFiles{"go.mod": mod, "lib/store.go": lib, "main.go": "package main\n" + main}
		for i := 0; i+1 < len(extra); i += 2 {
			out[extra[i]] = extra[i+1]
		}
		return out
	}
	const run = "import \"example.com/app/lib\"\nfunc run() { store.Open() }"
	unresolved := map[string]string{"store.Open": ""}
	resolved := map[string]string{"store.Open": open}
	runGoCases(t, []goCase{
		{name: "package clause names the import", files: files(run), want: resolved},
		{name: "directory name is not the default name", files: files("import \"example.com/app/lib\"\nfunc run() { lib.Open() }"), want: map[string]string{"lib.Open": ""}},
		{name: "alias", files: files("import s \"example.com/app/lib\"\nfunc run() { s.Open(); store.Open() }"), want: map[string]string{"s.Open": open, "store.Open": ""}},
		{name: "quoted module and block", files: files(run, "go.mod", "module (\n\t\"example.com/app\"\n)\n"), want: resolved},
		{name: "module root package", files: goFiles{"go.mod": mod, "a.go": "package app\nfunc Open() {}", "cmd/main.go": "package main\nimport \"example.com/app\"\nfunc run() { app.Open() }"}, from: "cmd/main.go", want: map[string]string{"app.Open": "a.go:2 function Open"}},
		{name: "unexported", files: files("import \"example.com/app/lib\"\nfunc run() { store.hidden() }"), want: map[string]string{"store.hidden": ""}},
		{name: "alias shadowed by local", files: files("import \"example.com/app/lib\"\nfunc run(store int) { store.Open() }"), want: unresolved},
		{name: "external module", files: files("import \"example.com/other/lib\"\nfunc run() { store.Open() }"), want: unresolved},
		{name: "module prefix is not a path prefix", files: files("import \"example.com/appx/lib\"\nfunc run() { store.Open() }"), want: unresolved},
		{name: "no go.mod", files: goFiles{"lib/store.go": lib, "main.go": "package main\n" + run}, want: unresolved},
		{name: "dot import leaves qualified calls", files: files("import . \"fmt\"\n" + run), want: resolved},
		{name: "blank import", files: files("import _ \"example.com/app/lib\"\nfunc run() { store.Open() }"), want: unresolved},
		{name: "duplicate import names", files: files("import (\n\"example.com/app/lib\"\n\"example.com/app/other\"\n)\nfunc run() { store.Open() }", "other/a.go", "package store"), want: unresolved},
		{name: "duplicate declaration", files: files(run, "lib/again.go", lib), want: unresolved},
		{name: "two importable packages", files: files(run, "lib/x.go", "package x"), want: unresolved},
		{name: "ignored main generator", files: files(run, "lib/gen.go", "//go:build ignore\n\npackage main\nfunc Open() {}"), want: resolved},
		{name: "test-only export", files: files("import \"example.com/app/lib\"\nfunc run() { store.Only() }", "lib/x_test.go", "package store\nfunc Only() {}"), want: map[string]string{"store.Only": ""}},
		{name: "external test imports its package", from: "lib/store_test.go", files: files("", "lib/store_test.go", "package store_test\nimport \"example.com/app/lib\"\nfunc run() { store.Open() }"), want: resolved},
		{name: "nested module", files: files(run, "lib/go.mod", "module example.com/app/lib\n"), want: unresolved},
		{name: "another module by its path", files: files("import \"example.com/tool\"\nfunc run() { tool.Open() }", "tool/go.mod", "module example.com/tool\n", "tool/a.go", "package tool\nfunc Open() {}"), want: map[string]string{"tool.Open": ""}},
		{name: "nearest module of the importer", from: "tool/cmd/a.go", files: files("", "tool/go.mod", "module example.com/tool\n", "tool/lib/a.go", "package store\nfunc Open() {}",
			"tool/cmd/a.go", "package main\nimport \"example.com/tool/lib\"\nfunc run() { store.Open() }"), want: map[string]string{"store.Open": "tool/lib/a.go:2 function Open"}},
		{name: "unreadable module file", files: files(run, "go.mod", "go 1.22\n"), want: unresolved},
		{name: "vendored path", files: files("import \"example.com/app/vendor/lib\"\nfunc run() { store.Open() }", "vendor/lib/a.go", lib), want: unresolved},
		{name: "testdata import", files: files("import \"example.com/app/testdata/lib\"\nfunc run() { store.Open() }", "testdata/lib/a.go", lib), want: unresolved},
	})
}

func TestResolveGoMethods(t *testing.T) {
	const types = "package p\ntype T struct{}\nfunc (t *T) M() {}\ntype L[K any] struct{}\nfunc (L[K]) M() {}"
	const m, generic = "p/t.go:3 method M", "p/t.go:5 method M"
	body := func(code string) goFiles { return goFiles{"p/main.go": "package p\n" + code, "p/t.go": types} }
	var cases []goCase
	for name, code := range map[string]string{
		"receiver":          "func (x T) run() { x.M() }",
		"parameter":         "func run(x T) { x.M() }",
		"pointer parameter": "func run(x *T) { x.M() }",
		"result":            "func run() (x T) { x.M(); return }",
		"var":               "func run() { var x T; x.M() }",
		"var pointer":       "func run() { var x *T; x.M() }",
		"composite":         "func run() { x := T{}; x.M() }",
		"address":           "func run() { x := &T{}; x.M() }",
		"multiple":          "func run() { y, x := 1, T{}; _ = y; x.M() }",
		"redeclared":        "func run(x T) { x, y := T{}, 1; _ = y; x.M() }",
		"closure capture":   "func run() { x := T{}; _ = func() { x.M() } }",
		"closure param":     "var v = func(x T) { x.M() }",
	} {
		cases = append(cases, goCase{name: name, files: body(code), want: map[string]string{"x.M": m}})
	}
	cases = append(cases,
		goCase{name: "generic receiver type", files: body("func run(x L[int]) { x.M(); y := &L[string]{}; y.M() }"), want: map[string]string{"x.M": generic, "y.M": generic}},
		goCase{name: "from call", files: body("func make_() T { return T{} }\nfunc run() { x := make_(); x.M() }"), want: map[string]string{"x.M": m}},
		goCase{name: "inner scope restores", files: body("func run(x T) { { x := L[int]{}; _ = x }; x.M() }"), want: map[string]string{"x.M": m}},
	)
	for name, code := range map[string]string{
		"copied":                "func run(y T) { x := y; x.M() }",
		"range":                 "func run(y []T) { for _, x := range y { x.M() } }",
		"type switch":           "func run(y any) { switch x := y.(type) { case T: x.M() } }",
		"var value":             "func run() { var x = T{}; x.M() }",
		"package variable":      "var x T\nfunc run() { x.M() }",
		"interface":             "type I interface{ M() }\nfunc run(x I) { x.M() }",
		"anonymous interface":   "func run(x interface{ M() }) { x.M() }",
		"type parameter":        "func run[T interface{ M() }](x T) { x.M() }",
		"shadowed type":         "func run() { type T struct{}; var x T; x.M() }",
		"double pointer":        "func run(x **T) { x.M() }",
		"slice":                 "func run(x []T) { x.M() }",
		"variadic":              "func run(x ...T) { x.M() }",
		"promoted":              "type S struct{ T }\nfunc run(x S) { x.M() }",
		"embedded pointer":      "type S struct{ *T }\nfunc run(x S) { x.M() }",
		"alias type":            "type A = T\nfunc run(x A) { x.M() }",
		"defined type":          "type D T\nfunc run(x D) { x.M() }",
		"field func":            "type S struct{ M func() }\nfunc run(x S) { x.M() }",
		"shadowed by interface": "func run(x T) { var y interface{ M() }; { x := y; x.M() } }",
		"dot import":            "import . \"fmt\"\nfunc run(x T) { x.M() }",
	} {
		cases = append(cases, goCase{name: name, files: body(code), want: map[string]string{"x.M": ""}})
	}
	const imported = "package store\ntype DB struct{}\nfunc (DB) Get() {}\nfunc (DB) get() {}\ntype db struct{}\nfunc (db) Get() {}"
	remote := func(code string) goFiles {
		return goFiles{"go.mod": "module m\n", "lib/s.go": imported, "main.go": "package main\nimport \"m/lib\"\n" + code}
	}
	const get = "lib/s.go:3 method Get"
	cases = append(cases,
		goCase{name: "imported type", files: remote("func run(x *store.DB) { x.Get(); y := store.DB{}; y.Get() }"), want: map[string]string{"x.Get": get, "y.Get": get}},
		goCase{name: "imported unexported method", files: remote("func run(x store.DB) { x.get() }"), want: map[string]string{"x.get": ""}},
		goCase{name: "imported unexported type", files: remote("func run(x store.db) { x.Get() }"), want: map[string]string{"x.Get": ""}},
		goCase{name: "duplicate method", files: goFiles{"p/main.go": "package p\nfunc run(x T) { x.M() }", "p/t.go": types, "p/u.go": "package p\nfunc (T) M() {}"}, want: map[string]string{"x.M": ""}},
		goCase{name: "duplicate type", files: goFiles{"p/main.go": "package p\nfunc run(x T) { x.M() }", "p/t.go": types, "p/u.go": "package p\ntype T int"}, want: map[string]string{"x.M": ""}},
		goCase{name: "duplicate init is not callable", files: goFiles{"main.go": "package main\nfunc init() {}\nfunc init() {}\nfunc run() { init() }"}, want: map[string]string{"init": ""}},
	)
	runGoCases(t, cases)
}

func TestResolveGoTypeUses(t *testing.T) {
	const types = "package p\ntype T struct{}\ntype I interface{}"
	const typ = "p/t.go:2 type T"
	body := func(code string) goFiles { return goFiles{"p/main.go": "package p\n" + code, "p/t.go": types} }
	var cases []goCase
	for name, code := range map[string]string{
		"package var":    "var v T",
		"param pointer":  "func run(*T) {}",
		"result":         "func run() (x []T) { return }",
		"receiver":       "func (T) run() {}",
		"field":          "type S struct{ a, b map[string]chan T }",
		"embedded":       "type S struct{ *T }",
		"func type":      "type F func(T) T",
		"composite":      "var v = []T{}",
		"assertion":      "func run(x any) { _ = x.(T) }",
		"type switch":    "func run(x any) { switch x.(type) { case *T: } }",
		"builtin new":    "func run() { _ = new(T); _ = make([]T, 0) }",
		"constraint":     "func run[K T | int]() {}",
		"type argument":  "type L[K any] int\nvar v L[T]",
		"array":          "var v [4]T",
		"interface sig":  "type J interface{ f(T) }",
		"local variable": "func run() { var x T; _ = x }",
	} {
		cases = append(cases, goCase{name: name, files: body(code), want: map[string]string{"type:T": typ}})
	}
	for name, code := range map[string]string{
		"local type":        "func run() { type T int; var x T; _ = x }",
		"type parameter":    "func run[T any](x T) {}",
		"generic type":      "type S[T any] struct{ v T }",
		"method of generic": "type S[K any] int\nfunc (S[T]) run(x T) {}",
		"dot import":        "import . \"fmt\"\nvar v T",
		"parse error":       "var v T\nfunc (",
	} {
		cases = append(cases, goCase{name: "unresolved " + name, files: body(code), want: map[string]string{"type:T": ""}})
	}
	cases = append(cases,
		goCase{name: "imported", files: goFiles{"go.mod": "module m\n", "lib/s.go": "package store\ntype DB struct{}\ntype db int", "main.go": "package main\nimport \"m/lib\"\nvar a store.DB\nvar b store.db"},
			want: map[string]string{"type:store.DB": "lib/s.go:2 type DB", "type:store.db": ""}},
		goCase{name: "duplicate", files: goFiles{"p/main.go": "package p\nvar v T", "p/t.go": types, "p/u.go": types}, want: map[string]string{"type:T": ""}},
	)
	runGoCases(t, cases)
}

func TestRefreshGoTargets(t *testing.T) {
	const main = "package main\nimport \"m/lib\"\nfunc run() { var x store.DB; x.Get(); store.Open() }"
	const lib = "package store\ntype DB struct{}\nfunc (DB) Get() {}\nfunc Open() {}"
	files := fstest.MapFS{"main.go": {Data: []byte(main)}, "lib/s.go": {Data: []byte(lib)}, "go.mod": {Data: []byte("module m\n")}}
	cache := codeintel.NewRepositoryIndex(files)
	for _, step := range []struct {
		name, lib, module string
		line              int
	}{
		{"initial", lib, "module m\n", 3},
		{"moved", "\n" + lib, "module m\n", 4},
		{"disappeared", "", "module m\n", 0},
		{"returned", lib, "module m\n", 3},
		{"module renamed", lib, "module renamed\n", 0},
		{"module removed", lib, "", 0},
		{"module restored", lib, "module m\n", 3},
	} {
		delete(files, "lib/s.go")
		delete(files, "go.mod")
		if step.lib != "" {
			files["lib/s.go"] = &fstest.MapFile{Data: []byte(step.lib)}
		}
		if step.module != "" {
			files["go.mod"] = &fstest.MapFile{Data: []byte(step.module)}
		}
		index, err := cache.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var get, open string
		if step.line != 0 {
			get = fmt.Sprintf("lib/s.go:%d method Get", step.line)
			open = fmt.Sprintf("lib/s.go:%d function Open", step.line+1)
		}
		calls := index.Calls("run")
		if got := goDestinations(calls, "main.go", "call"); !slices.Equal(got, []string{get, open}) {
			t.Fatalf("%s: %q", step.name, got)
		}
	}
}

// Type uses are additive: existing call occurrences keep names, order and callers.
func TestGoOccurrencesAreAdditive(t *testing.T) {
	index, err := codeintel.Build(t.Context(), goFiles{"main.go": "package main\nfunc run(a []int) { a[first()] = second(third()) }\nfunc first() int { return 0 }"}.mapFS())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, call := range index.Calls("run") {
		names = append(names, call.Name)
	}
	if !slices.Equal(names, []string{"first", "second", "third"}) || len(index.References("")) != 0 || len(index.References("int")) != 0 {
		t.Fatalf("occurrences: %q %+v", names, index.References(""))
	}
}

// A constrained declaration may not be part of the build of its user.
func TestResolveGoBuildConstraints(t *testing.T) {
	const main = "package p\ntype Base struct{}\nfunc (Base) Close() {}\ntype E struct{ Base }\nfunc run(e E) { min(1, 2); print(); e.Close() }"
	unresolved := map[string]string{"min": "", "print": "", "e.Close": ""}
	cases := []goCase{
		{name: "filename and build line", files: goFiles{"p/main.go": main,
			"p/min_windows.go": "package p\nfunc min(a, b int) int { return a }\nfunc (E) Close() {}",
			"p/gen.go":         "//go:build ignore\n\npackage p\nfunc print() {}"}, want: unresolved},
	}
	for name, file := range map[string][2]string{
		"go:build":      {"p/f.go", "//go:build integration\n\npackage p\n"},
		"plus build":    {"p/f.go", "// +build integration\n\npackage p\n"},
		"arch suffix":   {"p/f_arm64.go", "package p\n"},
		"os and arch":   {"p/f_linux_amd64.go", "package p\n"},
		"broken line":   {"p/f.go", "//go:build (\n\npackage p\n"},
		"test of linux": {"p/f_linux_test.go", "package p\n"},
	} {
		cases = append(cases, goCase{name: name, files: goFiles{"p/main.go": "package p\nfunc run() { F() }", file[0]: file[1] + "func F() {}"}, want: map[string]string{"F": ""}})
	}
	const tagged = "//go:build integration\n\npackage p\n"
	cases = append(cases,
		goCase{name: "same build line", files: goFiles{"p/main.go": tagged + "func run() { F() }", "p/f.go": tagged + "func F() {}"}, want: map[string]string{"F": "p/f.go:4 function F"}},
		goCase{name: "same suffix", files: goFiles{"p/main_linux.go": "package p\nfunc run() { F() }", "p/f_linux.go": "package p\nfunc F() {}"}, from: "p/main_linux.go", want: map[string]string{"F": "p/f_linux.go:2 function F"}},
		goCase{name: "different suffix", files: goFiles{"p/main_darwin.go": "package p\nfunc run() { F() }", "p/f_linux.go": "package p\nfunc F() {}"}, from: "p/main_darwin.go", want: map[string]string{"F": ""}},
		goCase{name: "constrained user of common code", files: goFiles{"p/main_linux.go": "package p\nfunc run() { F() }", "p/f.go": "package p\nfunc F() {}"}, from: "p/main_linux.go", want: map[string]string{"F": "p/f.go:2 function F"}},
		goCase{name: "not a suffix without prefix", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/linux.go": "package p\nfunc F() {}"}, want: map[string]string{"F": "p/linux.go:2 function F"}},
		goCase{name: "comment after package", files: goFiles{"p/main.go": "package p\nfunc run() { F() }", "p/f.go": "package p\n//go:build ignore\nfunc F() {}"}, want: map[string]string{"F": "p/f.go:3 function F"}},
		goCase{name: "imported", files: goFiles{"go.mod": "module m\n", "lib/f_windows.go": "package lib\nfunc F() {}", "main.go": "package main\nimport \"m/lib\"\nfunc run() { lib.F() }"}, want: map[string]string{"lib.F": ""}},
	)
	runGoCases(t, cases)
}

func TestResolveGoAliasReceivers(t *testing.T) {
	const main = "package p\nfunc run(x T) { x.M() }"
	const types = "package p\ntype T struct{}"
	runGoCases(t, []goCase{
		{name: "one per platform", files: goFiles{"p/main.go": main, "p/t.go": types,
			"p/m_linux.go": "package p\nfunc (T) M() {}", "p/m_darwin.go": "package p\ntype A = T\nfunc (A) M() {}"}, want: map[string]string{"x.M": ""}},
		{name: "duplicate through alias chain", files: goFiles{"p/main.go": main, "p/t.go": types + "\ntype A = T\ntype B = A\nfunc (B) M() {}", "p/u.go": "package p\nfunc (T) M() {}"}, want: map[string]string{"x.M": ""}},
		{name: "only through alias", files: goFiles{"p/main.go": main, "p/t.go": types + "\ntype A = T\nfunc (*A) M() {}"}, want: map[string]string{"x.M": "p/t.go:4 method M"}},
		{name: "alias differs per platform", files: goFiles{"p/main.go": main, "p/t.go": types + "\ntype U struct{}\nfunc (A) M() {}", "p/a_linux.go": "package p\ntype A = T", "p/a_darwin.go": "package p\ntype A = U"}, want: map[string]string{"x.M": ""}},
		{name: "alias cycle", files: goFiles{"p/main.go": main, "p/t.go": types + "\ntype A = B\ntype B = A\nfunc (A) M() {}"}, want: map[string]string{"x.M": ""}},
	})
}

// Import matching is precomputed, so queries do not grow with imports x calls.
func TestGoQueryTimeWithManyImports(t *testing.T) {
	var source strings.Builder
	source.WriteString("package main\nimport (\n")
	for i := range 4000 {
		fmt.Fprintf(&source, "a%d \"m/lib\"\n", i)
	}
	source.WriteString(")\nfunc run() {\n" + strings.Repeat("a0.F()\n", 40000) + "}")
	index, err := codeintel.Build(t.Context(), goFiles{"go.mod": "module m\n", "lib/f.go": "package lib\nfunc F() {}", "main.go": source.String()}.mapFS())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	calls := index.Calls("run")
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("query took %s", took)
	}
	if len(calls) != 40000 || calls[0].Target == nil {
		t.Fatalf("calls: %d %+v", len(calls), calls[:1])
	}
}
