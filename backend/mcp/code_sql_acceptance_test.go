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

// SQL completion gate: one server and cache answer symbols, references and
// calls while the declarations behind them move, disappear and return.
func TestSQLAcceptanceThroughStdio(t *testing.T) {
	const provider = `CREATE TABLE orders (id int);
CREATE VIEW open_orders AS SELECT id FROM orders;
CREATE FUNCTION order_total(a int) RETURNS int LANGUAGE sql AS $$ SELECT a $$;
`
	fixtures := map[string]string{
		"report.sql": `CREATE VIEW report AS SELECT order_total(1), count(1), missing(2) FROM orders;
SELECT * FROM open_orders;
WITH orders AS (SELECT 1) SELECT * FROM orders;
`,
		"shifted.sql": "SET search_path TO x;\nCREATE VIEW shifted AS SELECT order_total(1) FROM orders;\n",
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
			lib := filepath.Join(root, "schema.sql")
			if step.deleted {
				if err := os.Remove(lib); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(lib, []byte(strings.Repeat("\n", step.shift)+provider), 0o600); err != nil {
				t.Fatal(err)
			}
			declared := func(line int, kind, name string) string {
				if step.deleted {
					return ""
				}
				return fmt.Sprintf("schema.sql:%d %s %s", line+step.shift, kind, name)
			}
			declarations := read(t, "code_symbols", "order_total")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "schema.sql" || declarations[0].Line != 3+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}
			want := map[string]string{"order_total": declared(3, "function", "order_total"), "count": "", "missing": ""}
			calls := read(t, "code_calls", "report")
			if len(calls) != len(want) {
				t.Errorf("calls = %+v", calls)
			}
			for _, call := range calls {
				if got := destination(call.Target); got != want[call.Name] {
					t.Errorf("%s destination = %q; want %q", call.Name, got, want[call.Name])
				}
			}
			relations := map[string]string{
				"report.sql:1":  declared(1, "table", "orders"),
				"report.sql:3":  "",
				"shifted.sql:2": "",
			}
			if !step.deleted {
				relations["schema.sql:"+fmt.Sprint(2+step.shift)] = declared(1, "table", "orders")
			}
			references := read(t, "code_references", "orders")
			if len(references) != len(relations) {
				t.Errorf("references = %+v", references)
			}
			for _, ref := range references {
				at := fmt.Sprintf("%s:%d", ref.Path, ref.Line)
				if got := destination(ref.Target); got != relations[at] {
					t.Errorf("%s destination = %q; want %q", at, got, relations[at])
				}
			}
			views := read(t, "code_references", "open_orders")
			if len(views) != 1 || destination(views[0].Target) != declared(2, "view", "open_orders") {
				t.Errorf("view references = %+v", views)
			}
			if calls := read(t, "code_calls", "shifted"); len(calls) != 1 || calls[0].Target != nil {
				t.Errorf("shifted calls = %+v; want unresolved", calls)
			}
		})
	}
}
