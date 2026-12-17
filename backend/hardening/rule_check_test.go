package hardening

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRuleCheckExchange(t *testing.T) {
	s, dbPath := newStore(t)
	doc := `{"version":1,"rules":[
		{"id":"prompt","title":"Prompt only","scope":"global","content":"Advice","enabled":true},
		{"id":"path","title":"No generated files","scope":"global","content":"No generated files","enabled":true,"check":{"kind":"forbidden_path","glob":"**/generated/*.go"}},
		{"id":"diff","title":"No DEBUG","scope":"global","content":"No DEBUG","enabled":true,"check":{"kind":"forbidden_diff","regex":"\\bDEBUG\\b"}},
		{"id":"command","title":"Check module","scope":"global","content":"Check module","enabled":true,"check":{"kind":"command","argv":["formatter","--strict","file with spaces",""]}}
	]}`
	if res, err := s.ImportJSON([]byte(doc), false); err != nil || res.Rules != 4 {
		t.Fatalf("import result = %+v, %v", res, err)
	}
	reopened, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	getChecks := func(b []byte) map[string]any {
		t.Helper()
		var d struct {
			Rules []map[string]any
		}
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatal(err)
		}
		out := map[string]any{}
		for _, r := range d.Rules {
			out[r["id"].(string)] = r["check"]
		}
		return out
	}
	data, err := reopened.ExportJSON()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := getChecks(data), getChecks([]byte(doc)); !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip checks = %#v, want %#v", got, want)
	}

	rule, err := reopened.GetRule("path")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"check":null}`), &rule); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.SaveRule(rule); err != nil {
		t.Fatal(err)
	}
	data, err = reopened.ExportJSON()
	if err != nil {
		t.Fatal(err)
	}
	if v := getChecks(data)["path"]; v != nil {
		t.Fatalf("cleared check still exists: %#v", v)
	}
}

func TestInvalidChecksCannotReplaceRules(t *testing.T) {
	for _, check := range []string{
		`{"kind":"unknown"}`,
		`{"kind":"forbidden_path","glob":"["}`,
		`{"kind":"forbidden_path","glob":"../outside"}`,
		`{"kind":"forbidden_diff","regex":"("}`,
		`{"kind":"forbidden_diff","regex":"test","argv":["something"]}`,
		`{"kind":"command","argv":["","used"]}`,
		`{"kind":"command","argv":["tool","\u0000"]}`,
	} {
		t.Run(check, func(t *testing.T) {
			s, _ := newStore(t)
			before, err := s.SaveRule(Rule{Scope: ScopeGlobal, Title: "Existing", Content: "Keep me", Enabled: true})
			if err != nil {
				t.Fatal(err)
			}
			doc := `{"version":1,"rules":[{"title":"Replacement","content":"valid","scope":"global"},{"title":"Invalid","content":"test","scope":"global","check":` + check + `}]}`
			if _, err := s.ImportJSON([]byte(doc), true); err == nil || !strings.Contains(err.Error(), "check") {
				t.Errorf("invalid check import error = %v", err)
			}
			rules, err := s.ListRules(RuleFilter{})
			if err != nil || len(rules) != 1 || rules[0].ID != before.ID {
				t.Fatalf("invalid import did not roll back: %+v, %v", rules, err)
			}
		})
	}
}

func seedLegacyRules(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "v1.db")
	db, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE rules (
		id TEXT PRIMARY KEY, key TEXT NOT NULL, scope TEXT NOT NULL, workspace_id TEXT, path TEXT NOT NULL,
		title TEXT NOT NULL, content TEXT NOT NULL, category TEXT NOT NULL, severity TEXT NOT NULL,
		priority INTEGER NOT NULL, enabled INTEGER NOT NULL, tags TEXT NOT NULL,
		created_at TEXT NOT NULL, updated_at TEXT NOT NULL
	);
	INSERT INTO rules VALUES ('old', '', 'global', NULL, '', 'Legacy', 'Keep this', '', 'must', 0, 1, '[]',
		'2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');`)
	if closeErr := db.Close(); closeErr != nil || err != nil {
		t.Fatalf("construct v1 database: %v %v", err, closeErr)
	}
	return p
}

