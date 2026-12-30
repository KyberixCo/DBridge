//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"oramcp/backend/codeintel"
)

// sqlDestinations lists "file:line" destinations, or "" when unresolved, for
// every occurrence of name in file.
func sqlDestinations(t *testing.T, index *codeintel.Index, file, name string) []string {
	t.Helper()
	var out []string
	for _, ref := range index.References(name) {
		if ref.Path != file {
			continue
		}
		got := ""
		if ref.Target != nil {
			got = fmt.Sprintf("%s:%d", ref.Target.Path, ref.Target.Line)
		}
		out = append(out, got)
	}
	return out
}

type sqlCase struct {
	title string
	files map[string]string
	use   string // use.sql content.
	name  string
	want  string
}

func runSQLCases(t *testing.T, cases []sqlCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.title, func(t *testing.T) {
			files := fstest.MapFS{"use.sql": {Data: []byte(tt.use)}}
			for name, content := range tt.files {
				files[name] = &fstest.MapFile{Data: []byte(content)}
			}
			index, err := codeintel.Build(context.Background(), files)
			if err != nil {
				t.Fatal(err)
			}
			got := sqlDestinations(t, index, "use.sql", tt.name)
			if len(got) == 0 {
				t.Fatalf("no occurrence of %s; skipped %+v", tt.name, index.SkippedSources())
			}
			for _, destination := range got {
				if destination != tt.want {
					t.Fatalf("%s destinations = %q; want %q", tt.name, got, tt.want)
				}
			}
		})
	}
}

func schema(content string) map[string]string { return map[string]string{"schema.sql": content} }

const oneTable = "CREATE TABLE orders (id int);\n"

func TestSQLDestinations(t *testing.T) {
	const fn = "SELECT 0;\nCREATE FUNCTION order_total(a int) RETURNS int LANGUAGE sql AS $$ SELECT a $$;\n"
	runSQLCases(t, []sqlCase{
		{"table", schema(oneTable), "SELECT * FROM orders;", "orders", "schema.sql:1"},
		{"view", schema("CREATE VIEW v AS SELECT 1;"), "SELECT * FROM v;", "v", "schema.sql:1"},
		{"case folding", schema("create table Orders (id int);"), "SELECT * FROM ORDERS;", "ORDERS", "schema.sql:1"},
		{"quoted exact", schema(`CREATE TABLE "Ord" (id int);`), `SELECT * FROM "Ord";`, `"Ord"`, "schema.sql:1"},
		{"backtick", schema("CREATE TABLE `bt` (id int);"), "SELECT * FROM `bt`;", "`bt`", "schema.sql:1"},
		{"schema qualified", schema("CREATE TABLE a.t (id int);\nCREATE TABLE b.t (id int);"), "SELECT * FROM b.t;", "b.t", "schema.sql:2"},
		{"unqualified sole schema", schema("CREATE TABLE a.t (id int);"), "SELECT * FROM t;", "t", "schema.sql:1"},
		{"three parts", schema("CREATE TABLE db.s.u(id int);"), "SELECT * FROM db.s.u;", "db.s.u", "schema.sql:1"},
		{"if not exists", schema("CREATE TABLE IF NOT EXISTS orders (id int);"), "SELECT * FROM orders;", "orders", "schema.sql:1"},
		{"single or replace", schema("SELECT 0;\nCREATE OR REPLACE VIEW v AS SELECT 1;"), "SELECT * FROM v;", "v", "schema.sql:2"},
		{"temp same file", nil, "CREATE TEMP TABLE w (id int);\nSELECT * FROM w;", "w", "use.sql:1"},
		{"subquery", schema(oneTable), "SELECT * FROM (SELECT id FROM orders) q;", "orders", "schema.sql:1"},
		{"delete", schema(oneTable), "DELETE FROM orders;", "orders", "schema.sql:1"},
		{"aliased source", schema(oneTable), "SELECT o.id FROM orders AS o;", "orders", "schema.sql:1"},
		{"function", schema(fn), "SELECT order_total(1);", "order_total", "schema.sql:2"},
		{"function case", schema(fn), "SELECT ORDER_TOTAL(1);", "ORDER_TOTAL", "schema.sql:2"},
		{"qualified function", schema("SELECT 0;\nCREATE FUNCTION app.lower(a int) RETURNS int LANGUAGE sql AS $$ SELECT a $$;"), "SELECT app.lower(1);", "app.lower", "schema.sql:2"},
		{"commented ddl ignored", schema(oneTable + "-- DROP TABLE orders;\n/* CREATE TABLE orders (x int); */\n"), "SELECT * FROM orders;", "orders", "schema.sql:1"},
		{"prose strings", schema(oneTable + "COMMENT ON TABLE orders IS 'ids to use and attach here';\n"), "SELECT * FROM orders;", "orders", "schema.sql:1"},
		{"current_schema query", schema(oneTable), "SELECT current_schema() FROM orders;", "orders", "schema.sql:1"},
		{"publication", schema(oneTable + "CREATE PUBLICATION p FOR TABLE orders;\n"), "SELECT * FROM orders;", "orders", "schema.sql:1"},
		{"string without ddl", schema(oneTable), "SELECT 'drop it' FROM orders;", "orders", "schema.sql:1"},
	})
}

