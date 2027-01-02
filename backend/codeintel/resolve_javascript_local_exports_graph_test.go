//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptLocalExportAliasGraphProof(t *testing.T) {
	const main = "import {publish as call} from './entry.mjs';\nfunction run() { call(); }"
	const origin = "export function send() {}\nexport default function start() {}"
	for _, tc := range []struct {
		name, entry, relay, targetPath, target string
		line, exportCount                      int
	}{
		{"local and outward spellings are separate", "function send() {}\nfunction publish() {}\nexport {send as publish, publish as other};", "", "entry.mjs", "send", 1, 1},
		{"same-spelling edge through import and explicit re-export", "export {publish} from './relay.mjs';", "import {send as publish} from './origin.mjs'; export {publish};", "origin.mjs", "send", 1, 1},
		{"relative default into local slot through three modules", "import publish from './relay.mjs'; export {publish};", "import {send as work} from './origin.mjs'; export {work as default};", "origin.mjs", "send", 1, 1},
		{"module export alias collides with default slot", "import peer from './relay.mjs'; export {peer as publish};", "export default function start() {}\nfunction send() {}\nexport {send as default};", "", "", 0, 1},
		{"path with search suffix", "import {send} from './origin.mjs?query'; export {send as publish};", "", "", "", 0, 1},
		{"unsupported import attribute", "import {send} from './origin.mjs' with {type: 'json'}; export {send as publish};", "", "", "", 0, 1},
		{"mutual alias cycle", "import {publish} from './relay.mjs'; export {publish};", "import {publish} from './entry.mjs'; export {publish};", "", "", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			idx, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs": {Data: []byte(main)}, "entry.mjs": {Data: []byte(tc.entry)},
				"origin.mjs": {Data: []byte(origin)}, "relay.mjs": {Data: []byte(tc.relay)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := idx.Calls("run")
			if len(calls) != 1 || calls[0].Path != "main.mjs" {
				t.Fatalf("calls: %+v", calls)
			}
			check := func(ref codeintel.Reference) {
				t.Helper()
				if tc.line > 0 {
					wantTarget(t, ref, tc.targetPath, tc.target, "function", tc.line)
				} else if ref.Target != nil {
					t.Errorf("unexpected target: %+v", *ref.Target)
				}
			}
			check(calls[0])
			var exports int
			for _, ref := range idx.References("publish") {
				if ref.Kind == "export" && ref.Path == "entry.mjs" {
					exports++
					check(ref)
				}
			}
			if exports != tc.exportCount {
				t.Errorf("expected %d export occurrences, got %d", tc.exportCount, exports)
			}
		})
	}
}
