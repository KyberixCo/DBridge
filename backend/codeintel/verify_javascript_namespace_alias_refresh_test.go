//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestVerifyJavaScriptNamespaceAliasRefresh(t *testing.T) {
	const keep = "export function keep() {}\n"
	const mixed = keep + "export * from './facade.mjs';"
	const forwarding = "import {platform as localPlatform} from './platform.mjs'; export {localPlatform as service};"
	files := fstest.MapFS{
		"main.mjs": {
			Data: []byte("import {service as svc, keep} from './entry.mjs';\nfunction run() { svc.channel.deliver(); }\nfunction control() { keep(); }"),
		},
		"entry.mjs":              {Data: []byte(mixed)},
		"facade.mjs":             {Data: []byte(forwarding)},
		"platform.mjs":           {Data: []byte("export * as platform from './ports.mjs';")},
		"ports.mjs":              {Data: []byte("export {io as channel} from './channels.mjs';")},
		"channels.mjs":           {Data: []byte("export * as io from './delivery.mjs';")},
		"delivery.mjs":           {Data: []byte("export * from './impl.mjs'; export const version = 1;")},
		"impl.mjs":               {Data: []byte("export {dispatch as deliver} from './actions.mjs';")},
		"actions.mjs":            {Data: []byte("\nexport function dispatch() {}")},
		"competitor.mjs":         {Data: []byte("export * as service from './competing-platform.mjs';")},
		"competing-platform.mjs": {Data: []byte("export * as channel from './competing-delivery.mjs';")},
		"competing-delivery.mjs": {Data: []byte("export function deliver() {}")},
	}
	repo := codeintel.NewRepositoryIndex(files)
	var first *codeintel.Index
	for _, tc := range []struct {
		name, path, content string
		line                int
	}{
		{"local and nested relative aliases through mixed wildcard", "", "", 2},
		{"explicit nonnamespace reserves the outer name", "entry.mjs", mixed + "\nexport const service = { channel: { deliver() {} } };", 0},
		{"removing explicit reservation restores the namespace", "entry.mjs", mixed, 2},
		{"mixed wildcard ends in a cycle with no namespace", "facade.mjs", "export {service} from './entry.mjs';", 0},
		{"restoring the local alias restores the namespace", "facade.mjs", forwarding, 2},
		{"competing namespace through multiple wildcards is unresolved", "entry.mjs", mixed + "\nexport * from './competitor.mjs';", 0},
		{"explicit namespace alias wins over competing wildcards", "entry.mjs", mixed + "\nexport * from './competitor.mjs'; export {service} from './facade.mjs';", 2},
		{"moving the callable refreshes a cached namespace path", "actions.mjs", "\n\n\nexport function dispatch() {}", 4},
		{"nonnamespace intermediate prevents the callable target", "ports.mjs", "export const channel = {deliver() {}};", 0},
		{"restoring the nested alias finds the moved callable", "ports.mjs", "export {io as channel} from './channels.mjs';", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.path != "" {
				files[tc.path] = &fstest.MapFile{Data: []byte(tc.content)}
			}
			index, err := repo.Refresh(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = index
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Path != "main.mjs" || calls[0].Line != 2 || calls[0].Column != 18 || calls[0].Caller != "run" || calls[0].Name != "svc.channel.deliver" || calls[0].Kind != "call" {
				t.Fatalf("unexpected call occurrence: %+v", calls)
			}
			control := index.Calls("control")
			if len(control) != 1 {
				t.Fatalf("lost existing direct call: %+v", control)
			}
			wantTarget(t, control[0], "entry.mjs", "keep", "function", 1)
			if tc.line != 0 {
				wantTarget(t, calls[0], "actions.mjs", "dispatch", "function", tc.line)
			} else if calls[0].Target != nil {
				t.Fatalf("unproven namespace acquired a target: %+v", calls[0].Target)
			}
		})
	}
	t.Run("old snapshot retains its original target", func(t *testing.T) {
		if first == nil {
			t.Fatal("initial refresh failed")
		}
		calls := first.Calls("run")
		if len(calls) != 1 {
			t.Fatalf("lost initial call occurrence: %+v", calls)
		}
		wantTarget(t, calls[0], "actions.mjs", "dispatch", "function", 2)
	})
}