func TestSQLUnresolved(t *testing.T) {
	const from = "SELECT * FROM orders;"
	with := func(extra string) map[string]string {
		return map[string]string{"schema.sql": oneTable, "other.sql": extra}
	}
	cases := []sqlCase{}
	add := func(title string, files map[string]string, use, name string) {
		cases = append(cases, sqlCase{title, files, use, name, ""})
	}
	for title, extra := range map[string]string{
		"duplicate":          "CREATE TABLE orders (id int);",
		"duplicate case":     "CREATE TABLE ORDERS (id int);",
		"quoted duplicate":   `CREATE TABLE "orders" (id int);`,
		"other schema":       "CREATE TABLE a.orders (id int);",
		"or replace":         "SELECT 0;\nCREATE OR REPLACE VIEW orders AS SELECT 1;",
		"materialized":       "CREATE MATERIALIZED VIEW orders AS SELECT 1;",
		"virtual":            "CREATE VIRTUAL TABLE orders USING fts5(a);",
		"synonym":            "CREATE SYNONYM orders FOR x.y;",
		"temporary twin":     "CREATE TEMPORARY TABLE orders (id int);",
		"select into":        "SELECT * INTO orders FROM staging;",
		"drop":               "DROP TABLE IF EXISTS orders;",
		"drop list":          "DROP TABLE a, orders CASCADE;",
		"rename from":        "ALTER TABLE orders RENAME TO archived;",
		"rename to":          "ALTER TABLE staging RENAME TO orders;",
		"rename table":       "RENAME TABLE orders TO old_orders;",
		"set schema":         "ALTER TABLE orders SET SCHEMA archive;",
		"drop schema":        "DROP SCHEMA public CASCADE;",
		"sp_rename":          "EXEC sp_rename 'orders', 'old';",
		"dynamic create":     "DO $$ BEGIN EXECUTE 'CREATE TABLE orders (id int)'; END $$;",
		"dynamic drop":       "DO $$ BEGIN DROP TABLE orders; END $$;",
		"plsql declaration":  "BEGIN EXECUTE IMMEDIATE 'CREATE TABLE orders (id int)'; END;",
		"backslash string":   "SELECT 'a\\'; CREATE TABLE orders (id int); SELECT '';",
		"unterminated":       "SELECT '; CREATE TABLE orders (id int);",
		"hash comment":       "# it's\nCREATE TABLE orders (id int);\n# it's",
		"executable comment": "/*! CREATE TABLE orders (id int) */;",
		"psql meta":          "\\i x.sql\nCREATE TABLE orders (id int);",
		"rename without to":  "ALTER TABLE orders RENAME old_orders;",
		"declared temporary": "DECLARE GLOBAL TEMPORARY TABLE orders (id int);",
		"batch select into":  "GO\nSELECT * INTO orders FROM staging;",
	} {
		add(title, with(extra), from, "orders")
	}
	add("oversized file", with(strings.Repeat("-- x\n", 1<<18)), from, "orders")
	add("plsql file", map[string]string{"schema.sql": oneTable, "other.prc": "CREATE OR REPLACE PROCEDURE p IS BEGIN EXECUTE IMMEDIATE 'DROP TABLE orders'; END;\n/"}, from, "orders")
	add("quoted mismatch", schema(oneTable), `SELECT * FROM "orders";`, `"orders"`)
	add("quoted case", schema(`CREATE TABLE "Ord" (id int);`), `SELECT * FROM "ord";`, `"ord"`)
	add("wrong schema", schema("CREATE TABLE a.t (id int);"), "SELECT * FROM b.t;", "b.t")
	add("qualified against bare", schema("CREATE TABLE t (id int);"), "SELECT * FROM a.t;", "a.t")
	add("qualified with bare twin", schema("CREATE TABLE a.t (id int);\nCREATE TABLE t (id int);"), "SELECT * FROM a.t;", "a.t")
	add("revoke role", schema(oneTable), "REVOKE SELECT ON items FROM orders;\nGRANT SELECT ON items TO x;", "orders")
	add("computed drop", schema(oneTable), "DO $$ BEGIN EXECUTE format('DROP TABLE %I', t); END $$;\nSELECT * FROM orders;", "orders")
	add("computed schema", schema(oneTable), "DO $$ BEGIN EXECUTE 'CREATE TABLE app.' || t; END $$;\nSELECT * FROM orders;", "orders")
	add("redefined view", with("ALTER VIEW orders AS SELECT 1;"), from, "orders")
	add("drop database", with("DROP DATABASE d;"), from, "orders")
	add("set schema statement", schema(oneTable), "SET SCHEMA x;\nSELECT * FROM orders;", "orders")
	add("alter session", schema(oneTable), "ALTER SESSION SET CURRENT_SCHEMA = x;\nSELECT * FROM orders;", "orders")
	add("detach", schema(oneTable), "DETACH DATABASE aux;\nSELECT * FROM orders;", "orders")
	add("nested comment", schema(oneTable), "/* a /* b */ c */\nSELECT * FROM orders;", "orders")
	add("cte", schema(oneTable), "WITH orders AS (SELECT 1) SELECT * FROM orders;", "orders")
	add("recursive cte", schema(oneTable), "WITH RECURSIVE orders(n) AS (SELECT 1 UNION ALL SELECT n FROM orders) SELECT * FROM orders;", "orders")
	add("nested cte", schema(oneTable), "SELECT * FROM (WITH a AS (SELECT 1), orders AS (SELECT 2) SELECT * FROM orders) q;", "orders")
	add("alias", schema(oneTable), "DELETE FROM orders USING items AS orders;", "orders")
	add("implicit alias", schema(oneTable), "SELECT 1 FROM items orders, (SELECT 1 FROM orders) z;", "orders")
	add("temporary elsewhere", schema("CREATE TEMP TABLE orders (id int);"), from, "orders")
	add("temporary later", nil, "SELECT * FROM w;\nCREATE TEMP TABLE w (id int);", "w")
	add("search_path", schema(oneTable), "SET search_path TO x;\n"+from, "orders")
	add("search_path declaration", schema("SET search_path = x;\n"+oneTable), from, "orders")
	add("use database", schema(oneTable), "USE other;\n"+from, "orders")
	add("attach", schema(oneTable), "ATTACH DATABASE 'f' AS aux;\n"+from, "orders")
	add("set config", schema(oneTable), "SELECT set_config('search_path', 'x', false);\n"+from, "orders")
	add("routed oracle use", schema(oneTable), "BEGIN\n  SELECT orders.order_total(1) INTO x FROM dual;\nEND;\n", "orders.order_total")
	add("extract", schema("CREATE TABLE col (id int);"), "SELECT extract(year FROM col) FROM t;", "extract")
	add("builtin", schema("SELECT 0;\nCREATE FUNCTION lower(a text) RETURNS text LANGUAGE sql AS $$ SELECT a $$;"), "SELECT lower('A');", "lower")
	for title, extra := range map[string]string{
		"function duplicate": "SELECT 0;\nCREATE FUNCTION order_total(a text) RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;",
		"function replaced":  "SELECT 0;\nCREATE OR REPLACE FUNCTION order_total() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;",
		"function dropped":   "DROP FUNCTION order_total(int);",
		"function renamed":   "ALTER FUNCTION order_total(int) RENAME TO sum_all;",
		"function procedure": "CREATE PROCEDURE order_total() LANGUAGE sql AS $$ $$;",
		"function in schema": "SELECT 0;\nCREATE FUNCTION a.order_total() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;",
		"function oracle":    "CREATE OR REPLACE FUNCTION order_total RETURN NUMBER IS BEGIN RETURN 1; END;\n/",
	} {
		add(title, map[string]string{"schema.sql": "SELECT 0;\nCREATE FUNCTION order_total(a int) RETURNS int LANGUAGE sql AS $$ SELECT a $$;", "other.sql": extra}, "SELECT order_total(1);", "order_total")
	}
	add("undeclared function", schema(oneTable), "SELECT nothing(1);", "nothing")
	runSQLCases(t, cases)
}

