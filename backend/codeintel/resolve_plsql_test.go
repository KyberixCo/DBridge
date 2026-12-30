//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

// plsqlDestinations maps "path:line name" to "path:line" for every call.
func plsqlDestinations(t *testing.T, files map[string]string, caller string) map[string]string {
	t.Helper()
	repository := fstest.MapFS{}
	for name, source := range files {
		repository[name] = &fstest.MapFile{Data: []byte(source)}
	}
	index, err := codeintel.Build(context.Background(), repository)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, call := range index.Calls(caller) {
		to := ""
		if call.Target != nil {
			to = fmt.Sprintf("%s:%d", call.Target.Path, call.Target.Line)
		}
		got[fmt.Sprintf("%s:%d %s", call.Path, call.Line, call.Name)] = to
	}
	return got
}

// plsqlRun wraps a body in a standalone procedure named main_run, on line 3.
func plsqlRun(declarations, body string) string {
	return "CREATE OR REPLACE PROCEDURE main_run IS " + declarations + "\nBEGIN\n  " + body + "\nEND;\n/\n"
}

const (
	plsqlSpec = "CREATE OR REPLACE PACKAGE ledger AS\n  PROCEDURE post(id NUMBER);\n  FUNCTION total(id IN NUMBER) RETURN NUMBER;\nEND ledger;\n/\n"
	plsqlBody = "CREATE OR REPLACE PACKAGE BODY ledger AS\n  PROCEDURE post(id NUMBER) IS BEGIN NULL; END post;\n  FUNCTION total(id NUMBER) RETURN NUMBER IS BEGIN RETURN id; END total;\nEND ledger;\n/\n"
	plsqlSolo = "CREATE OR REPLACE PROCEDURE settle(id NUMBER) IS\nBEGIN\n  NULL;\nEND;\n/\n"
)

