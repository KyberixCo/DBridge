//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptClassReflectiveWrites(t *testing.T) {
	var cases []jsClassCase
	for _, write := range []string{
		"init() { Object.assign(this.constructor, {make(){}}) }",
		"init() { Object.defineProperty(this.constructor, 'make', d) }",
		"init() { Reflect.set((this).constructor, 'make', x) }",
		"static i() { Object.assign((this), {make(){}}) }",
		"static i() { Object.assign((Job), {make(){}}) }",
		"static i() { Object.assign(x || this, y) }",
		"static i() { Object.assign(x ? Job : y, z) }",
		"static i() { Object.assign((0, this), y) }",
		"static i() { Object.assign(id(this), y) }",
		"static i() { Object.assign(this['constructor'], y) }",
		"static i() { Object['assign'](this, y) }",
		"static i() { Object[`assign`](this, y) }",
		"static i(k) { Reflect[k](this, y) }",
		"init() { this['constructor'].make = x }",
		"init(k) { this[k].make = x }",
		"static i() { Object.assign.call(null, this, y) }",
	} {
		cases = append(cases, jsClassCase{name: write,
			files: jsMain("class Job {\n static make() {}\n " + write + "\n}\nJob.make();"), call: "Job.make"})
	}
	for _, write := range []string{
		"Object['assign'](Job, {make(){}});", `Object["defineProperty"](Job, 'make', d);`,
		"(Object).assign(Job, x);", "Object.assign.call(null, Job, x);", "Object.assign.apply(null, [Job, x]);",
		"Reflect.set.call(null, Job, 'make', x);", "Object[k](Job, x);", "Object.assign(y || Job, x);",
	} {
		cases = append(cases, jsClassCase{name: "caller " + write,
			files: jsWithLib("import {Job} from './lib.js';\n"+write+"\nJob.make();", "export "+jsClassSource), call: "Job.make"})
	}
	for _, other := range []string{
		"Object.assign(this.state, x)", "Object.assign({...this}, x)", "Object.assign(out, this)",
		"Object['keys'](this)", "Object.assign.call(null, out, this)", "this['state'].make = x",
	} {
		cases = append(cases, jsClassCase{"unaffected by " + other,
			jsMain("class Job {\n static make() {}\n static i(out) { " + other + " }\n}\nJob.make();"), "Job.make", "main.js", "method", 2})
	}
	checkJSClassCases(t, cases)
}

func TestResolveJavaScriptStaticAcrossNewline(t *testing.T) {
	source := func(body string) map[string]string {
		return jsMain("class K { static\n run() {}\n " + body + "\n}\nK.run();")
	}
	checkJSClassCases(t, []jsClassCase{
		{"class call", source(""), "K.run", "main.js", "method", 2},
		{"comment between", jsMain("class K { static // c\n run() {} }\nK.run();"), "K.run", "main.js", "method", 2},
		{"static this", jsMain("class K { static\n run() {}\n static go() { this.run(); } }"), "this.run", "main.js", "method", 2},
		{name: "instance this", files: source("go() { this.run(); }"), call: "this.run"},
		{name: "field named static", files: jsMain("class K { static;\n run() {} }\nK.run();"), call: "K.run"},
	})
}

// Deeply nested literals must not cost a walk to the root per identifier.
func TestJavaScriptNestedClassUseIsLinear(t *testing.T) {
	const depth, uses = 8000, 32000
	build := func(source string) time.Duration {
		t.Helper()
		start := time.Now()
		index, err := codeintel.Build(t.Context(), fstest.MapFS{"main.js": {Data: []byte(source)}})
		elapsed := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		if len(index.SkippedSources()) != 0 {
			t.Skip("parser limit reached on this machine")
		}
		return elapsed
	}
	list := strings.Repeat("J,", uses)
	flat := build("class J{}\nx=[" + list + "]")
	nested := build("class J{}\nx=" + strings.Repeat("[", depth) + list + strings.Repeat("]", depth))
	t.Logf("flat %v, nested %v", flat, nested)
	if nested > 4*flat+2*time.Second {
		t.Fatalf("nested literals took %v, flat took %v", nested, flat)
	}
}
