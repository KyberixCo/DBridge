//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptMultiStarNamespaceBranchRefresh(t *testing.T) {
	fs := fstest.MapFS{
		"main.mjs":         {Data: []byte("import {api} from './facade/index.mjs'; function run() { api.send(); }")},
		"facade/index.mjs": {Data: []byte("export * as api from '../graph/entry.mjs';")},
		"graph/entry.mjs":  {Data: []byte("export * from './left.mjs';\nexport * from './right.mjs';\nexport * from './cycle.mjs';")},
		"graph/left.mjs":   {Data: []byte("export * from '../lib/send.mjs';")},
		"graph/right.mjs":  {Data: []byte("export * from '../lib/send.mjs'; export * from '../lib/control.mjs';")},
		"graph/cycle.mjs":  {Data: []byte("export * from './entry.mjs';")},
		"lib/send.mjs":     {Data: []byte("// origin\nexport const send = async () => {}")},
		"lib/control.mjs":  {Data: []byte("export class Stop {}")},
	}
	cache := codeintel.NewRepositoryIndex(fs)
	var first *codeintel.Index
	assert := func(t *testing.T, index *codeintel.Index, path string, line int) {
		t.Helper()
		calls := index.Calls("run")
		if len(calls) != 1 || calls[0].Path != "main.mjs" || calls[0].Name != "api.send" {
			t.Fatalf("call occurrence: %+v", calls)
		}
		if path != "" {
			wantTarget(t, calls[0], path, "send", "function", line)
		} else if calls[0].Target != nil {
			t.Fatalf("unexpected function target: %+v", calls[0].Target)
		}
	}
	scans := []struct {
		name, control, target string
		line                  int
	}{
		{"diamond and cyclic predecessor", "export class Stop {}", "lib/send.mjs", 2},
		{"cached nonfunction ambiguity", "export class send {}", "", 0},
		{"cached unrelated export list", "const Stop = 0; export {Stop};", "lib/send.mjs", 2},
		{"cached opaque branch", "export const {Stop} = {};", "", 0},
		{"cached escaped competing name", `export const s\u0065nd = 0;`, "", 0},
		{"cached malformed branch", "export const send = ;", "", 0},
		{"cached missing branch", "", "", 0},
		{"default-only source does not compete", "export default function send() {}", "lib/send.mjs", 2},
		{"recovered empty source", "export {};", "lib/send.mjs", 2},
	}
	for pos, scan := range scans {
		t.Run(scan.name, func(t *testing.T) {
			if scan.control == "" {
				delete(fs, "lib/control.mjs")
			} else {
				fs["lib/control.mjs"] = &fstest.MapFile{Data: []byte(scan.control)}
			}
			index, err := cache.Refresh(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if pos == 0 {
				first = index
			}
			assert(t, index, scan.target, scan.line)
			if pos == len(scans)-1 {
				assert(t, first, "lib/send.mjs", 2)
			}
		})
	}
}
