package memory

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // pure Go SQLite driver
)

// ErrNotFound is returned (wrapped) when a referenced row does not exist.
var ErrNotFound = errors.New("memory: not found")

var (
	observationTypes = []string{"decision", "architecture", "bugfix", "pattern", "config", "discovery", "learning", "session_summary"}
	scopes           = []string{"project", "personal"}
	statuses         = []string{"active", "proposed"}
	judgments        = []string{"related", "compatible", "scoped", "conflicts_with", "supersedes", "not_conflict"}
)

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func notFound(what string, id any) error { return fmt.Errorf("%w: %s %v", ErrNotFound, what, id) }

// Store is a project memory database. It is safe for concurrent use.
type Store struct {
	db  *sql.DB
	mu  sync.Mutex // serializes writes in this process
	now func() time.Time

	failCandidates bool // test hook
}

const schemaV1 = `
CREATE TABLE sessions (
	id TEXT PRIMARY KEY,
	directory TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	started_at INTEGER NOT NULL,
	ended_at INTEGER
);
CREATE TABLE observations (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	session_id TEXT NOT NULL DEFAULT '',
	type TEXT NOT NULL,
	title TEXT NOT NULL,
	content TEXT NOT NULL,
	scope TEXT NOT NULL DEFAULT 'project',
	topic_key TEXT NOT NULL DEFAULT '',
	normalized_hash TEXT NOT NULL DEFAULT '',
	revision_count INTEGER NOT NULL DEFAULT 1,
	duplicate_count INTEGER NOT NULL DEFAULT 0,
	pinned INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	last_seen_at INTEGER NOT NULL,
	deleted_at INTEGER
);
CREATE INDEX idx_obs_topic ON observations(scope, topic_key);
CREATE INDEX idx_obs_hash ON observations(normalized_hash);
CREATE INDEX idx_obs_session ON observations(session_id);
CREATE INDEX idx_obs_updated ON observations(updated_at);
CREATE TABLE observation_versions (
	observation_id INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,
	version INTEGER NOT NULL,
	title TEXT NOT NULL,
	content TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	PRIMARY KEY (observation_id, version)
);
CREATE TABLE relations (
	id TEXT PRIMARY KEY,
	source_id INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,
	target_id INTEGER NOT NULL REFERENCES observations(id) ON DELETE CASCADE,
	relation TEXT NOT NULL DEFAULT 'pending',
	status TEXT NOT NULL DEFAULT 'pending',
	reasoning TEXT NOT NULL DEFAULT '',
	confidence REAL NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	judged_at INTEGER
);
CREATE INDEX idx_rel_source ON relations(source_id);
CREATE INDEX idx_rel_target ON relations(target_id);
CREATE INDEX idx_rel_status ON relations(status);
CREATE TABLE prompts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	session_id TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL,
	created_at INTEGER NOT NULL
);
CREATE VIRTUAL TABLE observations_fts USING fts5(
	title, content, type, topic_key,
	content='observations', content_rowid='id',
	tokenize='trigram remove_diacritics 1'
);
CREATE TRIGGER obs_fts_ai AFTER INSERT ON observations BEGIN
	INSERT INTO observations_fts(rowid, title, content, type, topic_key)
	VALUES (new.id, new.title, new.content, new.type, new.topic_key);
END;
CREATE TRIGGER obs_fts_ad AFTER DELETE ON observations BEGIN
	INSERT INTO observations_fts(observations_fts, rowid, title, content, type, topic_key)
	VALUES ('delete', old.id, old.title, old.content, old.type, old.topic_key);
END;
CREATE TRIGGER obs_fts_au AFTER UPDATE OF title, content, type, topic_key ON observations BEGIN
	INSERT INTO observations_fts(observations_fts, rowid, title, content, type, topic_key)
	VALUES ('delete', old.id, old.title, old.content, old.type, old.topic_key);
	INSERT INTO observations_fts(rowid, title, content, type, topic_key)
	VALUES (new.id, new.title, new.content, new.type, new.topic_key);
END;
`

// migrations are applied in order; PRAGMA user_version tracks the count.
const schemaV2 = `
ALTER TABLE observations ADD COLUMN status TEXT NOT NULL DEFAULT 'active';
CREATE INDEX idx_obs_status ON observations(status);
`

var migrations = []string{schemaV1, schemaV2}

// Open opens (creating if needed) the memory database at dbPath, its parent
// directory, a .gitignore next to it, and the schema.
func Open(dbPath string) (*Store, error) {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(abs)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("memory: create dir: %w", err)
	}
	gi := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(gi); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(gi, []byte("memory.db*\n"), 0o644); err != nil {
			return nil, fmt.Errorf("memory: write .gitignore: %w", err)
		}
	}
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := url.URL{Path: p}
	dsn := "file:" + u.EscapedPath() +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, now: time.Now}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("memory: migrate: %w", err)
	}
	return s, nil
}

func (s *Store) migrate() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.txLocked(func(tx *sql.Tx) error {
		var v int
		if err := tx.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
			return err
		}
		for i := v; i < len(migrations); i++ {
			if _, err := tx.Exec(migrations[i]); err != nil {
				return fmt.Errorf("step %d: %w", i+1, err)
			}
		}
		_, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, len(migrations)))
		return err
	})
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// withTx runs fn in a write transaction, serialized in this process.
func (s *Store) withTx(fn func(tx *sql.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.txLocked(fn)
}

func (s *Store) txLocked(fn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

type queryer interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

func ts(t time.Time) int64      { return t.UnixMilli() }
func fromTS(ms int64) time.Time { return time.UnixMilli(ms).UTC() }
func nullTS(n sql.NullInt64) *time.Time {
	if !n.Valid {
		return nil
	}
	t := fromTS(n.Int64)
	return &t
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func clampLimit(n, def, max int) int {
	if n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// Stats returns counters for the store.
func (s *Store) Stats() (Stats, error) {
	st := Stats{ByType: map[string]int{}}
	row := s.db.QueryRow(`SELECT
		(SELECT count(*) FROM observations WHERE deleted_at IS NULL AND status = 'active'),
		(SELECT count(*) FROM observations WHERE deleted_at IS NOT NULL AND status = 'active'),
		(SELECT count(*) FROM sessions),
		(SELECT count(*) FROM sessions WHERE ended_at IS NULL),
		(SELECT count(*) FROM relations WHERE status = 'pending'),
		(SELECT count(*) FROM prompts),
		(SELECT count(*) FROM observations WHERE deleted_at IS NULL AND status = 'proposed')`)
	if err := row.Scan(&st.Observations, &st.Deleted, &st.Sessions, &st.OpenSessions, &st.PendingRelations, &st.Prompts, &st.Proposed); err != nil {
		return st, err
	}
	rows, err := s.db.Query(`SELECT type, count(*) FROM observations WHERE deleted_at IS NULL AND status = 'active' GROUP BY type`)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		var n int
		if err := rows.Scan(&t, &n); err != nil {
			return st, err
		}
		st.ByType[t] = n
	}
	return st, rows.Err()
}

// SavePrompt stores a user prompt (redacted and truncated) and returns its id.
func (s *Store) SavePrompt(sessionID, content string) (int64, error) {
	content = truncateBytes(strings.TrimSpace(redact(content)), maxContentBytes)
	if content == "" {
		return 0, errors.New("memory: prompt content is required")
	}
	var id int64
	err := s.withTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`INSERT INTO prompts(session_id, content, created_at) VALUES (?,?,?)`,
			strings.TrimSpace(sessionID), content, ts(s.now()))
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}
