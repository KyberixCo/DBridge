//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

// Many merges reaching one unprovable alias chain must not spend the shared
// traversal budget again for each of them and starve an unrelated merge.
func TestJavaScriptFailedAliasProofDoesNotStarveOtherMerges(t *testing.T) {
	const hops, merges = 300, 500
	for _, tc := range []struct{ name, tail string }{
		{"missing source", "export {send} from './gone.mjs';"},
		{"alias cycle", "export {send} from './c0.mjs';"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{
				"x.mjs":    {Data: []byte("export const q = 1;")},
				"leaf.mjs": {Data: []byte("export function send() {}")},
				"z.mjs":    {Data: []byte("export * from './leaf.mjs'; export * from './x.mjs';")},
			}
			for n := range hops {
				files[fmt.Sprintf("c%d.mjs", n)] = &fstest.MapFile{Data: fmt.Appendf(nil, "export {send} from './c%d.mjs';", n+1)}
			}
			files[fmt.Sprintf("c%d.mjs", hops)] = &fstest.MapFile{Data: []byte(tc.tail)}
			var main strings.Builder
			for n := range merges {
				files[fmt.Sprintf("e%d.mjs", n)] = &fstest.MapFile{Data: []byte("export * from './c0.mjs'; export * from './x.mjs';")}
				fmt.Fprintf(&main, "import {send as s%d} from './e%d.mjs';\n", n, n)
			}
			main.WriteString("import {send} from './z.mjs'; function run() { send(); }")
			files["main.mjs"] = &fstest.MapFile{Data: []byte(main.String())}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 {
				t.Fatalf("unexpected calls: %+v", calls)
			}
			wantTarget(t, calls[0], "leaf.mjs", "send", "function", 1)
		})
	}
}
