//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

// jsClassSource is the shared class module: constructor line 1, static make
// line 2, instance run line 3.
const jsClassSource = "class Job {\n static make() {}\n run() {}\n}\n"

type jsClassCase struct {
	name  string
	files map[string]string // main.js is the caller.
	call  string
	path  string // Empty means the occurrence must have no target.
	kind  string
	line  int
}

func checkJSClassCases(t *testing.T, cases []jsClassCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{}
			for name, source := range tc.files {
				files[name] = &fstest.MapFile{Data: []byte(source)}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			wantJSClassCall(t, index, tc)
		})
	}
}

func wantJSClassCall(t *testing.T, index *codeintel.Index, tc jsClassCase) {
	t.Helper()
	var found bool
	for _, ref := range index.References(tc.call) {
		if ref.Kind != "call" {
			continue
		}
		found = true
		if tc.path == "" {
			if ref.Target != nil {
				t.Fatalf("unexpected destination: %+v", ref.Target)
			}
			continue
		}
		symbol := tc.call[strings.LastIndexByte(tc.call, '.')+1:]
		if tc.kind == "class" {
			symbol = "Job"
		}
		wantTarget(t, ref, tc.path, symbol, tc.kind, tc.line)
	}
	if !found {
		t.Fatalf("call occurrence %q missing", tc.call)
	}
}

func jsMain(source string) map[string]string { return map[string]string{"main.js": source} }

func jsWithLib(main, lib string) map[string]string {
	return map[string]string{"main.js": main, "lib.js": lib}
}

