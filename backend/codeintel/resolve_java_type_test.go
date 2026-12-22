//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaDirectTypeReferences(t *testing.T) {
	const imported = "package app; import lib.Shape; class Runner { Shape field; Shape read(Shape input) { Shape local = input; return local; } }"
	const declaration = "package lib;\npublic interface Shape {}"
	for _, tc := range []struct {
		name, caller, declaration, duplicate, targetKind string
		count                                            int
	}{
		{"imported field, return, parameter and local", imported, declaration, "", "interface", 4},
		{"package-local lookup", "package lib; class Runner { Shape field; }", declaration, "", "interface", 1},
		{"generic parameter shadows the import", "package app; import lib.Shape; class Runner<Shape> { Shape field; }", declaration, "", "", 1},
		{"ignorable character in shadowing type parameter", "package app; import lib.Shape; class Runner<Sha\u200cpe> { Shape field; }", declaration, "", "", 1},
		{"interface constant is a type occurrence", "package app; import lib.Shape; interface Runner { Shape DEFAULT = null; }", declaration, "", "", 1},
		{"ignorable character in competing type", imported, declaration, "package lib; public interface Sha\u200cpe {}", "", 4},
		{"nested type shadows the import", "package app; import lib.Shape; class Runner { class Shape {} Shape field; }", declaration, "", "", 1},
		{"unindexed type", "package app; class Runner { Shape field; }", declaration, "", "", 1},
		{"duplicate indexed type", imported, declaration, declaration, "", 4},
		{"nonpublic type", imported, "package lib;\ninterface Shape {}", "", "", 4},
		{"inherited member type may shadow", "package app; import lib.Shape; class Runner extends Base { Shape field; }", declaration, "", "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{
				"Runner.java":    {Data: []byte(tc.caller)},
				"lib/Shape.java": {Data: []byte(tc.declaration)},
			}
			if tc.duplicate != "" {
				files["alternate/Shape.java"] = &fstest.MapFile{Data: []byte(tc.duplicate)}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References("Shape")
			if len(refs) != tc.count || len(index.Calls("")) != 0 {
				t.Fatalf("type occurrences: %+v", refs)
			}
			for _, ref := range refs {
				if ref.Name != "Shape" || ref.Kind != "type" || ref.Path != "Runner.java" || ref.Line != 1 || ref.Column <= 1 {
					t.Fatalf("type occurrence: %+v", ref)
				}
				if tc.targetKind != "" {
					wantTarget(t, ref, "lib/Shape.java", "Shape", tc.targetKind, 2)
				} else if ref.Target != nil {
					t.Fatalf("incorrect type destination: %+v", ref.Target)
				}
			}
		})
	}
}
