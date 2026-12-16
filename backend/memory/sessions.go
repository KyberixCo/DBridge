package memory

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const sessionCols = `s.id, s.directory, s.summary, s.started_at, s.ended_at,
	(SELECT count(*) FROM observations o WHERE o.session_id = s.id AND o.deleted_at IS NULL AND o.status = 'active')`

func scanSession(r scanner) (Session, error) {
	var se Session
	var started int64
	var ended sql.NullInt64
	if err := r.Scan(&se.ID, &se.Directory, &se.Summary, &started, &ended, &se.Observations); err != nil {
		return se, err
	}
	se.StartedAt, se.EndedAt = fromTS(started), nullTS(ended)
	return se, nil
}

func getSession(q queryer, id string) (Session, error) {
	se, err := scanSession(q.QueryRow(`SELECT `+sessionCols+` FROM sessions s WHERE s.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return se, notFound("session", id)
	}
	return se, err
}

// StartSession opens a session (empty id generates one). Starting an open
// session returns it unchanged; an ended session cannot be restarted.
func (s *Store) StartSession(id, directory string) (Session, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		id = "s-" + randomID(8)
	}
	var out Session
	err := s.withTx(func(tx *sql.Tx) error {
		cur, err := getSession(tx, id)
		switch {
		case err == nil:
			if cur.EndedAt != nil {
				return fmt.Errorf("memory: session %q has ended and cannot be restarted", id)
			}
			out = cur
			return nil
		case !errors.Is(err, ErrNotFound):
			return err
		}
		if _, err := tx.Exec(`INSERT INTO sessions(id, directory, started_at) VALUES (?,?,?)`,
			id, strings.TrimSpace(directory), ts(s.now())); err != nil {
			return err
		}
		out, err = getSession(tx, id)
		return err
	})
	return out, err
}

// EndSession atomically closes a session and stores its summary both on the
// session and as a session_summary observation.
func (s *Store) EndSession(id, summary string) (Session, error) {
	id = strings.TrimSpace(id)
	summary = cleanContent(summary)
	if summary == "" {
		return Session{}, errors.New("memory: summary is required to end a session")
	}
	var out Session
	err := s.withTx(func(tx *sql.Tx) error {
		cur, err := getSession(tx, id)
		if err != nil {
			return err
		}
		if cur.EndedAt != nil {
			return fmt.Errorf("memory: session %q has already ended", id)
		}
		now := ts(s.now())
		if _, err := tx.Exec(`UPDATE sessions SET ended_at = ?, summary = ? WHERE id = ?`, now, summary, id); err != nil {
			return err
		}
		title := "Session summary " + id
		if _, err := tx.Exec(`INSERT INTO observations(session_id, type, title, content, scope, normalized_hash, created_at, updated_at, last_seen_at)
			VALUES (?, 'session_summary', ?, ?, 'project', ?, ?, ?, ?)`,
			id, title, summary, hashObservation("project", "session_summary", title, summary), now, now, now); err != nil {
			return err
		}
		out, err = getSession(tx, id)
		return err
	})
	return out, err
}

// Sessions lists sessions, newest first (default 20, max 200).
func (s *Store) Sessions(limit int) ([]Session, error) {
	rows, err := s.db.Query(`SELECT `+sessionCols+` FROM sessions s ORDER BY s.started_at DESC, s.id LIMIT ?`, clampLimit(limit, 20, 200))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Session{}
	for rows.Next() {
		se, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, se)
	}
	return out, rows.Err()
}
