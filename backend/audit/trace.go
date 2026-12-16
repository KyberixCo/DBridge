package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"oramcp/backend/models"

	_ "modernc.org/sqlite"
)

const (
	traceDBName   = "traces.db"
	tracePageSize = 50
	traceDayMS    = int64(24 * time.Hour / time.Millisecond)
)

const traceSchema = `
CREATE TABLE IF NOT EXISTS trace_state (
	singleton INTEGER PRIMARY KEY CHECK (singleton = 1),
	retention_days INTEGER NOT NULL CHECK (retention_days BETWEEN 1 AND 3650),
	anchor_id INTEGER NOT NULL,
	anchor_hash TEXT NOT NULL,
	tail_id INTEGER NOT NULL,
	tail_hash TEXT NOT NULL
);
INSERT INTO trace_state VALUES (1, 30, 0, '', 0, '') ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS trace_entries (
	id INTEGER PRIMARY KEY,
	timestamp INTEGER,
	summary BLOB,
	agent TEXT NOT NULL,
	project TEXT NOT NULL,
	tool TEXT NOT NULL,
	outcome TEXT NOT NULL,
	request TEXT NOT NULL,
	response TEXT NOT NULL,
	prev_hash TEXT NOT NULL,
	hash TEXT NOT NULL,
	CHECK (
		(timestamp IS NOT NULL AND summary IS NOT NULL) OR
		(timestamp IS NULL AND summary IS NULL AND agent = '' AND project = '' AND
		 tool = '' AND outcome = '' AND request = '' AND response = '')
	)
);
CREATE INDEX IF NOT EXISTS trace_expiry ON trace_entries(timestamp) WHERE timestamp IS NOT NULL;
`

// TraceStore stores sanitized MCP exchanges independently of legacy audit files.
type TraceStore struct {
	db  *sql.DB
	now func() time.Time
}

// OpenTraceStore opens the private SQLite store beneath dir. All processes use
// the same SQLite write lock to assign IDs, update the chain head, and prune.
func OpenTraceStore(dir string) (*TraceStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("trace store directory is required")
	}
	dir, err := filepath.Abs(filepath.Join(dir, "mcp-traces"))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := checkPrivateTracePath(dir, true); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, traceDBName)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		if err := f.Close(); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	if err := checkPrivateTracePath(path, false); err != nil {
		return nil, err
	}
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := url.URL{Path: p}
	// Secure deletion clears reused database pages. A rollback journal, unlike
	// a persistent WAL, does not keep older versions available after commit.
	dsn := "file:" + u.EscapedPath() + "?mode=rw&_pragma=busy_timeout(5000)&_pragma=secure_delete(ON)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	s := &TraceStore{db: db, now: time.Now}
	if err := s.transaction(func(tx *sql.Tx) error {
		_, err := tx.Exec(traceSchema)
		return err
	}); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize trace store: %w", err)
	}
	return s, nil
}

func checkPrivateTracePath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	wrongType := (directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular())
	if wrongType || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return fmt.Errorf("trace store requires a private, non-symlink path: %s", path)
	}
	return nil
}

func (s *TraceStore) Close() error { return s.db.Close() }

