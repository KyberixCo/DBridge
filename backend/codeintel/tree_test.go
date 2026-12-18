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

func TestIndexJavaAndJavaScript(t *testing.T) {
	tests := []struct {
		name, file, source, language, declaration, declarationKind, caller, callee string
		callLine                                                                   int
	}{
		{
			name: "Java method and qualified invocation", file: "Invoice.java",
			source:   "class Invoice {\n  void submit() {\n    gateway.send();\n  }\n}\n",
			language: "java", declaration: "Invoice", declarationKind: "class",
			caller: "submit", callee: "gateway.send", callLine: 3,
		},
		{
			name: "Java compact record constructor", file: "Job.java",
			source:   "record Job(String value) {\n  Job {\n    checks.verify(value);\n  }\n}\n",
			language: "java", declaration: "Job", declarationKind: "constructor",
			caller: "Job", callee: "checks.verify", callLine: 3,
		},
		{
			name: "JavaScript arrow function in a module", file: "invoice.mjs",
			source:   "export const submit = () => {\n  gateway.send();\n  // gateway.send();\n};\n",
			language: "javascript", declaration: "submit", declarationKind: "function",
			caller: "submit", callee: "gateway.send", callLine: 2,
		},
		{
			name: "JavaScript JSX component", file: "view.jsx",
			source:   "export function View() {\n  return <div>{renderText()}</div>;\n}\n",
			language: "javascript", declaration: "View", declarationKind: "function",
			caller: "View", callee: "renderText", callLine: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(context.Background(), fstest.MapFS{
				tc.file: {Data: []byte(tc.source)},
			})
			if err != nil {
				t.Fatal(err)
			}
			symbols := index.Symbols(tc.declaration)
			if !slices.ContainsFunc(symbols, func(symbol codeintel.Symbol) bool {
				return symbol.Language == tc.language && symbol.Kind == tc.declarationKind && symbol.Path == tc.file
			}) {
				t.Fatalf("declarations: %+v", symbols)
			}
			calls := index.Calls(tc.caller)
			if len(calls) != 1 || calls[0].Name != tc.callee || calls[0].Line != tc.callLine || calls[0].Path != tc.file {
				t.Fatalf("calls: %+v", calls)
			}
			if refs := index.References(tc.callee); len(refs) != 1 || refs[0] != calls[0] {
				t.Fatalf("references: %+v", refs)
			}
		})
	}
}

func TestIndexKeepsHealthyFilesWhenParserHitsLimit(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{
		"dist/app.min.js": {Data: []byte("export function bundle(){" + strings.Repeat("console.log(1);", 27000) + "}")},
		"src/main.go":     {Data: []byte("package main; func Keep() { show() }")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := index.Symbols("Keep"); len(got) != 1 {
		t.Fatalf("healthy source declarations: %+v", got)
	}
	want := []codeintel.SkippedSource{{Path: "dist/app.min.js", Reason: "parser_resource_limit"}}
	// Allocator reuse can let the same valid file fit on a later parse.
	if got := index.SkippedSources(); len(got) == 0 {
		if symbols := index.Symbols("bundle"); len(symbols) != 1 {
			t.Fatalf("accepted bundle was neither indexed nor reported skipped: %+v", symbols)
		}
	} else if !slices.Equal(got, want) {
		t.Fatalf("skipped sources: %+v; want %+v", got, want)
	}
}
