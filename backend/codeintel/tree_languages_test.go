//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"context"
	"slices"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestIndexAdditionalTreeLanguages(t *testing.T) {
	tests := []struct {
		file, source, language, symbol, kind, caller, target, relation string
	}{
		{
			file: "submit.ts", language: "typescript", symbol: "Entry", kind: "interface",
			caller: "submit", target: "gateway.send",
			source: "interface Entry { value: string }\nexport const submit = (value: string) => gateway.send(value);",
		},
		{
			file: "View.tsx", language: "typescript", symbol: "View", kind: "function",
			caller: "View", target: "renderText",
			source: "export function View() { return <section>{renderText()}</section>; }",
		},
		{
			file: "deploy.sh", language: "bash", symbol: "deploy", kind: "function",
			caller: "deploy", target: "prepare",
			source: "function deploy() { prepare --flag; \"$dynamic\"; }\n# prepare\n",
		},
		{
			file: "deploy.psm1", language: "powershell", symbol: "Invoke-Deploy", kind: "function",
			caller: "Invoke-Deploy", target: "Write-Output",
			source: "function Invoke-Deploy { Write-Output 'hello'; }\n# Write-Output\n",
		},
		{
			file: "worker.py", language: "python", symbol: "Worker", kind: "class",
			caller: "run", target: "engine.send",
			source: "class Worker:\n    def run(self):\n        engine.send()\n",
		},
		{
			file: "schema.sql", language: "sql", symbol: "queue", kind: "view",
			caller: "queue", target: "normalize", relation: "sales.invoices",
			source: "CREATE TABLE sales.invoices (id INTEGER);\nCREATE VIEW queue AS SELECT normalize(id) FROM sales.invoices AS inv;\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			index, err := codeintel.Build(context.Background(), fstest.MapFS{
				tt.file: {Data: []byte(tt.source)},
			})
			if err != nil {
				t.Fatal(err)
			}
			got := index.Symbols(tt.symbol)
			if len(got) != 1 || got[0].Language != tt.language || got[0].Kind != tt.kind || got[0].Path != tt.file {
				t.Fatalf("symbols: %+v", got)
			}
			calls := index.Calls(tt.caller)
			if len(calls) != 1 || calls[0].Name != tt.target || calls[0].Path != tt.file {
				t.Fatalf("calls: %+v", calls)
			}
			if refs := index.References(tt.target); !slices.Equal(refs, calls) {
				t.Fatalf("references: %+v; want %+v", refs, calls)
			}
			if tt.relation != "" {
				refs := index.References(tt.relation)
				if len(refs) != 1 || refs[0].Kind != "relation" || refs[0].Caller != tt.caller || refs[0].Path != tt.file {
					t.Fatalf("relation references: %+v", refs)
				}
			}
		})
	}
}