func TestPLSQLDestinations(t *testing.T) {
	base := func(extra map[string]string) map[string]string {
		files := map[string]string{"ledger.pks": plsqlSpec, "ledger.pkb": plsqlBody, "settle.prc": plsqlSolo}
		for name, source := range extra {
			if source == "" {
				delete(files, name)
			} else {
				files[name] = source
			}
		}
		return files
	}
	for _, c := range []struct {
		name, call, want string
		files            map[string]string
		declarations     string
	}{
		{name: "standalone", call: "Settle(1);", want: "settle.prc:1"},
		{name: "package member prefers body", call: "ledger.post(1);", want: "ledger.pkb:2"},
		{name: "specification without body", call: "ledger.post(1);", want: "ledger.pks:2", files: map[string]string{"ledger.pkb": ""}},
		{name: "quoted both sides", call: `"Mixed"(1);`, want: "q.prc:1", files: map[string]string{"q.prc": `CREATE PROCEDURE "Mixed"(a NUMBER) IS BEGIN NULL; END;` + "\n/\n"}},
		{name: "schema package", call: "hr.pay.run(1);", want: "pay.pkb:2", files: map[string]string{"pay.pkb": "CREATE PACKAGE BODY hr.pay AS\n  PROCEDURE run(a NUMBER) IS BEGIN NULL; END;\nEND;\n/\n"}},
		{name: "schema standalone", call: "hr.close_day(1);", want: "c.prc:1", files: map[string]string{"c.prc": "CREATE PROCEDURE hr.close_day(a NUMBER) IS BEGIN NULL; END;\n/\n"}},
		{name: "schema mismatch", call: "sales.close_day(1);", files: map[string]string{"c.prc": "CREATE PROCEDURE hr.close_day(a NUMBER) IS BEGIN NULL; END;\n/\n"}},
		{name: "qualified call of unqualified declaration", call: "hr.settle(1);"},
		{name: "two schemas", call: "close_day(1);", files: map[string]string{"c.prc": "CREATE PROCEDURE hr.close_day(a NUMBER) IS BEGIN NULL; END;\n/\n", "d.prc": "CREATE PROCEDURE ap.close_day(a NUMBER) IS BEGIN NULL; END;\n/\n"}},
		{name: "schema or package", call: "ledger.post(1);", files: map[string]string{"c.prc": "CREATE PROCEDURE ledger.post(a NUMBER) IS BEGIN NULL; END;\n/\n"}},
		{name: "standalone overload", call: "settle(1);", files: map[string]string{"other.prc": plsqlSolo}},
		{name: "member overload", call: "ledger.post(1);", files: map[string]string{
			"ledger.pks": "CREATE PACKAGE ledger AS\n PROCEDURE post(id NUMBER);\n PROCEDURE post(id VARCHAR2);\nEND;\n/\n",
			"ledger.pkb": "CREATE PACKAGE BODY ledger AS\n PROCEDURE post(id NUMBER) IS BEGIN NULL; END;\n PROCEDURE post(id VARCHAR2) IS BEGIN NULL; END;\nEND;\n/\n"}},
		{name: "overload only in specification", call: "ledger.post(1);", files: map[string]string{
			"ledger.pks": "CREATE PACKAGE ledger AS\n PROCEDURE post(id NUMBER);\n PROCEDURE post(id VARCHAR2);\nEND;\n/\n"}},
		{name: "specification and body signatures differ", call: "ledger.post(1);", files: map[string]string{
			"ledger.pks": "CREATE PACKAGE ledger AS\n PROCEDURE post(id VARCHAR2);\nEND;\n/\n"}},
		{name: "two bodies", call: "ledger.post(1);", files: map[string]string{"again.pkb": plsqlBody}},
		{name: "private member from outside", call: "ledger.hidden(1);", files: map[string]string{"ledger.pkb": "CREATE PACKAGE BODY ledger AS\n PROCEDURE hidden(a NUMBER) IS BEGIN NULL; END;\nEND;\n/\n"}},
		{name: "parameter collection", call: "settle(1);", declarations: "settle num_tab;"},
		{name: "local type", call: "settle(1);", declarations: "TYPE settle IS TABLE OF NUMBER;"},
		{name: "local cursor", call: "settle(1);", declarations: "CURSOR settle(a NUMBER) IS SELECT a FROM dual;"},
		{name: "nested subprogram", call: "settle(1);", declarations: "PROCEDURE settle(a NUMBER) IS BEGIN NULL; END;"},
		{name: "variable qualifier", call: "ledger.post(1);", declarations: "ledger some_object;"},
		{name: "loop record qualifier", call: "FOR ledger IN (SELECT 1 x FROM dual) LOOP ledger.post(1); END LOOP;"},
		{name: "table alias", call: "UPDATE accounts ledger SET a = ledger.total(1);"},
		{name: "built-in", call: "x := nvl(1, 2);", files: map[string]string{"n.fnc": "CREATE FUNCTION nvl(a NUMBER, b NUMBER) RETURN NUMBER IS BEGIN RETURN a; END;\n/\n"}},
		{name: "supplied package", call: "dbms_output.put_line(1);", files: map[string]string{"d.pkb": "CREATE PACKAGE BODY dbms_output AS\n PROCEDURE put_line(a NUMBER) IS BEGIN NULL; END;\nEND;\n/\n"}},
		{name: "database link", call: "ledger.post@remote(1);"},
		{name: "synonym", call: "settle(1);", files: map[string]string{"s.sql": "CREATE PUBLIC SYNONYM settle FOR other.settle;\n"}},
		{name: "object type constructor", call: "x := settle(1);", files: map[string]string{"t.sql": "CREATE TYPE settle AS OBJECT (a NUMBER);\n"}},
		{name: "drop procedure", call: "settle(1);", files: map[string]string{"x.sql": "DROP PROCEDURE settle;\n"}},
		{name: "drop package", call: "ledger.post(1);", files: map[string]string{"x.sql": "DROP PACKAGE ledger;\n"}},
		{name: "rename", call: "settle(1);", files: map[string]string{"x.sql": "RENAME settle TO other;\n"}},
		{name: "dynamic drop", call: "settle(1);", files: map[string]string{"x.prc": "CREATE PROCEDURE x(n VARCHAR2) IS BEGIN EXECUTE IMMEDIATE 'DROP PACKAGE ' || n; END;\n/\n"}},
		{name: "current schema", call: "settle(1);", files: map[string]string{"s.sql": "BEGIN\n  EXECUTE IMMEDIATE 'ALTER SESSION SET CURRENT_SCHEMA = hr';\n  NULL;\nEND;\n/\n", "settle.prc": "BEGIN NULL; END;\n/\nALTER SESSION SET CURRENT_SCHEMA = hr;\n" + plsqlSolo}},
		{name: "conditional compilation", call: "settle(1);", files: map[string]string{"settle.prc": "CREATE PROCEDURE settle(a NUMBER) IS BEGIN $IF $$debug $THEN NULL; $END NULL; END;\n/\n"}},
		{name: "duplicate in unparsed file", call: "settle(1);", files: map[string]string{"bad.prc": "CREATE PROCEDURE settle wrapped\na000000\n369\n/\n"}},
		{name: "duplicate behind byte order mark", call: "settle(1);", files: map[string]string{"bad.prc": "\ufeffCREATE PROCEDURE settle wrapped\na000000\n/\n"}},
		{name: "wrapped body hides specification", call: "ledger.post(1);", files: map[string]string{"ledger.pkb": "CREATE PACKAGE BODY ledger wrapped\na000000\n/\n"}},
		{name: "duplicate in dynamic SQL", call: "settle(1);", files: map[string]string{"x.prc": "CREATE PROCEDURE x IS BEGIN EXECUTE IMMEDIATE q'[CREATE PROCEDURE settle(a NUMBER) IS BEGIN NULL; END;]'; END;\n/\n"}},
		{name: "text in strings and comments", call: "settle(1); -- DROP PROCEDURE settle\n  x := q'[it's -- here]';", want: "settle.prc:1"},
		{name: "unknown", call: "absent(1);"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := base(c.files)
			files["main.prc"] = plsqlRun(c.declarations, c.call)
			got := plsqlDestinations(t, files, "main_run")
			if len(got) == 0 {
				if c.want != "" {
					t.Fatalf("no calls")
				}
				return
			}
			for at, to := range got {
				if strings.Contains(at, "nvl") || to == c.want || c.want == "" && to == "" {
					if to != c.want {
						t.Errorf("%s destination = %q; want %q", at, to, c.want)
					}
					continue
				}
				t.Errorf("%s destination = %q; want %q", at, to, c.want)
			}
		})
	}
}

