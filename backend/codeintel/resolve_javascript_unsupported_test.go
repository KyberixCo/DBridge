//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

// Pins the forms the README documents as unresolved for JavaScript.
func TestJavaScriptDocumentedUnsupportedForms(t *testing.T) {
	const lib = "export function send() {}\nexport class Base { help() {} }"
	for _, tc := range []struct{ name, file, main, call string }{
		{"instance method", "main.js", "import {Base} from './lib.js'; function run() { const b = new Base(); b.help(); }", "b.help"},
		{"inherited method", "main.js", "import {Base} from './lib.js'; class A extends Base { run() { this.help(); } }", "this.help"},
		{"super method", "main.js", "import {Base} from './lib.js'; class A extends Base { run() { super.help(); } }", "super.help"},
		{"object literal method", "main.js", "const o = { a() {} }; function run() { o.a(); }", "o.a"},
		{"callback parameter", "main.js", "import {send} from './lib.js'; function run(cb) { cb(); }", "cb"},
		{"dynamic import", "main.js", "async function run() { const m = await import('./lib.js'); m.send(); }", "m.send"},
		{"package specifier", "main.js", "import {send} from 'lib'; function run() { send(); }", "send"},
		{"bundler alias", "main.js", "import {send} from '@/lib'; function run() { send(); }", "send"},
		{"bare dot specifier", "index.js", "import {send} from '.'; export function other() {} function run() { send(); }", "send"},
		{"anonymous default class", "main.js", "import A from './anon.js'; function run() { new A(); }", "A"},
		{"commonjs class", "main.cjs", "const {C} = require('./c.cjs'); function run() { new C(); }", "C"},
		{"typescript import", "main.ts", "import {send} from './lib.js'; function run() { send(); }", "send"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				tc.file:   {Data: []byte(tc.main)},
				"lib.js":  {Data: []byte(lib)},
				"anon.js": {Data: []byte("export default class {}")},
				"c.cjs":   {Data: []byte("class C {}; exports.C = C;")},
			})
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, call := range index.Calls("run") {
				if call.Name == tc.call {
					found = true
					if call.Target != nil {
						t.Fatalf("unexpected destination: %+v", call.Target)
					}
				}
			}
			if !found {
				t.Fatalf("call %s missing: %+v", tc.call, index.Calls("run"))
			}
		})
	}
}