func TestResolveJavaScriptClasses(t *testing.T) {
	named := "export " + jsClassSource
	def := "export default " + jsClassSource
	var cases []jsClassCase
	add := func(prefix string, files func(string) map[string]string, class, path string) {
		for _, form := range []struct {
			suffix, body, call, kind string
			line                     int
		}{
			{"new", "new " + class + "();", class, "class", 1},
			{"static", class + ".make();", class + ".make", "method", 2},
		} {
			cases = append(cases, jsClassCase{prefix + " " + form.suffix, files("function go() { " + form.body + " }"),
				form.call, path, form.kind, form.line})
		}
	}
	add("local", func(body string) map[string]string { return jsMain(jsClassSource + body) }, "Job", "main.js")
	add("local exported", func(body string) map[string]string { return jsMain("export " + jsClassSource + body) }, "Job", "main.js")
	add("named import", func(body string) map[string]string {
		return jsWithLib("import {Job} from './lib.js';\n"+body, named)
	}, "Job", "lib.js")
	add("aliased import of export list", func(body string) map[string]string {
		return jsWithLib("import {Task} from './lib.js';\n"+body, jsClassSource+"export {Job as Task};")
	}, "Task", "lib.js")
	add("default import", func(body string) map[string]string {
		return jsWithLib("import Thing from './lib.js';\n"+body, def)
	}, "Thing", "lib.js")
	add("extensionless import", func(body string) map[string]string {
		return jsWithLib("import {Job} from './lib';\n"+body, named)
	}, "Job", "lib.js")
	add("namespace import", func(body string) map[string]string {
		return jsWithLib("import * as api from './lib.js';\n"+body, named)
	}, "api.Job", "lib.js")
	barrel := func(export, imports string) func(string) map[string]string {
		return func(body string) map[string]string {
			return map[string]string{"main.js": imports + "\n" + body, "barrel.js": export, "lib.js": named}
		}
	}
	add("re-export", barrel("export {Job} from './lib.js';", "import {Job} from './barrel.js';"), "Job", "lib.js")
	add("wildcard", barrel("export * from './lib.js';", "import {Job} from './barrel.js';"), "Job", "lib.js")
	add("wildcard merge", barrel("export * from './lib.js';\nexport * from './lib.js';", "import {Job} from './barrel.js';"), "Job", "lib.js")
	add("namespace re-export", barrel("export * as api from './lib.js';", "import {api} from './barrel.js';"), "api.Job", "lib.js")
	add("nested namespace", barrel("export * as api from './lib.js';", "import * as all from './barrel.js';"), "all.api.Job", "lib.js")
	add("imported then listed", barrel("import {Job} from './lib.js';\nexport {Job};", "import {Job} from './barrel.js';"), "Job", "lib.js")

	self := func(name, class, call string, line int) jsClassCase {
		return jsClassCase{name, jsMain(class), call, "main.js", "method", line}
	}
	cases = append(cases,
		self("this instance", "class A {\n go() { this.run(); }\n run() {}\n}", "this.run", 3),
		self("this static", "class A {\n static go() { this.run(); }\n run() {}\n static run() {}\n}", "this.run", 4),
		self("this from constructor", "class A {\n constructor() { this.run(); }\n run() {}\n}", "this.run", 3),
		self("this from nested arrows", "class A {\n go() { x(() => () => this.run()); }\n run() {}\n}", "this.run", 3),
		self("this private", "class A {\n go() { this.#run(); }\n #run() {}\n}", "this.#run", 3),
		self("this in subclass", "class A extends B {\n go() { this.run(); }\n run() {}\n}", "this.run", 3),
		self("this member read", "class A {\n go() { x(this.run); this.run(); this.other = 1; }\n run() {}\n}", "this.run", 3),
		self("function calls kept after new", jsClassSource+"export function go() {}\nfunction f() { new Job(); Job.make(); go(); }", "go", 5),
	)
	cases[len(cases)-1].kind = "function"
	cases = append(cases,
		jsClassCase{"namespace calls kept after new", jsWithLib("import * as api from './lib.js';\nnew api.Job(); api.go();", named+"export function go() {}"), "api.go", "lib.js", "function", 5},
		jsClassCase{"import calls kept after new", jsWithLib("import {Job} from './lib.js';\nnew Job(); Job.make(); x(Job); new Job();", named), "Job.make", "lib.js", "method", 2},
	)
	for _, use := range []string{"x(Job);", "x instanceof Job;", "class Sub extends Job {}", "const o = {Job};", "new Job;"} {
		cases = append(cases, jsClassCase{"local after " + use, jsMain(jsClassSource + use + "\nnew Job();"), "Job", "main.js", "class", 1})
	}
	cases = append(cases,
		jsClassCase{"default class used in its module", jsMain("export default " + jsClassSource + "Job.make();"), "Job.make", "main.js", "method", 2},
		jsClassCase{"other member written", jsMain(jsClassSource + "Job.other = x;\nJob.make();"), "Job.make", "main.js", "method", 2},
		self("this beside other writes", "class A {\n go() { this.a = 1; this.b.run = x; delete this.c; this.run(); }\n run() {}\n}", "this.run", 3),
	)
	checkJSClassCases(t, cases)
}

