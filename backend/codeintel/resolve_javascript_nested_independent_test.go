//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestIndependentNestedNamespace(t *testing.T) {
	const caller = "import * as facade from './entry.mjs'; "
	const leaf = "export function send() {}\nexport default function sendDefault() {}"
	const mixed = "export * as api from './middle.mjs'; export * as other from './leaf.mjs'; export const own = () => {}; export { send as renamed } from './leaf.mjs'; export default function root() {}"
	const middle = "export * as inner from './leaf.mjs';"
	for _, tc := range []struct {
		name, main, entry, middle, wantPath, wantSymbol string
		line                                            int
	}{
		{"mixed nested", caller + "function run(){facade.api.inner.send()}", mixed, middle, "leaf.mjs", "send", 1},
		{"second explicit namespace", caller + "function run(){facade.other.send()}", mixed, middle, "leaf.mjs", "send", 1},
		{"same-file function slot", caller + "function run(){facade.own()}", mixed, middle, "entry.mjs", "own", 1},
		{"forwarded function slot", caller + "function run(){facade.renamed()}", mixed, middle, "leaf.mjs", "send", 1},
		{"direct default slot", caller + "function run(){facade.default()}", mixed, middle, "entry.mjs", "root", 1},
		{"explicit terminal default", caller + "function run(){facade.other.default()}", mixed, middle, "leaf.mjs", "sendDefault", 2},
		{"computed root sibling", caller + "function run(){facade['api'].inner.send(); facade.api.inner.send()}", mixed, middle, "leaf.mjs", "send", 1},
		{"computed inner", caller + "function run(){facade.api['inner'].send()}", mixed, middle, "", "", 0},
		{"optional root sibling", caller + "function run(){facade?.api.inner.send(); facade.api.inner.send()}", mixed, middle, "leaf.mjs", "send", 1},
		{"optional inner", caller + "function run(){facade.api.inner?.send()}", mixed, middle, "", "", 0},
		{"shadowed receiver", caller + "function run(facade){facade.api.inner.send()}", mixed, middle, "", "", 0},
		{"ordinary object intermediate", caller + "function run(){facade.api.inner.send()}", mixed, "export const inner = { send() {} };", "", "", 0},
		{"explicit namespace and direct duplicate", caller + "function run(){facade.api.inner.send()}", mixed + "; export function api() {}", middle, "", "", 0},
		{"explicit namespaces duplicate", caller + "function run(){facade.api.inner.send()}", mixed + "; export * as api from './middle.mjs';", middle, "", "", 0},
		{"explicit and local alias duplicate", caller + "function run(){facade.api.inner.send()}", mixed + "; const peer = {}; export {peer as api};", middle, "", "", 0},
		{"namespace precedence over wildcard", caller + "function run(){facade.api.inner.send()}", mixed + "; export * from './rival.mjs';", middle, "leaf.mjs", "send", 1},
		{"namespace not direct function through wildcard", "import {api} from './entry.mjs'; function run(){api()}", mixed + "; export * from './rival.mjs';", middle, "", "", 0},
		{"no default via pure wildcard", caller + "function run(){facade.api.inner.default()}", mixed, "export * as inner from './bridge.mjs';", "", "", 0},
		{"existing ESM", "import {send as old} from './leaf.mjs'; function run(){old()}", mixed, middle, "leaf.mjs", "send", 1},
		{"existing CJS", "const c = require('./c-provider.cjs'); function run(){c.send()}", mixed, middle, "c-provider.cjs", "send", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "consumer.mjs"
			if tc.name == "existing CJS" {
				name = "consumer.cjs"
			}
			files := fstest.MapFS{
				name:             {Data: []byte(tc.main)},
				"entry.mjs":      {Data: []byte(tc.entry)},
				"middle.mjs":     {Data: []byte(tc.middle)},
				"leaf.mjs":       {Data: []byte(leaf)},
				"rival.mjs":      {Data: []byte("export function api() {}")},
				"bridge.mjs":     {Data: []byte("export * from './leaf.mjs';")},
				"c-provider.cjs": {Data: []byte("function send() {}\nexports.send = send;")},
			}
			idx, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			calls := idx.Calls("run")
			if tc.name == "computed inner" {
				// There is no qualified syntactic occurrence through a computed subscript.
				if len(calls) != 0 {
					t.Fatalf("unexpected computed call occurrence: %+v", calls)
				}
				return
			}
			wantCalls := 1
			if tc.name == "optional root sibling" {
				wantCalls = 2
			}
			if len(calls) != wantCalls {
				t.Fatalf("incorrect call occurrences: %+v", calls)
			}
			for _, call := range calls[:len(calls)-1] {
				if call.Target != nil {
					t.Fatalf("unsupported sibling has destination: %+v", call)
				}
			}
			call := calls[len(calls)-1]
			if call.Path != name || call.Kind != "call" || call.Line != 1 {
				t.Fatalf("incorrect call occurrence: %+v", call)
			}
			if tc.wantPath == "" {
				if call.Target != nil {
					t.Fatalf("target must remain unresolved: %+v", call.Target)
				}
				return
			}
			wantTarget(t, call, tc.wantPath, tc.wantSymbol, "function", tc.line)
		})
	}

	t.Run("refresh intermediate namespace", func(t *testing.T) {
		files := fstest.MapFS{
			"consumer.mjs": {Data: []byte(caller + "function run(){facade.api.inner.send()}")},
			"entry.mjs":    {Data: []byte(mixed)},
			"middle.mjs":   {Data: []byte(middle)},
			"leaf.mjs":     {Data: []byte(leaf)},
			"next.mjs":     {Data: []byte("// relocated\n\nexport const send = () => {};")},
		}
		repo := codeintel.NewRepositoryIndex(files)
		refresh := func() *codeintel.Index {
			t.Helper()
			idx, err := repo.Refresh(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			return idx
		}
		check := func(idx *codeintel.Index, path string, line int) {
			t.Helper()
			calls := idx.Calls("run")
			if len(calls) != 1 || calls[0].Name != "facade.api.inner.send" || calls[0].Path != "consumer.mjs" || calls[0].Line != 1 {
				t.Fatalf("incorrect call occurrences: %+v", calls)
			}
			if path == "" {
				if calls[0].Target != nil {
					t.Fatalf("stale target: %+v", calls[0].Target)
				}
			} else {
				wantTarget(t, calls[0], path, "send", "function", line)
			}
		}
		original := refresh()
		check(original, "leaf.mjs", 1)
		files["middle.mjs"] = &fstest.MapFile{Data: []byte("export * as inner from './next.mjs';")}
		check(refresh(), "next.mjs", 3)
		files["middle.mjs"] = &fstest.MapFile{Data: []byte("export * as inner from './entry.mjs';")}
		check(refresh(), "", 0)
		check(original, "leaf.mjs", 1)
	})
}
