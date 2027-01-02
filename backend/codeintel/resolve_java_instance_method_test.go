//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaExplicitInstanceMethods(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		query        string
		line         int
	}{
		{"public method", "class Runner {\n public void work() {}\n void run() { this.work(); } }", "this.work", 2},
		{"protected method", "class Runner {\n protected void work() {}\n void run() { this.work(); } }", "this.work", 2},
		{"package method and comment-only arguments", "class Runner {\n void work(/* empty */) {}\n void run() { this.work(/* empty */); } }", "this.work", 2},
		{"explicit receiver parameter", "class Runner {\n void work(Runner this) {}\n void run() { this.work(); } }", "this.work", 2},
		{"receiver plus real argument", "class Runner { void work(Runner this, int n) {} void run() { this.work(1); } }", "this.work", 0},
		{"legacy private receiver result unchanged", "class Runner { private void work(Runner this) {} void run() { this.work(); } }", "this.work", 0},
		{"legacy private method", "class Runner {\n private void work() {}\n void run() { this.work(); } }", "this.work", 2},
		{"unqualified result unchanged", "class Runner { void work() {} void run() { work(); } }", "work", 0},
		{"overload set", "class Runner { void work() {} void work(int n) {} void run() { this.work(); } }", "this.work", 0},
		{"inherited scope is uncertain", "class Runner extends Base { void work() {} void run() { this.work(); } }", "this.work", 0},
		{"static context", "class Runner { void work() {} static void run() { this.work(); } }", "this.work", 0},
		{"static target is not an instance method", "class Runner { static void work() {} void run() { this.work(); } }", "this.work", 0},
		{"different argument list", "class Runner { void work(int n) {} void run() { this.work(1); } }", "this.work", 0},
		{"ignorable competing spelling", "class Runner { void wo\u200crk(int n) {} void work() {} void run() { this.work(); } }", "this.work", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{"Runner.java": {Data: []byte(tc.source)}})
			if err != nil {
				t.Fatal(err)
			}
			for _, refs := range [][]codeintel.Reference{index.Calls("run"), index.References(tc.query)} {
				if len(refs) != 1 || refs[0].Name != tc.query || refs[0].Caller != "run" || refs[0].Kind != "call" {
					t.Fatalf("method call: %+v", refs)
				}
				if tc.line > 0 {
					wantTarget(t, refs[0], "Runner.java", "work", "method", tc.line)
				} else if refs[0].Target != nil {
					t.Fatalf("incorrect method destination: %+v", refs[0].Target)
				}
			}
		})
	}
}
