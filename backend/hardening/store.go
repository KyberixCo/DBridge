// Package hardening stores a central repository of hardening rules (global,
// workspace and path scoped) and resolves the effective rules for a folder.
package hardening

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const sqliteBusyTimeout = 5 * time.Second

// ErrNotFound is returned when a workspace or rule does not exist.
var ErrNotFound = errors.New("not found")

// Rule scopes.
const (
	ScopeGlobal    = "global"
	ScopeWorkspace = "workspace"
	ScopePath      = "path"
)

// Rule severities.
const (
	SeverityMust   = "must"
	SeverityShould = "should"
	SeverityInfo   = "info"
)

// Store is a SQLite-backed hardening repository. It is safe for concurrent use.
type Store struct {
	db *sql.DB
	mu sync.Mutex // serializes writes
}

const schema = `
CREATE TABLE IF NOT EXISTS workspaces (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	name_lower  TEXT NOT NULL UNIQUE,
	description TEXT NOT NULL DEFAULT '',
	roots       TEXT NOT NULL,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS rules (
	id           TEXT PRIMARY KEY,
	key          TEXT NOT NULL DEFAULT '',
	scope        TEXT NOT NULL,
	workspace_id TEXT REFERENCES workspaces(id) ON DELETE CASCADE,
	path         TEXT NOT NULL DEFAULT '',
	title        TEXT NOT NULL,
	content      TEXT NOT NULL,
	category     TEXT NOT NULL DEFAULT '',
	severity     TEXT NOT NULL,
	priority     INTEGER NOT NULL DEFAULT 0,
	enabled      INTEGER NOT NULL DEFAULT 1,
	tags         TEXT NOT NULL DEFAULT '[]',
	created_at   TEXT NOT NULL,
	updated_at   TEXT NOT NULL,
	check_json   TEXT
);
CREATE INDEX IF NOT EXISTS idx_rules_scope ON rules(scope);
CREATE INDEX IF NOT EXISTS idx_rules_workspace ON rules(workspace_id);
`

// DefaultPath returns ~/.oramcp/hardening.db.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".oramcp", "hardening.db")
	}
	return filepath.Join(home, ".oramcp", "hardening.db")
}

// Open opens (creating if needed) the hardening database at dbPath.
func Open(dbPath string) (*Store, error) {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, fmt.Errorf("resolve db path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}
	dsn := "file:" + (&url.URL{Path: filepath.ToSlash(abs)}).EscapedPath() +
		fmt.Sprintf("?_pragma=busy_timeout(%d)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_txlock=immediate",
			sqliteBusyTimeout.Milliseconds())
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open hardening db: %w", err)
	}
	if err := enableWAL(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init hardening schema: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init hardening schema: %w", err)
	}
	if _, err := db.Exec(settingsSchema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init hardening settings: %w", err)
	}
	if err := migrateColumns(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate hardening schema: %w", err)
	}
	return &Store{db: db}, nil
}

func enableWAL(db *sql.DB) error {
	// WAL is persistent. Set it at startup rather than in the per-connection
	// DSN: competing journal-mode changes can return BUSY without waiting.
	ctx, cancel := context.WithTimeout(context.Background(), sqliteBusyTimeout)
	defer cancel()
	retry := time.NewTicker(10 * time.Millisecond)
	defer retry.Stop()
	for {
		var mode string
		err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode)
		if err == nil {
			if mode != "wal" {
				return fmt.Errorf("SQLite journal mode is %q, want %q", mode, "wal")
			}
			return nil
		}
		var sqliteErr *sqlite.Error
		if !errors.As(err, &sqliteErr) || sqliteErr.Code()&0xff != sqlite3.SQLITE_BUSY {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-retry.C:
		}
	}
}

// addedColumns are columns introduced after the first schema; they are
// added in place to databases created by older versions.
var addedColumns = []struct{ table, name, ddl string }{
	{"workspaces", "connection_ids", `ALTER TABLE workspaces ADD COLUMN connection_ids TEXT NOT NULL DEFAULT '[]'`},
	{"workspaces", "ssh_profile_ids", `ALTER TABLE workspaces ADD COLUMN ssh_profile_ids TEXT NOT NULL DEFAULT '[]'`},
	{"workspaces", "default_connection_id", `ALTER TABLE workspaces ADD COLUMN default_connection_id TEXT NOT NULL DEFAULT ''`},
	{"rules", "check_json", `ALTER TABLE rules ADD COLUMN check_json TEXT`},
}

func migrateColumns(db *sql.DB) error {
	// Open sets immediate transaction locking, so the CLI and desktop
	// cannot both decide to add the same column at startup.
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range addedColumns {
		var count int
		if err := tx.QueryRow(`SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`, c.table, c.name).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err := tx.Exec(c.ddl); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// Close closes the underlying database.
func (s *Store) Close() error { return s.db.Close() }

// write runs fn inside a serialized transaction.
func (s *Store) write(fn func(tx *sql.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand: %v", err))
	}
	return hex.EncodeToString(b)
}

func now() time.Time { return time.Now().UTC() }

func fmtTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

func marshalList(v []string) string {
	if v == nil {
		v = []string{}
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func unmarshalList(s string) []string {
	out := []string{}
	if s != "" {
		_ = json.Unmarshal([]byte(s), &out)
	}
	if out == nil {
		out = []string{}
	}
	return out
}