func TestPLSQLPackageScope(t *testing.T) {
	const body = `CREATE PACKAGE BODY billing AS
  PROCEDURE audit_it(a NUMBER);
  PROCEDURE run IS BEGIN
    post(1);
    audit_it(2);
    settle(3);
    items(4);
    late(5);
    billing.audit_it(6);
  END run;
  PROCEDURE audit_it(a NUMBER) IS BEGIN NULL; END;
  PROCEDURE post(a NUMBER) IS BEGIN NULL; END;
  PROCEDURE late(a NUMBER) IS BEGIN NULL; END;
END billing;
/
`
	got := plsqlDestinations(t, map[string]string{
		"billing.pks": "CREATE PACKAGE billing AS\n  items num_tab;\n  PROCEDURE run;\n  PROCEDURE post(a NUMBER);\nEND billing;\n/\n",
		"billing.pkb": body,
		"settle.prc":  plsqlSolo,
		"post.prc":    "CREATE PROCEDURE post(a NUMBER) IS BEGIN NULL; END;\n/\n",
		"items.fnc":   "CREATE FUNCTION items(a NUMBER) RETURN NUMBER IS BEGIN RETURN a; END;\n/\n",
		"late.prc":    "CREATE PROCEDURE late(a NUMBER) IS BEGIN NULL; END;\n/\n",
	}, "run")
	for at, want := range map[string]string{
		"billing.pkb:4 post": "billing.pkb:12", "billing.pkb:5 audit_it": "billing.pkb:11",
		"billing.pkb:6 settle": "settle.prc:1", "billing.pkb:7 items": "", "billing.pkb:8 late": "",
		"billing.pkb:9 billing.audit_it": "billing.pkb:11",
	} {
		if to, ok := got[at]; !ok || to != want {
			t.Errorf("%s destination = %q (%v); want %q", at, to, ok, want)
		}
	}
}

