//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptGroupedGeneratorAttribution(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"main.mjs":   {Data: []byte("import * as api from './module.mjs';\nconst run = ( // outer\n (async function* named() { yield api.generate(); }) /* inner */\n);")},
		"module.mjs": {Data: []byte("\nexport const ignored = 0, generate = (((function* () {})));")},
	})
	if err != nil {
		t.Fatal(err)
	}
	symbols := index.Symbols("run")
	if len(symbols) != 1 || symbols[0].Kind != "function" || symbols[0].Path != "main.mjs" || symbols[0].Line != 2 {
		t.Errorf("grouped generator symbol: %+v", symbols)
	}
	calls := index.Calls("run")
	if len(calls) != 1 || calls[0].Name != "api.generate" || calls[0].Kind != "call" ||
		calls[0].Caller != "run" || calls[0].Path != "main.mjs" || calls[0].Line != 3 {
		t.Fatalf("wanted exactly the namespace call attributed to run: %+v", calls)
	}
	wantTarget(t, calls[0], "module.mjs", "generate", "function", 2)
}

func TestJavaScriptGroupingPreservesOtherInitializers(t *testing.T) {
	for _, tc := range []struct {
		name, file, source string
		wantValidVariable  bool
	}{
		{"immediately invoked initializer", "main.mjs", "const launch = (((() => {}))()); function run() { launch(); }", true},
		{"member initializer", "main.mjs", "const launch = (((() => {}).bind)(null)); function run() { launch(); }", true},
		{"grouped TypeScript initializer", "main.ts", "const launch: () => void = ((() => {})); function run() { launch(); }", true},
		{"malformed grouping", "main.mjs", "const launch = ((() => {}); function run() { launch(); }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{tc.file: {Data: []byte(tc.source)}})
			if err != nil {
				t.Fatal(err)
			}
			symbols := index.Symbols("launch")
			calls := index.Calls("run")
			if tc.wantValidVariable && (len(symbols) != 1 || len(calls) != 1 || calls[0].Name != "launch") {
				t.Fatalf("expected an ordinary variable and syntactic call: symbols %+v; calls %+v", symbols, calls)
			}
			for _, s := range symbols {
				if s.Kind != "variable" {
					t.Errorf("unsupported initializer classified as %+v", s)
				}
			}
			for _, call := range calls {
				if call.Target != nil {
					t.Errorf("unsupported initializer got a destination: %+v", call.Target)
				}
			}
		})
	}
}