func TestLegacyRulesAcquireNullableCheck(t *testing.T) {
	p := seedLegacyRules(t)
	for range 6 {
		t.Run("concurrent open", func(t *testing.T) {
			t.Parallel()
			s, err := Open(p)
			if err != nil {
				t.Fatal(err)
			}
			r, err := s.GetRule("old")
			var stored sql.NullString
			queryErr := s.db.QueryRow("SELECT check_json FROM rules WHERE id = 'old'").Scan(&stored)
			if closeErr := s.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil || r.Content != "Keep this" || !r.Enabled || queryErr != nil || stored.Valid {
				t.Fatalf("legacy rule %+v (%v), expected NULL check: %v (%v)", r, err, stored, queryErr)
			}
		})
	}
}

func legacyRulesWithReader(t *testing.T) (string, *sql.Tx) {
	t.Helper()
	p := seedLegacyRules(t)
	db, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	reader, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Rollback() })
	var title string
	if err := reader.QueryRow("SELECT title FROM rules WHERE id = 'old'").Scan(&title); err != nil {
		t.Fatal(err)
	}
	return p, reader
}

func TestLegacyOpenWaitsForReaderBeforeEnablingWAL(t *testing.T) {
	p, reader := legacyRulesWithReader(t)
	// A read transaction on the legacy database prevents switching to WAL.
	// Release it well within the startup timeout.
	released := make(chan error, 1)
	time.AfterFunc(100*time.Millisecond, func() { released <- reader.Rollback() })
	s, openErr := Open(p)
	if s != nil {
		defer s.Close()
	}
	if err := <-released; err != nil {
		t.Fatal(err)
	}
	if openErr != nil {
		t.Fatal(openErr)
	}
	assertMigratedLegacyRuleAndWAL(t, s)
}

func TestLegacyOpenRecoversAfterWALDeadline(t *testing.T) {
	p, reader := legacyRulesWithReader(t)
	start := time.Now()
	s, err := Open(p)
	if s != nil {
		_ = s.Close()
		t.Fatal("Open returned a store while the reader still prevents WAL activation")
	}
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) || elapsed < sqliteBusyTimeout || elapsed > 2*sqliteBusyTimeout {
		t.Fatalf("Open after %v: %v; want WAL retry deadline at about %v", elapsed, err, sqliteBusyTimeout)
	}
	if err := reader.Rollback(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(p)
	if err != nil {
		t.Fatalf("Open after releasing reader: %v", err)
	}
	defer s.Close()
	assertMigratedLegacyRuleAndWAL(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	// A fresh connection without startup pragmas should still observe WAL.
	reopened, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var mode string
	if err := reopened.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode after reopening = %q, %v; want persistent wal", mode, err)
	}
}

func TestEnableWALRejectsUnchangedJournalMode(t *testing.T) {
	// SQLite accepts the PRAGMA for an in-memory database but reports "memory".
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := enableWAL(db); err == nil || !strings.Contains(err.Error(), `SQLite journal mode is "memory", want "wal"`) {
		t.Fatalf("enableWAL = %v; want a journal-mode mismatch", err)
	}
}

func assertMigratedLegacyRuleAndWAL(t *testing.T, s *Store) {
	t.Helper()
	var mode string
	if err := s.db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode = %q, %v; want wal", mode, err)
	}
	rule, err := s.GetRule("old")
	if err != nil || rule.Title != "Legacy" || rule.Content != "Keep this" || !rule.Enabled || rule.Check != nil {
		t.Fatalf("migrated rule = %+v, %v; want unchanged legacy rule with no check", rule, err)
	}
}
