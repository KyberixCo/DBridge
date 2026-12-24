//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptMixedMultiStarNamespaceRefresh(t *testing.T) {
	const stars = "export * from './left.mjs'; export * from './right.mjs';"
	files := fstest.MapFS{
		"main.mjs":   {Data: []byte("import {api} from './facade.mjs'; function run() { api.work(); }")},
		"facade.mjs": {Data: []byte("export * as api from './bridge.mjs';")},
		"bridge.mjs": {Data: []byte("export * from './entry.mjs'; export class Bridge {}")},
		"left.mjs":   {Data: []byte("export * from './leaf.mjs'; export const version = 1;")},
		"right.mjs":  {Data: []byte("export * from './leaf.mjs';")},
		"leaf.mjs":   {Data: []byte("export function work() {}")},
		"other.mjs":  {Data: []byte("export function work() {}")},
	}
	cache := codeintel.NewRepositoryIndex(files)
	check := func(t *testing.T, snapshot *codeintel.Index, path string, line int) {
		t.Helper()
		calls := snapshot.Calls("run")
		if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Path != "main.mjs" {
			t.Fatalf("call occurrence changed: %+v", calls)
		}
		if path != "" {
			wantTarget(t, calls[0], path, "work", "function", line)
		} else if calls[0].Target != nil {
			t.Fatalf("unexpected destination: %+v", calls[0].Target)
		}
	}
	var first *codeintel.Index
	for _, tc := range []struct {
		name, entry, right, target string
		line                       int
	}{
		{"same declaration through two branches", stars + "export class Marker {}", "export * from './leaf.mjs';", "leaf.mjs", 1},
		{"different origins conflict", stars + "export class Marker {}", "export * from './other.mjs';", "", 0},
		{"direct explicit declaration wins", stars + "\nexport const work = () => {};", "export * from './other.mjs';", "entry.mjs", 2},
		{"noncallable explicit slot masks the shared origin", stars + "export class work {}", "export * from './leaf.mjs';", "", 0},
		{"unresolved alias masks the shared origin", stars + "export {missing as work} from './other.mjs';", "export * from './leaf.mjs';", "", 0},
		{"explicit alias wins over different origins", stars + "export {work} from './other.mjs';", "export * from './other.mjs';", "other.mjs", 1},
		{"shared origin restored", stars + "export class Marker {}", "export * from './leaf.mjs';", "leaf.mjs", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files["entry.mjs"] = &fstest.MapFile{Data: []byte(tc.entry)}
			files["right.mjs"] = &fstest.MapFile{Data: []byte(tc.right)}
			snapshot, err := cache.Refresh(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if first == nil {
				first = snapshot
			}
			check(t, snapshot, tc.target, tc.line)
		})
	}
	if first != nil {
		t.Run("previous snapshot retains its destination", func(t *testing.T) {
			check(t, first, "leaf.mjs", 1)
		})
	}
}