// Triggers and anonymous blocks call like any other unit; type bodies do not.
func TestPLSQLOtherUnits(t *testing.T) {
	files := map[string]string{
		"settle.prc": plsqlSolo,
		"t.trg":      "CREATE TRIGGER audit_row BEFORE INSERT ON t FOR EACH ROW\nBEGIN\n  settle(:new.id);\nEND;\n/\n",
		"b.sql":      "DECLARE x NUMBER;\nBEGIN\n  settle(1);\nEND;\n/\n",
	}
	if got := plsqlDestinations(t, files, "audit_row"); got["t.trg:3 settle"] != "settle.prc:1" {
		t.Errorf("trigger calls: %v", got)
	}
	if got := plsqlDestinations(t, files, ""); got["b.sql:3 settle"] != "settle.prc:1" {
		t.Errorf("block calls: %v", got)
	}
}

func TestPLSQLDestinationRefreshAndBounds(t *testing.T) {
	var many strings.Builder
	many.WriteString("CREATE PACKAGE BODY wide AS\n PROCEDURE run IS BEGIN\n")
	for range 1500 {
		many.WriteString("  settle(1);\n")
	}
	many.WriteString(" END;\nEND;\n/\n")
	repository := fstest.MapFS{"wide.pkb": {Data: []byte(many.String())}, "settle.prc": {Data: []byte(plsqlSolo)},
		"wide.pks": {Data: []byte("CREATE PACKAGE wide AS PROCEDURE run; END;\n/")}}
	cache := codeintel.NewRepositoryIndex(repository)
	for _, want := range []bool{true, false, true} {
		if want {
			repository["settle.prc"] = &fstest.MapFile{Data: []byte(plsqlSolo)}
		} else {
			delete(repository, "settle.prc")
		}
		index, err := cache.Refresh(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(index.SkippedSources()) != 0 {
			t.Skipf("parser budget: %+v", index.SkippedSources())
		}
		calls := index.Calls("run")
		if len(calls) != 1500 || (calls[1499].Target != nil) != want {
			t.Fatalf("calls = %d; destination %v want %v", len(calls), calls[1499].Target, want)
		}
	}
}

// Ordinary package syntax resolves; the remaining documented forms do not.
func TestPLSQLSyntaxForms(t *testing.T) {
	const spec = "CREATE OR REPLACE PACKAGE billing AUTHID CURRENT_USER AS\n  PROCEDURE pay(a accounts.id%TYPE := 0);\nEND billing;\n/\n"
	const body = `CREATE OR REPLACE PACKAGE BODY billing AS
  PROCEDURE pay(a IN accounts.id%TYPE) IS BEGIN NULL; END pay;
BEGIN
  DECLARE
    PROCEDURE warm IS BEGIN NULL; END;
  BEGIN
    NULL;
  END;
END billing;
/
`
	for name, c := range map[string]struct{ unit, want string }{
		"rowtype and authid":   {plsqlRun("", "billing.pay(1);"), "billing.pkb:2"},
		"qualified end label":  {plsqlRun("", "billing.pay(1);"), ""},
		"initialization local": {plsqlRun("", "billing.warm(1);"), ""},
		"standard qualifier":   {plsqlRun("", "standard.pay(1);"), ""},
		"supplied utility":     {plsqlRun("", "utl_file.fclose(1);"), ""},
		"bind variable":        {plsqlRun("", ":billing.pay(1);"), ""},
		"object type method":   {"CREATE TYPE BODY thing AS\n MEMBER PROCEDURE main_run IS\n BEGIN\n  billing.pay(1);\n END;\nEND;\n/\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			text := body
			if name == "qualified end label" {
				// The pinned grammar rejects it, so the body is unknown.
				text = strings.Replace(body, "END pay;", "END billing.pay;", 1)
			}
			got := plsqlDestinations(t, map[string]string{"billing.pks": spec, "billing.pkb": text, "main.prc": c.unit}, "main_run")
			for at, to := range got {
				if to != c.want {
					t.Errorf("%s destination = %q; want %q", at, to, c.want)
				}
			}
		})
	}
}

