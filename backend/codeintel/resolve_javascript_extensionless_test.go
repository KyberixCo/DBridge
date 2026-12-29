//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptExtensionlessSpecifiers(t *testing.T) {
	const fn = "export function send() {}"
	const named = "import {send} from './lib'; function run() { send(); }"
	for _, tc := range []struct {
		name, caller, main string
		files              []string // Files holding the function, or another competitor.
		target             string
	}{
		{"js file", "main.js", named, []string{"lib.js"}, "lib.js"},
		{"mjs file from jsx", "main.jsx", named, []string{"lib.mjs"}, "lib.mjs"},
		{"jsx file", "main.js", named, []string{"lib.jsx"}, "lib.jsx"},
		{"directory index", "main.js", named, []string{"lib/index.js"}, "lib/index.js"},
		{"trailing slash means directory", "main.js", strings.Replace(named, "./lib", "./lib/", 1), []string{"lib.js", "lib/index.js"}, "lib/index.js"},
		{"final dot means directory", "main.js", strings.Replace(named, "./lib", "./lib/.", 1), []string{"lib.js", "lib/index.js"}, "lib/index.js"},
		{"final dot without index", "main.js", strings.Replace(named, "./lib", "./lib/.", 1), []string{"lib.js", "lib/x.js"}, ""},
		{"final dot-dot without index", "main.js", strings.Replace(named, "./lib", "./lib/sub/..", 1), []string{"lib.js", "lib/x.js"}, ""},
		{"own directory is not a sibling file", "app/main.js", strings.Replace(named, "./lib", "./.", 1), []string{"app.js"}, ""},
		{"parent of subdirectory finds index", "app/sub/main.js", strings.Replace(named, "./lib", "../sub/..", 1), []string{"app.js", "app/index.js"}, "app/index.js"},
		{"parent directory", "app/main.js", strings.Replace(named, "./lib", "../lib", 1), []string{"lib.js"}, "lib.js"},
		{"dotted stem", "main.js", strings.Replace(named, "./lib", "./user.service", 1), []string{"user.service.js"}, "user.service.js"},
		{"namespace import", "main.js", "import * as api from './lib'; function run() { api.send(); }", []string{"lib.js"}, "lib.js"},
		{"two extensions compete", "main.js", named, []string{"lib.js", "lib.mjs"}, ""},
		{"file and index compete", "main.js", named, []string{"lib.js", "lib/index.js"}, ""},
		{"typescript sibling competes", "main.js", named, []string{"lib.js", "lib.ts"}, ""},
		{"json sibling competes", "main.js", named, []string{"lib.js", "lib.json"}, ""},
		{"commonjs sibling competes", "main.js", named, []string{"lib.js", "lib.cjs"}, ""},
		{"exact extensionless file competes", "main.js", named, []string{"lib", "lib/index.js"}, ""},
		{"package manifest decides the entry", "main.js", named, []string{"lib/index.js", "lib/package.json"}, ""},
		{"mjs importer requires extensions", "main.mjs", named, []string{"lib.js"}, ""},
		{"bare specifier stays external", "main.js", strings.Replace(named, "./lib", "lib", 1), []string{"lib.js"}, ""},
		{"nothing matches", "main.js", named, []string{"other.js"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{tc.caller: {Data: []byte(tc.main)}}
			for _, name := range tc.files {
				files[name] = &fstest.MapFile{Data: []byte(fn)}
				if strings.HasSuffix(name, ".json") {
					files[name] = &fstest.MapFile{Data: []byte("{}")}
				}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 {
				t.Fatalf("unexpected calls: %+v", calls)
			}
			if tc.target != "" {
				wantTarget(t, calls[0], tc.target, "send", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", calls[0].Target)
			}
		})
	}
}

func TestResolveJavaScriptExtensionlessReexportsAndRefresh(t *testing.T) {
	files := fstest.MapFS{
		"main.js":      {Data: []byte("import {send, util} from './pkg'; function run() { send(); util.help(); }")},
		"pkg/index.js": {Data: []byte("export * from './send'; export * from './other'; export * as util from './util';")},
		"pkg/send.js":  {Data: []byte("export function send() {}")},
		"pkg/other.js": {Data: []byte("export function other() {}")},
		"pkg/util.js":  {Data: []byte("export function help() {}")},
	}
	repo := codeintel.NewRepositoryIndex(files)
	check := func(want ...string) {
		t.Helper()
		index, err := repo.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		calls := index.Calls("run")
		if len(calls) != 2 {
			t.Fatalf("unexpected calls: %+v", calls)
		}
		for n, call := range calls {
			got := ""
			if call.Target != nil {
				got = call.Target.Path
			}
			if got != want[n] {
				t.Fatalf("%s target = %q; want %q", call.Name, got, want[n])
			}
		}
	}
	check("pkg/send.js", "pkg/util.js")
	// A new competitor makes unchanged, cached importers ambiguous.
	files["pkg.js"] = &fstest.MapFile{Data: []byte("export {};")}
	check("", "")
	delete(files, "pkg.js")
	check("pkg/send.js", "pkg/util.js")
}