func (s *TraceStore) transaction(fn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// RecordTrace assigns an ID and persists an entry already sanitized by the
// caller. Expired input is discarded rather than persisted until the next prune.
func (s *TraceStore) RecordTrace(e models.TraceEntry) error {
	return s.transaction(func(tx *sql.Tx) error {
		var days int
		var tail int64
		var prev string
		if err := tx.QueryRow(`SELECT retention_days, tail_id, tail_hash FROM trace_state WHERE singleton = 1`).
			Scan(&days, &tail, &prev); err != nil {
			return err
		}
		now := s.now().UnixMilli()
		if e.Timestamp == 0 {
			e.Timestamp = now
		}
		if e.Timestamp < now-int64(days)*traceDayMS {
			return nil
		}
		e.ID = tail + 1
		request, response := e.Request, e.Response
		e.Request, e.Response = "", ""
		summary, err := json.Marshal(e)
		if err != nil {
			return err
		}
		hash := traceHash(prev, summary, request, response)
		if _, err := tx.Exec(`INSERT INTO trace_entries
			(id, timestamp, summary, agent, project, tool, outcome, request, response, prev_hash, hash)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			e.ID, e.Timestamp, summary, strings.ToLower(e.Agent), strings.ToLower(e.Project),
			strings.ToLower(e.Tool), e.Outcome, request, response, prev, hash); err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE trace_state SET tail_id = ?, tail_hash = ? WHERE singleton = 1`, e.ID, hash)
		return err
	})
}

const visibleTraces = ` FROM trace_entries
	WHERE timestamp >= ? - (SELECT retention_days FROM trace_state WHERE singleton = 1) * ?`

// List returns at most 50 matching entries without loading their payloads.
func (s *TraceStore) List(f models.TraceFilter) ([]models.TraceEntry, error) {
	q := "SELECT summary" + visibleTraces
	args := []any{s.now().UnixMilli(), traceDayMS}
	for _, bound := range []struct {
		clause string
		value  int64
	}{
		{" AND id < ?", f.BeforeID},
		{" AND timestamp >= ?", f.From},
		{" AND timestamp < ?", f.Until},
	} {
		if bound.value != 0 {
			q += bound.clause
			args = append(args, bound.value)
		}
	}
	for _, condition := range []struct{ clause, value string }{
		{" AND instr(agent, ?) > 0", strings.ToLower(f.Agent)},
		{" AND instr(project, ?) > 0", strings.ToLower(f.Project)},
		{" AND instr(tool, ?) > 0", strings.ToLower(f.Tool)},
		{" AND outcome = ?", f.Outcome},
	} {
		if condition.value != "" {
			q += condition.clause
			args = append(args, condition.value)
		}
	}
	rows, err := s.db.Query(q+" ORDER BY id DESC LIMIT ?", append(args, tracePageSize)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.TraceEntry, 0, tracePageSize)
	for rows.Next() {
		var summary []byte
		var e models.TraceEntry
		if err := rows.Scan(&summary); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(summary, &e); err != nil {
			return nil, errors.New("invalid trace summary")
		}
		e.Request, e.Response = "", ""
		out = append(out, e)
	}
	return out, rows.Err()
}

// Detail returns sql.ErrNoRows for an absent or expired trace.
func (s *TraceStore) Detail(id int64) (models.TraceEntry, error) {
	var e models.TraceEntry
	var summary []byte
	var request, response string
	err := s.db.QueryRow("SELECT summary, request, response"+visibleTraces+" AND id = ?",
		s.now().UnixMilli(), traceDayMS, id).Scan(&summary, &request, &response)
	if err != nil {
		return e, err
	}
	if err := json.Unmarshal(summary, &e); err != nil {
		return models.TraceEntry{}, errors.New("invalid trace summary")
	}
	e.Request, e.Response = request, response
	return e, nil
}

func (s *TraceStore) RetentionDays() (int, error) {
	var days int
	err := s.db.QueryRow(`SELECT retention_days FROM trace_state WHERE singleton = 1`).Scan(&days)
	return days, err
}

// SetRetentionDays applies the stricter cutoff before committing the setting so
// increasing retention cannot resurrect traces already hidden by expiry.
func (s *TraceStore) SetRetentionDays(days int) error {
	if days < 1 || days > 3650 {
		return errors.New("trace retention must be between 1 and 3650 days")
	}
	return s.transaction(func(tx *sql.Tx) error {
		now := s.now().UnixMilli()
		previousCutoff, err := traceCutoff(tx, now)
		if err != nil {
			return err
		}
		if err := s.prune(tx, max(previousCutoff, now-int64(days)*traceDayMS)); err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE trace_state SET retention_days = ? WHERE singleton = 1`, days)
		return err
	})
}

func traceCutoff(tx *sql.Tx, now int64) (int64, error) {
	var cutoff int64
	err := tx.QueryRow(`SELECT ? - retention_days * ? FROM trace_state WHERE singleton = 1`,
		now, traceDayMS).Scan(&cutoff)
	return cutoff, err
}

func (s *TraceStore) Prune() error {
	return s.transaction(func(tx *sql.Tx) error {
		cutoff, err := traceCutoff(tx, s.now().UnixMilli())
		if err != nil {
			return err
		}
		return s.prune(tx, cutoff)
	})
}

// Verify reads a single SQLite snapshot while concurrent writers keep using
// separate connections and processes.
func (s *TraceStore) Verify() (models.AuditVerification, error) {
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return models.AuditVerification{}, err
	}
	defer tx.Rollback()
	return s.verify(tx)
}
