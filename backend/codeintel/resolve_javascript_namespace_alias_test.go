//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptNamespaceAliases(t *testing.T) {
	const named = "import {publicIO as ops} from './entry.mjs'; function run() { ops.send(); }"
	const star = "import * as ops from './entry.mjs'; function run() { ops.default.send(); }"
	const provider = "export * as io from './leaf.mjs';"
	const alias = "export {io as publicIO} from './provider.mjs';"
	for _, tc := range []struct {
		name, main, entry, source string
		resolves                  bool
	}{
		{"direct relative alias", named, alias, provider, true},
		{"two explicit aliases", named, "export {renamed as publicIO} from './bridge.mjs';", provider, true},
		{"locally renamed imported slot", named, "import {io as local} from './provider.mjs'; export {local as publicIO};", provider, true},
		{"unrelated name does not match wildcard namespace", named, "export * from './bridge.mjs'; export const unrelated = 1;", provider, false},
		{"unreserved single wildcard carries requested alias", named, "export * from './alias.mjs'; export const unrelated = 1;", provider, true},
		{"mixed wildcard does not bypass nonnamespace reservation", named, "export * from './alias.mjs'; export const publicIO = {send() {}};", provider, false},
		{"missing alias does not fall back through wildcard", named, "export * from './alias.mjs'; export {missing as publicIO} from './provider.mjs';", provider, false},
		{"ambiguous alias is targetless", named, alias + alias, provider, false},
		{"alias cycle cannot prove namespace", named, alias, "export {publicIO as io} from './entry.mjs';", false},
		{"explicit default namespace alias through namespace import", star, "export {io as default} from './provider.mjs';", provider, true},
		{"default namespace alias does not cross wildcard", star, "export * from './default.mjs';", provider, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":     {Data: []byte(tc.main)},
				"entry.mjs":    {Data: []byte(tc.entry)},
				"provider.mjs": {Data: []byte(tc.source)},
				"leaf.mjs":     {Data: []byte("export function send() {}")},
				"bridge.mjs":   {Data: []byte("export {io as renamed} from './provider.mjs';")},
				"alias.mjs":    {Data: []byte(alias)},
				"default.mjs":  {Data: []byte("export {io as default} from './provider.mjs';")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
				t.Fatalf("wrong call occurrence: %+v", calls)
			}
			if tc.resolves {
				wantTarget(t, calls[0], "leaf.mjs", "send", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("unexpected destination: %+v", calls[0].Target)
			}
			for _, ref := range index.References("publicIO") {
				if ref.Target != nil {
					t.Fatalf("namespace object is not a function: %+v", ref)
				}
			}
		})
	}
}
