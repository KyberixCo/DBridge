//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptNamespaceMergeIndependent(t *testing.T) {
	const (
		entry = "export * from './left.mjs'; export * from './right.mjs';"
		space = "export * as tools from './leaf.mjs';"
	)
	files := fstest.MapFS{
		"app.mjs":    {Data: []byte("import * as root from './entry.mjs'; function run(){ root.tools.work(); }")},
		"direct.mjs": {Data: []byte("import {stable} from './entry.mjs'; function compatibility(){ stable(); }")},
		"entry.mjs":  {Data: []byte(entry)},
		"left.mjs":   {Data: []byte("export const unrelated = 1;")},
		"right.mjs":  {Data: []byte("export function stable() {}")},
		"helper.mjs": {Data: []byte("export * as origin from './leaf.mjs';")},
		"leaf.mjs":   {Data: []byte("export const work = () => {};")},
		"alt.mjs":    {Data: []byte("export function work() {}")},
	}
	repo := codeintel.NewRepositoryIndex(files)
	check := func(t *testing.T, index *codeintel.Index, target string, line int) {
		t.Helper()
		calls := index.Calls("run")
		if len(calls) != 1 || calls[0].Kind != "call" || calls[0].Name != "root.tools.work" || calls[0].Path != "app.mjs" || calls[0].Line != 1 {
			t.Fatalf("call occurrence changed: %+v", calls)
		}
		r := calls[0]
		if refs := index.References(r.Name); len(refs) != 1 || refs[0].Location != r.Location || refs[0].Kind != r.Kind || refs[0].Caller != r.Caller {
			t.Fatalf("reference occurrence changed: %+v", refs)
		}
		if target == "" {
			if r.Target != nil {
				t.Fatalf("unexpected target: %+v", r.Target)
			}
		} else if r.Target == nil || r.Target.Path != target || r.Target.Name != "work" || r.Target.Kind != "function" || r.Target.Line != line {
			t.Fatalf("target = %+v; want %s:%d work", r.Target, target, line)
		}
	}
	if initial, err := repo.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	} else {
		calls := initial.Calls("compatibility")
		if len(calls) != 1 || calls[0].Target == nil || calls[0].Target.Name != "stable" || calls[0].Target.Path != "right.mjs" {
			t.Fatalf("existing function lookup changed: %+v", calls)
		}
	}

	for _, tc := range []struct {
		name, root, left, right, target string
		line                            int
	}{
		{"unique beside explicit indirect disjoint slot", entry, space, "export {origin as utilities} from './helper.mjs';", "leaf.mjs", 1},
		{"same identity via local alias and one mixed star", entry, space, "import {origin as ns} from './through.mjs'; export {ns as tools};", "leaf.mjs", 1},
		{"competing namespace with same function spelling", entry, space, "export * as tools from './alt.mjs';", "", 0},
		{"competing function alias is not absence", entry, space, "export {work as tools} from './alt.mjs';", "", 0},
		{"opaque sibling is not absence", entry, space, "export * from './not_indexed.mjs';", "", 0},
		{"cyclic explicit alias is not absence", entry, space, "export {tools} from './right.mjs';", "", 0},
		{"bare wildcard self cycle is harmless", entry, space, "export * from './right.mjs';", "leaf.mjs", 1},
		{"mixed inner override masks the namespace", entry, "export * from './toolexport.mjs'; export const tools = {};", "export {};", "", 0},
		{"entry explicit alias beats distinct wildcard namespaces", entry + "export {origin as tools} from './helper.mjs';", space, "export * as tools from './alt.mjs';", "leaf.mjs", 1},
		{"namespace absent from all branches", entry, "export const alt = 0;", "export {};", "", 0},
		{"alias inside merge proven through another merge", entry, space, "export {tools} from './nestedmerge.mjs';", "leaf.mjs", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files["through.mjs"] = &fstest.MapFile{Data: []byte("export * from './helper.mjs'; export const other = 1;")}
			files["toolexport.mjs"] = &fstest.MapFile{Data: []byte(space)}
			files["nestedmerge.mjs"] = &fstest.MapFile{Data: []byte("export * from './toolexport.mjs'; export * from './helper.mjs';")}
			files["entry.mjs"] = &fstest.MapFile{Data: []byte(tc.root)}
			files["left.mjs"] = &fstest.MapFile{Data: []byte(tc.left)}
			files["right.mjs"] = &fstest.MapFile{Data: []byte(tc.right)}
			index, err := repo.Refresh(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			check(t, index, tc.target, tc.line)
		})
	}

	t.Run("move delete and restore leaf without mutating the old snapshot", func(t *testing.T) {
		files["entry.mjs"] = &fstest.MapFile{Data: []byte(entry)}
		files["left.mjs"] = &fstest.MapFile{Data: []byte(space)}
		files["right.mjs"] = &fstest.MapFile{Data: []byte("export {};")}
		files["leaf.mjs"] = &fstest.MapFile{Data: []byte("export const work = () => {};")}
		first, err := repo.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		check(t, first, "leaf.mjs", 1)
		for _, step := range []struct {
			source, target string
			line           int
		}{
			{"\n\nexport const work = () => {};", "leaf.mjs", 3},
			{"", "", 0},
			{"\nexport function work() {}", "leaf.mjs", 2},
		} {
			if step.source == "" {
				delete(files, "leaf.mjs")
			} else {
				files["leaf.mjs"] = &fstest.MapFile{Data: []byte(step.source)}
			}
			next, err := repo.Refresh(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			check(t, next, step.target, step.line)
			check(t, first, "leaf.mjs", 1)
		}
	})
}