func TestResolveJavaScriptClassAbstentions(t *testing.T) {
	none := func(name string, files map[string]string, call string) jsClassCase {
		return jsClassCase{name: name, files: files, call: call}
	}
	local := func(name, extra, call string) jsClassCase {
		return none(name, jsMain(jsClassSource+extra), call)
	}
	imported := func(name, extra, call string) jsClassCase {
		return none(name, jsWithLib("import {Job} from './lib.js';\n"+extra, "export "+jsClassSource), call)
	}
	method := func(name, class string) jsClassCase { return none(name, jsMain(class), "this.run") }
	static := func(name, members string) jsClassCase {
		return none(name, jsMain("class Job {\n static make() {}\n "+members+"\n}\nJob.make();"), "Job.make")
	}
	var cases []jsClassCase
	for _, write := range []string{
		"this.run += x;", "this.run ||= x;", "this.run++;", "delete this.run;", "[this.run] = x;",
		"[a, ...this.run] = x;", "({k: {j: this.run = 1}} = x);", "for (this.run of x) {}",
		"this['run'] = x;", "this.__proto__ = x;", "this.constructor.prototype.run = x;",
		"Reflect.set(this, 'run', x);", "Object.defineProperty(this, 'run', x);",
	} {
		cases = append(cases, method("written by "+write, "class A { w() { "+write+" } go() { this.run(); } run() {} }"))
	}
	for _, use := range []string{"Job++;", "for (Job of x) {}", "[Job] = x;", "const {Job: a, ...Job2} = x; var Job3 = Job = 1;", "({a: [Job]} = x);"} {
		cases = append(cases, local("binding changed by "+use, use+"\nnew Job();", "Job"))
	}
	checkJSClassCases(t, append(cases, []jsClassCase{
		none("decorated class", jsMain("@d class Job {}\nnew Job();"), "Job"),
		none("exported duplicate binding", jsWithLib("import {Job} from './lib.js';\nnew Job();", "export class Job {}\nfunction Job() {}"), "Job"),
		none("unknown class", jsMain("new Job();"), "Job"),
		none("function is not a class", jsMain("function Job() {}\nnew Job();"), "Job"),
		none("imported function is not a class", jsWithLib("import {Job} from './lib.js';\nnew Job();", "export function Job() {}"), "Job"),
		none("class is not callable", jsWithLib("import {Job} from './lib.js';\nJob();", "export "+jsClassSource), "Job"),
		none("nested class", jsMain("function f() { class Job {} }\nnew Job();"), "Job"),
		none("class expression", jsMain("const Job = class {};\nnew Job();"), "Job"),
		none("duplicate class", jsMain("class Job {}\nclass Job {}\nnew Job();"), "Job"),
		local("parameter shadows new", "function f(Job) { new Job(); }", "Job"),
		local("parameter shadows static", "function f(Job) { Job.make(); }", "Job.make"),
		local("binding reassigned", "Job = x;\nnew Job();", "Job"),
		local("binding destructured", "({Job} = x);\nnew Job();", "Job"),
		local("binding in object pattern", "({k: Job} = x);\nnew Job();", "Job"),
		local("with statement", "with (x) {}\nnew Job();", "Job"),
		local("eval", "eval(x);\nJob.make();", "Job.make"),
		imported("import shadowed new", "function f(Job) { new Job(); }", "Job"),
		imported("import shadowed static", "function f(Job) { Job.make(); }", "Job.make"),
		imported("import member replaced by caller", "Job.make = x;\nJob.make();", "Job.make"),
		imported("import member destructured by caller", "[Job.make] = x;\nJob.make();", "Job.make"),
		none("attributed import", jsWithLib("import {Job} from './lib.js' with {type: 'x'};\nnew Job();", "export "+jsClassSource), "Job"),
		none("exported binding reassigned", jsWithLib("import {Job} from './lib.js';\nnew Job();", "export "+jsClassSource+"Job = x;"), "Job"),
		none("member replaced by declaring module", jsWithLib("import {Job} from './lib.js';\nJob.make();", "export "+jsClassSource+"Job.make = x;"), "Job.make"),
		none("wildcard conflict", map[string]string{
			"main.js": "import {Job} from './barrel.js';\nnew Job();", "barrel.js": "export * from './a.js';\nexport * from './b.js';",
			"a.js": "export class Job {}", "b.js": "export class Job {}",
		}, "Job"),
		none("anonymous default class", jsWithLib("import Job from './lib.js';\nnew Job();", "export default class {}"), "Job"),
		none("inherited static", jsMain("class B { static make() {} }\nclass Job extends B {}\nJob.make();"), "Job.make"),
		none("instance method called statically", jsMain(jsClassSource+"Job.run();"), "Job.run"),
		none("static method called on this", jsMain("class Job {\n static run() {}\n go() { this.run(); }\n}"), "this.run"),
		none("optional static call", jsMain(jsClassSource+"Job?.make();"), "Job.make"),
		static("duplicate static", "static make() {}"),
		static("static field", "static make = x;"),
		static("instance field", "make = x;"),
		static("getter", "static get make() { return x; }"),
		static("computed member", "static [x]() {}"),
		static("string member", "static 'make'() {}"),
		static("assigned through this", "static go() { this.make = x; }"),
		method("duplicate method", "class A { go() { this.run(); } run() {} run() {} }"),
		method("field", "class A { run = x; go() { this.run(); } run() {} }"),
		method("accessor", "class A { set run(v) {} go() { this.run(); } run() {} }"),
		method("computed", "class A { [x]() {} go() { this.run(); } run() {} }"),
		method("assigned", "class A { constructor() { this.run = x; } go() { this.run(); } run() {} }"),
		method("computed assignment", "class A { constructor(k) { this[k] = x; } go() { this.run(); } run() {} }"),
		method("destructuring assignment", "class A { constructor() { ({k: this.run} = x); } go() { this.run(); } run() {} }"),
		method("Object.assign", "class A { constructor(o) { Object.assign(this, o); } go() { this.run(); } run() {} }"),
		method("prototype replaced", "class A { go() { this.run(); } run() {} }\nA.prototype.run = x;"),
		method("prototype escaped", "class A { go() { this.run(); } run() {} }\nObject.assign(A.prototype, x);"),
		method("regular function", "class A { go() { x(function () { this.run(); }); } run() {} }"),
		method("nested declaration", "class A { go() { function f() { this.run(); } } run() {} }"),
		method("field initializer", "class A { x = () => this.run(); run() {} }"),
		method("object literal method", "class A { go() { x({ f() { this.run(); } }); } run() {} }"),
		method("inherited", "class B { run() {} }\nclass A extends B { go() { this.run(); } }"),
		method("outside a class", "function f() { this.run(); }\nclass A { run() {} }"),
		none("commonjs class", map[string]string{"main.cjs": "class Job { static make() {} go() { this.run(); } run() {} }\nnew Job(); Job.make();"}, "this.run"),
		none("commonjs new", map[string]string{"main.cjs": "class Job {}\nnew Job();"}, "Job"),
	}...))
}