// Function symbols are added; the file's table symbols and occurrences stay.
func TestSQLFunctionSymbols(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{"a.sql": {Data: []byte(
		"SELECT 0;\nCREATE OR REPLACE FUNCTION app.order_total() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;\n-- CREATE FUNCTION no() x\n",
	)}})
	if err != nil {
		t.Fatal(err)
	}
	got := index.Symbols("app.order_total")
	if len(got) != 1 || got[0].Kind != "function" || got[0].Language != "sql" || got[0].Line != 2 || got[0].Column != 28 {
		t.Fatalf("symbols: %+v", got)
	}
	if no := index.Symbols("no"); len(no) != 0 {
		t.Fatalf("commented function: %+v", no)
	}
}

func TestSQLResolutionIsLinear(t *testing.T) {
	var source strings.Builder
	for n := range 3000 {
		fmt.Fprintf(&source, "CREATE TABLE s%d.t (id int);\nSELECT * FROM s%d.t;\n", n, n)
	}
	source.WriteString("SELECT " + strings.Repeat("(", 20000) + "1" + strings.Repeat(")", 20000) + ";\n")
	files := fstest.MapFS{"big.sql": {Data: []byte(source.String())}}
	for n := range 20 {
		files[fmt.Sprintf("q%d.sql", n)] = &fstest.MapFile{Data: []byte(strings.Repeat("SELECT '/*' FROM s1.t x, y z;\n", 2000))}
	}
	files["commas.sql"] = &fstest.MapFile{Data: []byte("SELECT 1" + strings.Repeat(", a(", 100_000) + ";")}
	for n := range 2000 {
		files[fmt.Sprintf("shifted%d.sql", n)] = &fstest.MapFile{Data: []byte("USE x;\nSELECT * FROM s1.t;")}
	}
	start := time.Now()
	if _, err := codeintel.Build(context.Background(), files); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Fatalf("resolution took %s", elapsed)
	}
}

func TestSQLUnreadAndUnrecordedSources(t *testing.T) {
	index, err := codeintel.Build(context.Background(), fstest.MapFS{
		"schema.sql": {Data: []byte(oneTable)},
		"use.sql":    {Data: []byte("SELECT * FROM orders;")},
		"link.sql":   {Data: []byte("schema.sql"), Mode: fs.ModeSymlink},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := sqlDestinations(t, index, "use.sql", "orders"); len(got) != 1 || got[0] != "" {
		t.Fatalf("unread file: %q", got)
	}
	index, err = codeintel.Build(context.Background(), fstest.MapFS{
		"schema.sql": {Data: []byte(oneTable)},
		"use.sql":    {Data: []byte("SELECT * FROM orders@remote;")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range index.References("orders") {
		if ref.Target != nil {
			t.Fatalf("database link: %+v", ref)
		}
	}
}
