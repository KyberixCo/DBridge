//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaExplicitInstanceFields(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		count, line  int
	}{
		{"same class, read and write", "class Runner {\n private int count;\n int update(int count) { this.count = count; return this.count; }\n}", 2, 2},
		{"second declarator, comment extras", "class Runner {\n int other, count;\n int read() { return this /* receiver */ . /* name */ count; }\n}", 1, 2},
		{"field on another receiver excluded", "class Runner { int count; int read(Runner other) { return other.count; } }", 0, 0},
		{"missing field", "class Runner { int read() { return this.count; } }", 1, 0},
		{"duplicate field", "class Runner { int count; int count; int read() { return this.count; } }", 1, 0},
		{"static declared field", "class Runner { static int count; int read() { return this.count; } }", 1, 0},
		{"static caller", "class Runner { int count; static int read() { return this.count; } }", 1, 0},
		{"explicit inheritance", "class Runner extends Base { int read() { return this.count; } }", 1, 0},
		{"nested class receiver", "class Runner { int count; class Nested { int read() { return this.count; } } }", 1, 0},
		{"ignorable duplicate spelling", "class Runner { int count; int cou\u200cnt; int read() { return this.count; } }", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{"Runner.java": {Data: []byte(tc.source)}})
			if err != nil {
				t.Fatal(err)
			}
			refs := index.References("this.count")
			if len(refs) != tc.count || len(index.Calls("")) != 0 {
				t.Fatalf("field occurrences: %+v", refs)
			}
			for _, ref := range refs {
				if ref.Name != "this.count" || ref.Kind != "field" || ref.Path != "Runner.java" {
					t.Fatalf("field occurrence: %+v", ref)
				}
				if tc.line > 0 {
					wantTarget(t, ref, "Runner.java", "count", "variable", tc.line)
				} else if ref.Target != nil {
					t.Fatalf("incorrect field destination: %+v", ref.Target)
				}
			}
		})
	}
}
