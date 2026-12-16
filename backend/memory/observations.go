package memory

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const dedupeWindow = 15 * time.Minute

const obsCols = `o.id, o.session_id, o.type, o.title, o.content, o.scope, o.topic_key,
	o.revision_count, o.duplicate_count, o.pinned, o.created_at, o.updated_at, o.last_seen_at, o.deleted_at, o.status`

type scanner interface{ Scan(dest ...any) error }

func scanObservation(r scanner) (Observation, error) {
	var o Observation
	var pinned int
	var created, updated, seen int64
	var deleted sql.NullInt64
	err := r.Scan(&o.ID, &o.SessionID, &o.Type, &o.Title, &o.Content, &o.Scope, &o.TopicKey,
		&o.RevisionCount, &o.DuplicateCount, &pinned, &created, &updated, &seen, &deleted, &o.Status)
	if err != nil {
		return o, err
	}
	o.Pinned = pinned != 0
	o.CreatedAt, o.UpdatedAt, o.LastSeenAt = fromTS(created), fromTS(updated), fromTS(seen)
	o.DeletedAt = nullTS(deleted)
	return o, nil
}

func getObservation(q queryer, id int64) (Observation, error) {
	o, err := scanObservation(q.QueryRow(`SELECT `+obsCols+` FROM observations o WHERE o.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return o, notFound("observation", id)
	}
	return o, err
}

func normTopic(s string) string {
	return truncateRunes(strings.ToLower(strings.TrimSpace(redact(s))), maxTopicRunes)
}

func cleanTitle(s string) string {
	return truncateRunes(strings.Join(strings.Fields(redact(s)), " "), maxTitleRunes)
}

func cleanContent(s string) string {
	return strings.TrimSpace(truncateBytes(strings.TrimSpace(redact(s)), maxContentBytes))
}

// ensureOpenSession creates the session when unknown and rejects ended ones.
func (s *Store) ensureOpenSession(tx *sql.Tx, id string) error {
	var ended sql.NullInt64
	err := tx.QueryRow(`SELECT ended_at FROM sessions WHERE id = ?`, id).Scan(&ended)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.Exec(`INSERT INTO sessions(id, directory, started_at) VALUES (?, '', ?)`, id, ts(s.now()))
		return err
	case err != nil:
		return err
	case ended.Valid:
		return fmt.Errorf("memory: session %q has ended", id)
	}
	return nil
}

// Save stores an observation: it upserts by topic_key, dedupes exact repeats
// inside a 15-minute window, and otherwise creates a new row. Conflict
// candidates are detected afterwards and never roll the save back.
func (s *Store) Save(in SaveInput) (SaveResult, error) {
	typ := strings.TrimSpace(in.Type)
	if !contains(observationTypes, typ) {
		return SaveResult{}, fmt.Errorf("memory: unknown type %q (valid: %s)", in.Type, strings.Join(observationTypes, ", "))
	}
	scope := strings.TrimSpace(in.Scope)
	if scope == "" {
		scope = "project"
	}
	if !contains(scopes, scope) {
		return SaveResult{}, fmt.Errorf("memory: unknown scope %q (valid: project, personal)", in.Scope)
	}
	title, content := cleanTitle(in.Title), cleanContent(in.Content)
	if title == "" {
		return SaveResult{}, errors.New("memory: title is required")
	}
	if content == "" {
		return SaveResult{}, errors.New("memory: content is required")
	}
	topic := normTopic(in.TopicKey)
	session := strings.TrimSpace(in.SessionID)
	hash := hashObservation(scope, typ, title, content)
	status := "active"
	if in.Proposed {
		status = "proposed"
	}

	res := SaveResult{Candidates: []Candidate{}, CandidateStatus: "ok"}
	err := s.withTx(func(tx *sql.Tx) error {
		if session != "" {
			if err := s.ensureOpenSession(tx, session); err != nil {
				return err
			}
		}
		now := ts(s.now())
		var id int64
		action := "created"

		if topic != "" {
			var oldTitle, oldContent, oldHash string
			var rev int
			err := tx.QueryRow(`SELECT id, title, content, revision_count, normalized_hash FROM observations
				WHERE scope = ? AND topic_key = ? AND status = ? AND deleted_at IS NULL ORDER BY updated_at DESC, id DESC LIMIT 1`,
				scope, topic, status).Scan(&id, &oldTitle, &oldContent, &rev, &oldHash)
			switch {
			case err == nil && oldHash == hash:
				action = "deduplicated"
			case err == nil:
				action = "updated"
				if _, err := tx.Exec(`INSERT INTO observation_versions(observation_id, version, title, content, created_at) VALUES (?,?,?,?,?)`,
					id, rev, oldTitle, oldContent, now); err != nil {
					return err
				}
				if _, err := tx.Exec(`UPDATE observations SET type=?, title=?, content=?, normalized_hash=?, revision_count=?,
					updated_at=?, last_seen_at=? WHERE id=?`, typ, title, content, hash, rev+1, now, now, id); err != nil {
					return err
				}
			case !errors.Is(err, sql.ErrNoRows):
				return err
			default:
				id = 0
			}
		}
		if id == 0 {
			err := tx.QueryRow(`SELECT id FROM observations WHERE normalized_hash = ? AND status = ? AND deleted_at IS NULL AND last_seen_at >= ?
				ORDER BY id DESC LIMIT 1`, hash, status, now-dedupeWindow.Milliseconds()).Scan(&id)
			switch {
			case err == nil:
				action = "deduplicated"
			case !errors.Is(err, sql.ErrNoRows):
				return err
			}
		}
		switch {
		case id == 0:
			r, err := tx.Exec(`INSERT INTO observations(session_id, type, title, content, scope, topic_key, normalized_hash,
				status, created_at, updated_at, last_seen_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
				session, typ, title, content, scope, topic, hash, status, now, now, now)
			if err != nil {
				return err
			}
			if id, err = r.LastInsertId(); err != nil {
				return err
			}
		case action == "deduplicated":
			if _, err := tx.Exec(`UPDATE observations SET duplicate_count = duplicate_count + 1, last_seen_at = ? WHERE id = ?`, now, id); err != nil {
				return err
			}
		}
		o, err := getObservation(tx, id)
		res.Observation, res.Action = o, action
		return err
	})
	if err != nil {
		return SaveResult{}, err
	}
	if res.Action != "deduplicated" {
		cands, cerr := s.surfaceCandidates(res.Observation)
		if cerr != nil {
			res.CandidateStatus = "incomplete"
		} else {
			res.Candidates = cands
		}
	}
	return res, nil
}