// Items of the own specification are objects, never package qualifiers.
func TestPLSQLSpecificationItemQualifier(t *testing.T) {
	for name, item := range map[string]string{"variable": "ledger ledger_t;", "record": "ledger accounts%ROWTYPE;", "constant": "ledger CONSTANT ledger_t := make_it;"} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"ledger.pks": plsqlSpec, "ledger.pkb": plsqlBody,
				"p.pks": "CREATE PACKAGE p AS\n  " + item + "\n  PROCEDURE run;\nEND;\n/\n",
				"p.pkb": "CREATE PACKAGE BODY p AS\n  PROCEDURE run IS BEGIN\n    ledger.post(1);\n  END;\nEND;\n/\n",
				"q.prc": "CREATE PROCEDURE ledger.wipe(a NUMBER) IS BEGIN NULL; END;\n/\n",
			}
			if got := plsqlDestinations(t, files, "run"); len(got) != 1 || got["p.pkb:3 ledger.post"] != "" {
				t.Errorf("calls = %v", got)
			}
			delete(files, "ledger.pks")
			delete(files, "ledger.pkb")
			files["p.pkb"] = "CREATE PACKAGE BODY p AS\n  PROCEDURE run IS BEGIN\n    ledger.wipe(1);\n  END;\nEND;\n/\n"
			if got := plsqlDestinations(t, files, "run"); len(got) != 1 || got["p.pkb:3 ledger.wipe"] != "" {
				t.Errorf("standalone calls = %v", got)
			}
		})
	}
}

func TestPLSQLParameterlessCalls(t *testing.T) {
	files := map[string]string{
		"settle.prc": "CREATE PROCEDURE settle(a NUMBER DEFAULT 0) IS BEGIN NULL; END;\n/\n",
		"p.pks":      "CREATE PACKAGE p AS\n  PROCEDURE run;\nEND;\n/\n",
		"p.pkb": `CREATE PACKAGE BODY p AS
  PROCEDURE init_state IS BEGIN NULL; END;
  PROCEDURE run IS BEGIN
    settle;
    settle(1);
    IF TRUE THEN init_state; ELSE init_state; END IF;
  END;
END;
/
`,
	}
	got := plsqlDestinations(t, files, "run")
	for at, want := range map[string]string{"p.pkb:4 settle": "settle.prc:1", "p.pkb:5 settle": "settle.prc:1", "p.pkb:6 init_state": "p.pkb:2"} {
		if to, ok := got[at]; !ok || to != want {
			t.Errorf("%s destination = %q (%v); want %q", at, to, ok, want)
		}
	}
	// A declaration or a label of the name still hides it.
	for name, unit := range map[string]string{
		"variable": plsqlRun("settle NUMBER;", "settle;"),
		"label":    plsqlRun("", "<<settle>> NULL;\n  settle(1);"),
		"goto":     plsqlRun("", "GOTO settle;\n  settle(1);"),
	} {
		files["main.prc"] = unit
		for at, to := range plsqlDestinations(t, files, "main_run") {
			if to != "" {
				t.Errorf("%s: %s destination = %q", name, at, to)
			}
		}
	}
}

func TestPLSQLStandardBuiltins(t *testing.T) {
	for _, name := range strings.Fields(`nls_upper nls_lower nls_initcap nlssort sinh cosh tanh bfilename substr2 substr4
		substrc instr2 instr4 instrc length2 length4 lengthc to_single_byte to_multi_byte uid rowidtonchar rawtonhex`) {
		files := map[string]string{
			"f.fnc":    "CREATE FUNCTION " + name + "(a NUMBER) RETURN NUMBER IS BEGIN RETURN a; END;\n/\n",
			"main.prc": plsqlRun("", "x := "+name+"(1);"),
		}
		for at, to := range plsqlDestinations(t, files, "main_run") {
			if to != "" {
				t.Errorf("%s destination = %q", at, to)
			}
		}
	}
}

// Client command lines must not hide what follows them.
func TestPLSQLClientCommandQuotes(t *testing.T) {
	for _, line := range []string{"PROMPT don't stop", "REM it's here", "HOST echo \"", "!echo '"} {
		files := map[string]string{
			"settle.prc": plsqlSolo,
			"x.sql":      line + "\nCREATE PROCEDURE settle(a NUMBER) IS BEGIN NULL; END;\n/\n" + line + "\n",
			"main.prc":   plsqlRun("", "settle(1);"),
		}
		if got := plsqlDestinations(t, files, "main_run"); got["main.prc:3 settle"] != "" {
			t.Errorf("%s: %v", line, got)
		}
	}
}
