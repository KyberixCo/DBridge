//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptExplicitAliasesInsideWildcardMerge(t *testing.T) {
	const (
		stars = "export * from './a.mjs'; export * from './b.mjs';"
		alias = "export {send} from './leaf.mjs';"
		other = "export function other() {}"
	)
	for _, tc := range []struct {
		name, a, b, file string
		line             int
	}{
		{"named re-export branch", alias, other, "leaf.mjs", 1},
		{"renamed re-export branch", "export {work as send} from './leaf.mjs';", other, "leaf.mjs", 2},
		{"imported local export branch", "import {send} from './leaf.mjs'; export {send};", other, "leaf.mjs", 1},
		{"default re-exported as named", "export {default as send} from './def.mjs';", other, "def.mjs", 1},
		{"both branches reach one declaration", alias, alias, "leaf.mjs", 1},
		{"alias chain through a second merge", alias, "export {send} from './nested.mjs';", "leaf.mjs", 1},
		{"barrels with disjoint names", "export {send} from './leaf.mjs'; export {work} from './leaf.mjs';", "export {other} from './leaf.mjs';", "leaf.mjs", 1},
		{"distinct declarations conflict", alias, "export {send} from './def.mjs';", "", 0},
		{"different export of the same module conflicts", alias, "export {work as send} from './leaf.mjs';", "", 0},
		{"namespace competes with function", alias, "export * as send from './leaf.mjs';", "", 0},
		{"missing alias source is not absence", alias, "export {send} from './gone.mjs';", "", 0},
		{"missing alias name is not absence", alias, "export {nope as send} from './leaf.mjs';", "", 0},
		{"alias cycle is not proof", alias, "export {send} from './entry.mjs';", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte("import {send} from './entry.mjs'; function run() { send(); }")},
				"entry.mjs":  {Data: []byte(stars)},
				"a.mjs":      {Data: []byte(tc.a)},
				"b.mjs":      {Data: []byte(tc.b)},
				"nested.mjs": {Data: []byte("export * from './a.mjs'; export * from './c.mjs';")},
				"c.mjs":      {Data: []byte("export const z = 1;")},
				"def.mjs":    {Data: []byte("export default function send() {}")},
				"leaf.mjs":   {Data: []byte("export function send() {}\nexport function work() {}\nexport function other() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 {
				t.Fatalf("unexpected calls: %+v", calls)
			}
			got := calls[0].Target
			if tc.file == "" {
				if got != nil {
					t.Fatalf("unexpected destination: %+v", got)
				}
			} else if got == nil || got.Path != tc.file || got.Line != tc.line {
				t.Fatalf("destination = %+v; want %s:%d", got, tc.file, tc.line)
			}
		})
	}
}