// Update edits an observation. A title or content change stores the previous
// values as a version and bumps revision_count.
func (s *Store) Update(id int64, in UpdateInput) (Observation, error) {
	var out Observation
	typ := strings.TrimSpace(in.Type)
	if typ != "" && !contains(observationTypes, typ) {
		return out, fmt.Errorf("memory: unknown type %q (valid: %s)", in.Type, strings.Join(observationTypes, ", "))
	}
	err := s.withTx(func(tx *sql.Tx) error {
		cur, err := getObservation(tx, id)
		if err != nil {
			return err
		}
		if cur.DeletedAt != nil {
			return fmt.Errorf("memory: observation %d is deleted; restore it first", id)
		}
		title, content, topic, newType := cur.Title, cur.Content, cur.TopicKey, cur.Type
		if strings.TrimSpace(in.Title) != "" {
			title = cleanTitle(in.Title)
		}
		if strings.TrimSpace(in.Content) != "" {
			content = cleanContent(in.Content)
		}
		if strings.TrimSpace(in.TopicKey) != "" {
			topic = normTopic(in.TopicKey)
		}
		if typ != "" {
			newType = typ
		}
		if title == "" || content == "" {
			return errors.New("memory: title and content cannot be empty")
		}
		now := ts(s.now())
		rev := cur.RevisionCount
		if title != cur.Title || content != cur.Content {
			if _, err := tx.Exec(`INSERT INTO observation_versions(observation_id, version, title, content, created_at) VALUES (?,?,?,?,?)`,
				id, cur.RevisionCount, cur.Title, cur.Content, now); err != nil {
				return err
			}
			rev++
		}
		if _, err := tx.Exec(`UPDATE observations SET type=?, title=?, content=?, topic_key=?, normalized_hash=?, revision_count=?, updated_at=?
			WHERE id=?`, newType, title, content, topic, hashObservation(cur.Scope, newType, title, content), rev, now, id); err != nil {
			return err
		}
		out, err = getObservation(tx, id)
		return err
	})
	return out, err
}

// Delete soft-deletes an observation, or removes it permanently when hard.
func (s *Store) Delete(id int64, hard bool) error {
	return s.withTx(func(tx *sql.Tx) error {
		var res sql.Result
		var err error
		if hard {
			res, err = tx.Exec(`DELETE FROM observations WHERE id = ?`, id)
		} else {
			res, err = tx.Exec(`UPDATE observations SET deleted_at = COALESCE(deleted_at, ?) WHERE id = ?`, ts(s.now()), id)
		}
		return expectRow(res, err, "observation", id)
	})
}

