//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptNamespaceWildcardMerge(t *testing.T) {
	const stars = "export * from './a.mjs'; export * from './b.mjs';"
	const namespace = "export * as io from './leaf.mjs';"
	const disjoint = "export * as util from './other.mjs';"
	for _, tc := range []struct {
		name, entry, a, b string
		resolves          bool
	}{
		{"unique namespace among disjoint branches", stars, namespace, disjoint, true},
		{"same namespace through different wrappers", stars, namespace, namespace, true},
		{"named relative alias supplies the same namespace", stars, namespace, "export {io} from './facade.mjs';", true},
		{"unrelated alias does not compete with namespace", stars, namespace, "export {io as util} from './facade.mjs';", true},
		{"diamond shares namespace", stars, "export * from './facade.mjs';", "export * from './facade.mjs';", true},
		{"mixed inner branch preserves namespace", stars, "export * from './facade.mjs'; export const other = 1;", disjoint, true},
		{"wildcard cycle has a namespace exit", stars, namespace, "export * from './entry.mjs';", true},
		{"different namespaces conflict", stars, namespace, "export * as io from './other.mjs';", false},
		{"nonnamespace is still a competing export", stars, namespace, "export const io = {};", false},
		{"unresolved explicit alias is not absence", stars, namespace, "export {missing as io} from './other.mjs';", false},
		{"opaque branch is not absence", stars, namespace, "export * from 'outside';", false},
		{"direct namespace masks both wildcards", stars + namespace, disjoint, "export * as io from './other.mjs';", true},
		{"alias inside a merge reached through another merge", stars, namespace, "export {io} from './nested.mjs';", true},
		{"explicit nonnamespace masks wildcard", stars + "export const io = {};", namespace, disjoint, false},
		{"alias above merge resolves the requested slot", "export {io} from './merge.mjs';", namespace, disjoint, true},
		{"default namespace does not cross wildcards", stars, "export {io as default} from './facade.mjs';", disjoint, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			main := "import {io as tools} from './entry.mjs'; function run() { tools.send(); }"
			if tc.name == "default namespace does not cross wildcards" {
				main = "import * as tools from './entry.mjs'; function run() { tools.default.send(); }"
			}
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(main)},
				"entry.mjs":  {Data: []byte(tc.entry)},
				"merge.mjs":  {Data: []byte(stars)},
				"a.mjs":      {Data: []byte(tc.a)},
				"b.mjs":      {Data: []byte(tc.b)},
				"facade.mjs": {Data: []byte(namespace)},
				"nested.mjs": {Data: []byte("export * from './facade.mjs'; export * from './empty.mjs';")},
				"empty.mjs":  {Data: []byte("export {};")},
				"leaf.mjs":   {Data: []byte("export function send() {}")},
				"other.mjs":  {Data: []byte("export function send() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Path != "main.mjs" || calls[0].Kind != "call" {
				t.Fatalf("unexpected call: %+v", calls)
			}
			if tc.resolves {
				wantTarget(t, calls[0], "leaf.mjs", "send", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", calls[0].Target)
			}
			if refs := index.References(""); len(refs) != 0 {
				t.Fatalf("private export metadata leaked: %+v", refs)
			}
		})
	}
}
