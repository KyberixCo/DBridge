package memory

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// queryTerms splits a user query into alphanumeric terms, dropping every
// character that is special for FTS5.
func queryTerms(q string) []string {
	return strings.FieldsFunc(strings.ToLower(q), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// queryObservations is shared by Search and List. With a query it uses FTS5
// (each term quoted); if any term is shorter than 3 runes it falls back to LIKE.
func (s *Store) queryObservations(query, typ, scope, status string, includeDeleted bool, limit, offset int) ([]Observation, error) {
	typ, scope = strings.TrimSpace(typ), strings.TrimSpace(scope)
	if typ != "" && !contains(observationTypes, typ) {
		return nil, fmt.Errorf("memory: unknown type %q (valid: %s)", typ, strings.Join(observationTypes, ", "))
	}
	if scope != "" && !contains(scopes, scope) {
		return nil, fmt.Errorf("memory: unknown scope %q (valid: project, personal)", scope)
	}
	status = strings.TrimSpace(status)
	if status != "" && status != "all" && !contains(statuses, status) {
		return nil, fmt.Errorf("memory: unknown status %q (valid: active, proposed, all)", status)
	}
	if status == "" {
		status = "active"
	}
	var where []string
	var args []any
	if status != "all" {
		where = append(where, `o.status = ?`)
		args = append(args, status)
	}
	from := `observations o`
	order := `o.pinned DESC, o.updated_at DESC, o.id DESC`

	if strings.TrimSpace(query) != "" {
		terms := queryTerms(query)
		if len(terms) == 0 {
			return []Observation{}, nil
		}
		short := false
		for _, t := range terms {
			if utf8.RuneCountInString(t) < 3 {
				short = true
			}
		}
		if short {
			for _, t := range terms {
				p := "%" + escapeLike(t) + "%"
				where = append(where, `(lower(o.title) LIKE ? ESCAPE '\' OR lower(o.content) LIKE ? ESCAPE '\' OR lower(o.topic_key) LIKE ? ESCAPE '\' OR lower(o.type) LIKE ? ESCAPE '\')`)
				args = append(args, p, p, p, p)
			}
		} else {
			quoted := make([]string, len(terms))
			for i, t := range terms {
				quoted[i] = `"` + t + `"`
			}
			from = `observations_fts JOIN observations o ON o.id = observations_fts.rowid`
			where = append(where, `observations_fts MATCH ?`)
			args = append(args, strings.Join(quoted, " "))
			order = `observations_fts.rank, o.id DESC`
		}
	}
	if !includeDeleted {
		where = append(where, `o.deleted_at IS NULL`)
	}
	if typ != "" {
		where = append(where, `o.type = ?`)
		args = append(args, typ)
	}
	if scope != "" {
		where = append(where, `o.scope = ?`)
		args = append(args, scope)
	}
	q := `SELECT ` + obsCols + ` FROM ` + from
	if len(where) > 0 {
		q += ` WHERE ` + strings.Join(where, " AND ")
	}
	q += ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Observation{}
	for rows.Next() {
		o, err := scanObservation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Search finds live observations matching the query.
func (s *Store) Search(in SearchInput) ([]SearchHit, error) {
	if strings.TrimSpace(in.Query) == "" {
		return nil, errors.New("memory: query is required")
	}
	obs, err := s.queryObservations(in.Query, in.Type, in.Scope, "active", false, clampLimit(in.Limit, 10, 50), 0)
	if err != nil {
		return nil, err
	}
	hits := make([]SearchHit, 0, len(obs))
	for _, o := range obs {
		rels, err := relationsFor(s.db, o.ID)
		if err != nil {
			return nil, err
		}
		hits = append(hits, SearchHit{ID: o.ID, Type: o.Type, Title: o.Title, TopicKey: o.TopicKey, Scope: o.Scope,
			Preview: preview(o.Content, 240), Pinned: o.Pinned, UpdatedAt: o.UpdatedAt, Relations: rels})
	}
	return hits, nil
}

const relCols = `r.id, r.source_id, r.target_id, COALESCE(a.title,''), COALESCE(b.title,''), r.relation, r.status,
	r.reasoning, r.confidence, r.created_at, r.judged_at`
const relFrom = ` FROM relations r LEFT JOIN observations a ON a.id = r.source_id LEFT JOIN observations b ON b.id = r.target_id`

func scanRelations(rows *sql.Rows) ([]Relation, error) {
	defer rows.Close()
	out := []Relation{}
	for rows.Next() {
		var r Relation
		var created int64
		var judged sql.NullInt64
		if err := rows.Scan(&r.ID, &r.SourceID, &r.TargetID, &r.SourceTitle, &r.TargetTitle, &r.Relation, &r.Status,
			&r.Reasoning, &r.Confidence, &created, &judged); err != nil {
			return nil, err
		}
		r.CreatedAt, r.JudgedAt = fromTS(created), nullTS(judged)
		out = append(out, r)
	}
	return out, rows.Err()
}

func relationsFor(q queryer, id int64) ([]Relation, error) {
	rows, err := q.Query(`SELECT `+relCols+relFrom+` WHERE r.source_id = ? OR r.target_id = ? ORDER BY r.created_at, r.id`, id, id)
	if err != nil {
		return nil, err
	}
	return scanRelations(rows)
}

// Relations lists relations by status ("" = all), newest first.
func (s *Store) Relations(status string, limit int) ([]Relation, error) {
	q := `SELECT ` + relCols + relFrom
	var args []any
	if st := strings.TrimSpace(status); st != "" {
		q += ` WHERE r.status = ?`
		args = append(args, st)
	}
	q += ` ORDER BY r.created_at DESC, r.id LIMIT ?`
	args = append(args, clampLimit(limit, 50, 500))
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	return scanRelations(rows)
}

// Judge records a verdict on a pending relation.
func (s *Store) Judge(relationID, relation, reasoning string, confidence float64) error {
	relation = strings.TrimSpace(relation)
	if !contains(judgments, relation) {
		return fmt.Errorf("memory: unknown relation %q (valid: %s)", relation, strings.Join(judgments, ", "))
	}
	if confidence < 0 {
		confidence = 0
	}
	if confidence > 1 {
		confidence = 1
	}
	reasoning = truncateBytes(strings.TrimSpace(redact(reasoning)), maxContentBytes)
	return s.withTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE relations SET relation=?, status='judged', reasoning=?, confidence=?, judged_at=? WHERE id=?`,
			relation, reasoning, confidence, ts(s.now()), strings.TrimSpace(relationID))
		return expectRow(res, err, "relation", relationID)
	})
}

var stopwords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "from": true, "that": true, "this": true, "are": true,
	"was": true, "not": true, "use": true, "using": true, "how": true, "into": true, "when": true,
	"los": true, "las": true, "del": true, "una": true, "uno": true, "con": true, "por": true, "para": true,
	"que": true, "como": true, "sin": true, "sus": true, "esta": true, "este": true,
}

// significantTerms returns the distinct title terms of >=3 runes, minus stopwords.
func significantTerms(title string) map[string]bool {
	out := map[string]bool{}
	for _, t := range queryTerms(title) {
		if utf8.RuneCountInString(t) >= 3 && !stopwords[t] {
			out[t] = true
		}
	}
	return out
}

const maxCandidates = 5

// surfaceCandidates finds lexical conflict candidates for o and persists them
// as pending relations in their own transaction.
func (s *Store) surfaceCandidates(o Observation) ([]Candidate, error) {
	out := []Candidate{}
	err := s.withTx(func(tx *sql.Tx) error {
		if s.failCandidates {
			return errors.New("memory: candidate detection failed (test hook)")
		}
		rows, err := tx.Query(`SELECT id, title, type, topic_key FROM observations
			WHERE deleted_at IS NULL AND status = 'active' AND id <> ? ORDER BY updated_at DESC, id DESC LIMIT 2000`, o.ID)
		if err != nil {
			return err
		}
		type row struct {
			id                  int64
			title, typ, topicKy string
		}
		var all []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.title, &r.typ, &r.topicKy); err != nil {
				rows.Close()
				return err
			}
			all = append(all, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		mine := significantTerms(o.Title)
		for _, r := range all {
			if len(out) >= maxCandidates {
				break
			}
			theirs := significantTerms(r.title)
			shared := 0
			for t := range mine {
				if theirs[t] {
					shared++
				}
			}
			match := (o.TopicKey != "" && o.TopicKey == r.topicKy) ||
				shared >= 2 ||
				(len(mine) == 1 && len(theirs) == 1 && shared == 1)
			if !match {
				continue
			}
			var n int
			if err := tx.QueryRow(`SELECT count(*) FROM relations WHERE (source_id=? AND target_id=?) OR (source_id=? AND target_id=?)`,
				o.ID, r.id, r.id, o.ID).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				continue
			}
			rid := randomID(8)
			if _, err := tx.Exec(`INSERT INTO relations(id, source_id, target_id, relation, status, created_at) VALUES (?,?,?,'pending','pending',?)`,
				rid, o.ID, r.id, ts(s.now())); err != nil {
				return err
			}
			out = append(out, Candidate{RelationID: rid, ObservationID: r.id, Title: r.title, Type: r.typ, TopicKey: r.topicKy})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
