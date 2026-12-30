//go:build gotreesitter_no_copyleft

package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

// PL/SQL completion gate: one server and cache answer symbols, references and
// calls while the declarations behind them move, disappear and return.
func TestPLSQLAcceptanceThroughStdio(t *testing.T) {
	const spec = "CREATE OR REPLACE PACKAGE ledger AS\n  PROCEDURE post(id NUMBER);\nEND ledger;\n/\n"
	const provider = "CREATE OR REPLACE PACKAGE BODY ledger AS\n  PROCEDURE post(id NUMBER) IS BEGIN NULL; END post;\nEND ledger;\n/\n"
	fixtures := map[string]string{
		"ledger.pks": spec,
		"report.prc": "CREATE OR REPLACE PROCEDURE report IS\nBEGIN\n  ledger.post(1);\n  missing(2);\n  dbms_output.put_line(3);\nEND;\n/\n",
		"shadow.prc": "CREATE OR REPLACE PROCEDURE shadow IS ledger obj;\nBEGIN\n  ledger.post(1);\nEND;\n/\n",
	}
	server, root := newCodeTargetTestServer(t, fixtures)
	read := func(t *testing.T, tool, name string) []codeintel.Reference {
		t.Helper()
		request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":{"name":%q,"limit":100}}}`+"\n", tool, name)
		matches, payload := readCodeTargetMatches(t, server, request)
		if strings.Contains(payload, root) {
			t.Fatalf("server returned absolute root: %s", payload)
		}
		return matches
	}
	destination := func(target *codeintel.Symbol) string {
		if target == nil {
			return ""
		}
		return fmt.Sprintf("%s:%d %s %s", target.Path, target.Line, target.Kind, target.Name)
	}
	for _, step := range []struct {
		name    string
		shift   int
		deleted bool
	}{
		{"initial", 0, false},
		{"moved", 2, false},
		{"deleted", 0, true},
		{"restored", 0, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			lib := filepath.Join(root, "ledger.pkb")
			if step.deleted {
				if err := os.Remove(lib); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(lib, []byte(strings.Repeat("\n", step.shift)+provider), 0o600); err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("ledger.pkb:%d procedure post", 2+step.shift)
			symbols := 2
			if step.deleted {
				// The specification takes over when the body is gone.
				want, symbols = "ledger.pks:2 procedure post", 1
			}
			if declarations := read(t, "code_symbols", "post"); len(declarations) != symbols {
				t.Fatalf("wrong symbols: %+v", declarations)
			}
			calls := read(t, "code_calls", "report")
			expected := map[string]string{"ledger.post": want, "missing": "", "dbms_output.put_line": ""}
			if len(calls) != len(expected) {
				t.Errorf("calls = %+v", calls)
			}
			for _, call := range calls {
				if got := destination(call.Target); got != expected[call.Name] {
					t.Errorf("%s destination = %q; want %q", call.Name, got, expected[call.Name])
				}
			}
			references := read(t, "code_references", "ledger.post")
			if len(references) != 2 {
				t.Errorf("references = %+v", references)
			}
			for _, ref := range references {
				expect := want
				if ref.Path == "shadow.prc" {
					expect = ""
				}
				if got := destination(ref.Target); got != expect {
					t.Errorf("%s destination = %q; want %q", ref.Path, got, expect)
				}
			}
		})
	}
}
