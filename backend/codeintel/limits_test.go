package codeintel

import (
	"context"
	"slices"
	"testing"
	"testing/fstest"
)

func TestParserLimitReportsOmissionWithoutLosingOtherFiles(t *testing.T) {
	index, err := build(context.Background(), fstest.MapFS{
		"big.js":  {Data: []byte("function limited() {}")},
		"main.go": {Data: []byte("package main; func Keep() {}")},
	}, func(path string) extract {
		if path == "big.js" {
			return func(string, []byte) ([]Symbol, []Reference, error) {
				return nil, nil, errParserLimit
			}
		}
		return parserFor(path)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []SkippedSource{{Path: "big.js", Reason: "parser_resource_limit"}}
	if got := index.SkippedSources(); !slices.Equal(got, want) {
		t.Fatalf("skipped sources: %+v; want %+v", got, want)
	}
	if got := index.Symbols("Keep"); len(got) != 1 {
		t.Fatalf("healthy source declarations: %+v", got)
	}
}