func TestJavaScriptNewIsACallOfItsRoutine(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"main.js": {Data: []byte("function run() { new Missing(); new a.b.Missing(); }")},
		"main.ts": {Data: []byte("function other() { new Missing(); }")},
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("run")
	if len(calls) != 2 || calls[0].Name != "Missing" || calls[1].Name != "a.b.Missing" {
		t.Fatalf("calls: %+v", calls)
	}
	// TypeScript reports construction like JavaScript.
	if calls := index.Calls("other"); len(calls) != 1 || calls[0].Name != "Missing" || calls[0].Target != nil {
		t.Fatalf("TypeScript calls: %+v", calls)
	}
}

func TestResolveJavaScriptClassRefresh(t *testing.T) {
	files := fstest.MapFS{
		"main.js": {Data: []byte("import {Job} from './lib';\nfunction f() { new Job(); Job.make(); }")},
		"lib.js":  {Data: []byte("export " + jsClassSource)},
	}
	cache := codeintel.NewRepositoryIndex(files)
	check := func(path string, newLine, staticLine int) {
		t.Helper()
		index, err := cache.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		wantJSClassCall(t, index, jsClassCase{call: "Job", path: path, kind: "class", line: newLine})
		wantJSClassCall(t, index, jsClassCase{call: "Job.make", path: path, kind: "method", line: staticLine})
	}
	check("lib.js", 1, 2)
	files["lib.js"] = &fstest.MapFile{Data: []byte("\nexport " + jsClassSource)}
	check("lib.js", 2, 3)
	files["lib.mjs"] = &fstest.MapFile{Data: []byte("export " + jsClassSource)}
	check("", 0, 0)
	delete(files, "lib.mjs")
	check("lib.js", 2, 3)
}
