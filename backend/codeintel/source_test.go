//go:build gotreesitter_no_copyleft

package codeintel

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDeclarationSourceForEveryLanguage(t *testing.T) {
	cases := []struct{ file, source, name, want string }{
		{"a.go", "package a\n\nfunc Run() {\n\tgo Run()\n}\n\nvar other = 1\n", "Run", "func Run() {\n\tgo Run()\n}\n"},
		{"A.java", "class A {\n  void run() {\n    run();\n  }\n}\n", "run", "  void run() {\n    run();\n  }\n"},
		{"a.js", "function run() {\n  return 1;\n}\nrun();\n", "run", "function run() {\n  return 1;\n}\n"},
		{"a.ts", "export function run(): number {\n  return 1;\n}\n", "run", "export function run(): number {\n  return 1;\n}\n"},
		{"a.py", "def run():\n    return 1\n\nrun()\n", "run", "def run():\n    return 1\n"},
		{"a.sh", "run() {\n  echo hi\n}\nrun\n", "run", "run() {\n  echo hi\n}\n"},
		{"a.ps1", "function Run {\n  1\n}\nRun\n", "Run", "function Run {\n  1\n}\n"},
		{"a.sql", "create view totals as\nselect 1 as n\nfrom items;\n", "totals", "create view totals as\nselect 1 as n\nfrom items;\n"},
		{"a.prc", "CREATE OR REPLACE PROCEDURE run IS\nBEGIN\n  NULL;\nEND run;\n/\n", "run", "CREATE OR REPLACE PROCEDURE run IS\nBEGIN\n  NULL;\nEND run;\n"},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			repository := fstest.MapFS{tc.file: {Data: []byte(tc.source)}}
			index, err := Build(context.Background(), repository)
			if err != nil {
				t.Fatal(err)
			}
			symbols := index.Symbols(tc.name)
			if len(symbols) != 1 {
				t.Fatalf("symbols = %+v (skipped %+v)", symbols, index.SkippedSources())
			}
			got, truncated, ok := index.Source(repository, symbols[0], 4096)
			// SQL statements may end on the line of their last token.
			if !ok || truncated || strings.TrimRight(got, "\n") != strings.TrimRight(tc.want, "\n") {
				t.Fatalf("source = %q truncated=%v ok=%v, endLine=%d", got, truncated, ok, symbols[0].EndLine)
			}
		})
	}
}

func TestDeclarationSourceRefusesChangedContentAndBoundsSize(t *testing.T) {
	repository := fstest.MapFS{"a.go": {Data: []byte("package a\n\nfunc Run() {\n\t// é é é\n}\n")}}
	index, err := Build(context.Background(), repository)
	if err != nil {
		t.Fatal(err)
	}
	symbol := index.Symbols("Run")[0]
	got, truncated, ok := index.Source(repository, symbol, 18)
	if !ok || !truncated || len(got) > 18 || !strings.HasPrefix(got, "func Run() {\n") {
		t.Fatalf("bounded source = %q %v %v", got, truncated, ok)
	}
	repository["a.go"] = &fstest.MapFile{Data: []byte("package a\n\nfunc Other() {}\n")}
	if got, _, ok := index.Source(repository, symbol, 4096); ok || got != "" {
		t.Fatalf("stale source returned: %q", got)
	}
}

func TestReferenceTargetsCarryTheDeclarationExtent(t *testing.T) {
	repository := fstest.MapFS{"a.py": {Data: []byte("def run():\n    return 1\n\ndef main():\n    run()\n")}}
	index, err := Build(context.Background(), repository)
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("main")
	if len(calls) != 1 || calls[0].Target == nil || calls[0].Target.EndLine != 2 {
		t.Fatalf("calls = %+v", calls)
	}
}

func TestDeclarationSourceStartsAtTheDeclarationHead(t *testing.T) {
	cases := []struct{ file, source, name, head string }{
		{"A.java", "class A {\n  @Deprecated\n  public static void\n  run() {\n  }\n}\n", "run", "  @Deprecated\n"},
		{"a.py", "@dec\ndef run():\n    pass\n", "run", "@dec\n"},
		{"a.py", "@dec\nclass Box:\n    pass\n", "Box", "@dec\n"},
		{"a.go", "package a\n\nfunc\nrun() {\n}\n", "run", "func\n"},
		{"a.js", "export const\nrun = () => {\n};\n", "run", "export const\n"},
		{"a.sql", "CREATE\nTABLE totals (\n  n int\n);\n", "totals", "CREATE\n"},
		{"f.sql", "CREATE OR REPLACE FUNCTION\nrun() RETURNS int AS $$ select 1 $$ LANGUAGE sql;\n", "run", "CREATE OR REPLACE FUNCTION\n"},
		{"a.prc", "CREATE OR REPLACE PROCEDURE\nrun IS\nBEGIN\n  NULL;\nEND;\n/\n", "run", "CREATE OR REPLACE PROCEDURE\n"},
	}
	for _, tc := range cases {
		repository := fstest.MapFS{tc.file: {Data: []byte(tc.source)}}
		index, err := Build(context.Background(), repository)
		if err != nil {
			t.Fatal(err)
		}
		symbols := index.Symbols(tc.name)
		if len(symbols) != 1 {
			t.Errorf("%s: symbols = %+v %+v", tc.file, symbols, index.SkippedSources())
			continue
		}
		if got, _, ok := index.Source(repository, symbols[0], 4096); !ok || !strings.HasPrefix(got, tc.head) {
			t.Errorf("%s %s: source = %q", tc.file, tc.name, got)
		}
	}
}
