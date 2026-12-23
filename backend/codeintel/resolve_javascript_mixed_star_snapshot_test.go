//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptMixedStarSnapshotPrecedence(t *testing.T) {
	files := fstest.MapFS{
		"leaf/api.mjs":     {Data: []byte("export function send() {}\nexport function halt() {}\nexport default function launch() {}")},
		"bridge/cap.mjs":   {Data: []byte("export * from './mixed.mjs';")},
		"bridge/mixed.mjs": {Data: []byte("export * from '../leaf/api.mjs';\nexport { absent as halt } from './missing.mjs';")},
		"facade.mjs":       {Data: []byte("export * as ops from './bridge/cap.mjs';")},
		"forward.mjs":      {Data: []byte("export { send as deliver } from './bridge/cap.mjs';")},
		"use.mjs":          {Data: []byte("import {ops} from './facade.mjs';\nimport {deliver as send} from './forward.mjs';\nimport launch from './bridge/cap.mjs';\nfunction run() { ops.send(); ops.halt(); send(); launch(); }")},
	}
	repo := codeintel.NewRepositoryIndex(files)
	refresh := func() *codeintel.Index {
		t.Helper()
		index, err := repo.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return index
	}
	check := func(t *testing.T, index *codeintel.Index, send, halt bool) {
		t.Helper()
		calls := index.Calls("run")
		if len(calls) != 4 {
			t.Fatalf("expected four calls, got %+v", calls)
		}
		wantNames := map[string]bool{"ops.send": true, "ops.halt": true, "send": true, "launch": true}
		for _, got := range calls {
			if got.Path != "use.mjs" || got.Line != 4 || got.Kind != "call" {
				t.Fatalf("wrong occurrence: %+v", got)
			}
			if !wantNames[got.Name] {
				t.Fatalf("unexpected or duplicate call: %+v", got)
			}
			delete(wantNames, got.Name)
			switch {
			case send && (got.Name == "ops.send" || got.Name == "send"):
				wantTarget(t, got, "leaf/api.mjs", "send", "function", 1)
			case halt && got.Name == "ops.halt":
				wantTarget(t, got, "leaf/api.mjs", "halt", "function", 2)
			case got.Target != nil:
				t.Fatalf("unexpected target for %s: %+v", got.Name, got.Target)
			}
		}
		refs := index.References("deliver")
		if len(refs) != 1 || refs[0].Kind != "export" || refs[0].Path != "forward.mjs" {
			t.Fatalf("wrong forwarding occurrence: %+v", refs)
		}
		if send {
			wantTarget(t, refs[0], "leaf/api.mjs", "send", "function", 1)
		} else if refs[0].Target != nil {
			t.Fatalf("unexpected forwarding target: %+v", refs[0].Target)
		}
	}
	first := refresh()
	t.Run("missing explicit alias reserves only its name", func(t *testing.T) { check(t, first, true, false) })
	files["bridge/mixed.mjs"] = &fstest.MapFile{Data: []byte("export * from '../leaf/api.mjs';\nexport var send = null;")}
	second := refresh()
	t.Run("direct nonfunction changes reservation across refresh", func(t *testing.T) { check(t, second, false, true) })
	t.Run("published snapshot remains unchanged", func(t *testing.T) { check(t, first, true, false) })
	files["bridge/mixed.mjs"] = &fstest.MapFile{Data: []byte("export * from './cap.mjs';\nexport var own = null;")}
	cycle := refresh()
	t.Run("mixed-to-pure cycle stops both routes", func(t *testing.T) { check(t, cycle, false, false) })
	files["bridge/mixed.mjs"] = &fstest.MapFile{Data: []byte("export * from '../leaf/api.mjs';\nexport * as other from '../leaf/api.mjs';")}
	namespace := refresh()
	t.Run("coexisting namespace excludes the unsupported star", func(t *testing.T) { check(t, namespace, false, false) })
}