// Restore undoes a soft delete.
func (s *Store) Restore(id int64) error {
	return s.withTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE observations SET deleted_at = NULL WHERE id = ?`, id)
		return expectRow(res, err, "observation", id)
	})
}

// SetPinned pins or unpins an observation.
func (s *Store) SetPinned(id int64, pinned bool) error {
	return s.withTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE observations SET pinned = ? WHERE id = ?`, boolInt(pinned), id)
		return expectRow(res, err, "observation", id)
	})
}

func expectRow(res sql.Result, err error, what string, id any) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound(what, id)
	}
	return nil
}

// Get returns an observation with its versions and relations.
func (s *Store) Get(id int64) (ObservationDetail, error) {
	d := ObservationDetail{Versions: []Version{}, Relations: []Relation{}}
	o, err := getObservation(s.db, id)
	if err != nil {
		return d, err
	}
	d.Observation = o
	rows, err := s.db.Query(`SELECT version, title, content, created_at FROM observation_versions
		WHERE observation_id = ? ORDER BY version`, id)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var v Version
		var c int64
		if err := rows.Scan(&v.Version, &v.Title, &v.Content, &c); err != nil {
			return d, err
		}
		v.CreatedAt = fromTS(c)
		d.Versions = append(d.Versions, v)
	}
	if err := rows.Err(); err != nil {
		return d, err
	}
	d.Relations, err = relationsFor(s.db, id)
	return d, err
}

// List returns observations newest first, optionally filtered.
func (s *Store) List(in ListInput) ([]Observation, error) {
	return s.queryObservations(in.Query, in.Type, in.Scope, in.Status, in.IncludeDeleted,
		clampLimit(in.Limit, 50, 500), max(in.Offset, 0))
}

// Approve turns a proposal into active knowledge. When an active observation
// with the same scope and topic key exists, it receives the proposal's content
// (keeping its history) and the proposal row is removed.
func (s *Store) Approve(id int64) (Observation, error) {
	var out Observation
	err := s.withTx(func(tx *sql.Tx) error {
		p, err := getObservation(tx, id)
		if err != nil {
			return err
		}
		if p.Status != "proposed" {
			return fmt.Errorf("memory: observation %d is not a proposal", id)
		}
		now := ts(s.now())
		if p.TopicKey != "" {
			var tid int64
			var oldTitle, oldContent string
			var rev int
			err := tx.QueryRow(`SELECT id, title, content, revision_count FROM observations
				WHERE scope = ? AND topic_key = ? AND status = 'active' AND deleted_at IS NULL
				ORDER BY updated_at DESC, id DESC LIMIT 1`, p.Scope, p.TopicKey).Scan(&tid, &oldTitle, &oldContent, &rev)
			switch {
			case err == nil:
				if _, err := tx.Exec(`INSERT INTO observation_versions(observation_id, version, title, content, created_at) VALUES (?,?,?,?,?)`,
					tid, rev, oldTitle, oldContent, now); err != nil {
					return err
				}
				if _, err := tx.Exec(`UPDATE observations SET type=?, title=?, content=?, normalized_hash=?, revision_count=?,
					updated_at=?, last_seen_at=? WHERE id=?`, p.Type, p.Title, p.Content,
					hashObservation(p.Scope, p.Type, p.Title, p.Content), rev+1, now, now, tid); err != nil {
					return err
				}
				if _, err := tx.Exec(`DELETE FROM observations WHERE id = ?`, id); err != nil {
					return err
				}
				out, err = getObservation(tx, tid)
				return err
			case !errors.Is(err, sql.ErrNoRows):
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE observations SET status='active', updated_at=? WHERE id=?`, now, id); err != nil {
			return err
		}
		out, err = getObservation(tx, id)
		return err
	})
	return out, err
}

// Reject permanently removes a proposal.
func (s *Store) Reject(id int64) error {
	return s.withTx(func(tx *sql.Tx) error {
		p, err := getObservation(tx, id)
		if err != nil {
			return err
		}
		if p.Status != "proposed" {
			return fmt.Errorf("memory: observation %d is not a proposal", id)
		}
		_, err = tx.Exec(`DELETE FROM observations WHERE id = ?`, id)
		return err
	})
}
