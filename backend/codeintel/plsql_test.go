//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestIndexOraclePLSQLPackage(t *testing.T) {
	const source = `-- Oracle script
CREATE OR REPLACE PACKAGE BODY billing AS
  PROCEDURE settle IS BEGIN
    ledger.post(123);
  END settle;
  FUNCTION quote(amount NUMBER) RETURN NUMBER IS BEGIN
    RETURN ledger.quote(amount);
  END quote;
END billing;
/
`
	for _, name := range []string{"billing.pkb", "billing.sql"} {
		t.Run(name, func(t *testing.T) {
			index, err := codeintel.Build(context.Background(), fstest.MapFS{name: {Data: []byte(source)}})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []struct{ name, kind string }{
				{"billing", "package"}, {"settle", "procedure"}, {"quote", "function"},
			} {
				got := index.Symbols(want.name)
				if len(got) != 1 || got[0].Kind != want.kind || got[0].Language != "plsql" || got[0].Path != name {
					t.Fatalf("symbol %s: %+v", want.name, got)
				}
			}
			for _, want := range []struct {
				routine, target string
				line            int
			}{
				{"settle", "ledger.post", 4}, {"quote", "ledger.quote", 7},
			} {
				got := index.Calls(want.routine)
				if len(got) != 1 || got[0].Name != want.target || got[0].Line != want.line {
					t.Fatalf("calls from %s: %+v", want.routine, got)
				}
				if refs := index.References(want.target); !slices.Equal(refs, got) {
					t.Fatalf("references %s: %+v", want.target, refs)
				}
			}
		})
	}
}

func TestIndexBoundsOversizedOracleFile(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{
		"large.pkb": {Data: []byte(strings.Repeat("-- comment\n", 30000))},
		"small.go":  {Data: []byte("package main; func Keep() {}")},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []codeintel.SkippedSource{{Path: "large.pkb", Reason: "parser_resource_limit"}}
	if got := index.SkippedSources(); !slices.Equal(got, want) || len(index.Symbols("Keep")) != 1 {
		t.Fatalf("skipped sources: %+v; healthy symbols: %+v", got, index.Symbols("Keep"))
	}
}

func TestIndexOraclePackageSpecification(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{
		"accounting.pks": {Data: []byte("CREATE OR REPLACE PACKAGE accounting AS PROCEDURE close_books; PROCEDURE post_book(id NUMBER); END accounting;\n/")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"close_books", "post_book"} {
		if got := index.Symbols(name); len(got) != 1 || got[0].Kind != "procedure" || got[0].Path != "accounting.pks" {
			t.Fatalf("procedure %s: %+v", name, got)
		}
	}
}

func TestIndexOmitsInvalidOracleCalls(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{
		"malformed.pkb": {Data: []byte("CREATE OR REPLACE PACKAGE BODY accounting AS PROCEDURE close_books IS BEGIN accounting.rollup(1) END close_books; END accounting;\n/")},
		"healthy.go":    {Data: []byte("package main; func Keep() {}")},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []codeintel.SkippedSource{{Path: "malformed.pkb", Reason: "syntax_error"}}
	if got := index.SkippedSources(); !slices.Equal(got, want) || len(index.Calls("close_books")) > 0 || len(index.Symbols("Keep")) != 1 {
		t.Fatalf("omissions: %+v; calls: %+v; healthy symbols: %+v", got, index.Calls("close_books"), index.Symbols("Keep"))
	}
}
