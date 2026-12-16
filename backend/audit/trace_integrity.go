package audit

import (
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"oramcp/backend/models"
)

func traceHash(prev string, summary []byte, request, response string) string {
	h := sha256.New()
	var size [8]byte
	for _, part := range [][]byte{[]byte(prev), summary, []byte(request), []byte(response)} {
		binary.LittleEndian.PutUint64(size[:], uint64(len(part)))
		h.Write(size[:])
		h.Write(part)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func validTracePoint(id int64, hash string) bool {
	if id == 0 {
		return hash == ""
	}
	if id < 0 || len(hash) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

func (s *TraceStore) verify(tx *sql.Tx) (models.AuditVerification, error) {
	result := models.AuditVerification{
		VerifiedAt: s.now().UTC(), Files: []string{traceDBName}, Problems: []string{},
	}
	var prevID, tailID int64
	var prev, tail string
	if err := tx.QueryRow(`SELECT anchor_id, anchor_hash, tail_id, tail_hash FROM trace_state WHERE singleton = 1`).
		Scan(&prevID, &prev, &tailID, &tail); err != nil {
		return result, err
	}
	bad := func(problem string) (models.AuditVerification, error) {
		result.Problems = append(result.Problems, problem)
		return result, nil
	}
	if !validTracePoint(prevID, prev) || !validTracePoint(tailID, tail) || prevID > tailID {
		return bad("Invalid trace chain anchor or head")
	}
	rows, err := tx.Query(`SELECT id, timestamp, summary, agent, project, tool, outcome,
		request, response, prev_hash, hash FROM trace_entries ORDER BY id`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	sessions := make(map[string]struct{})
	for rows.Next() {
		var id int64
		var timestamp sql.NullInt64
		var summary []byte
		var agent, project, tool, outcome, request, response, link, hash string
		if err := rows.Scan(&id, &timestamp, &summary, &agent, &project, &tool, &outcome,
			&request, &response, &link, &hash); err != nil {
			return result, err
		}
		if id != prevID+1 || link != prev || !validTracePoint(id, hash) {
			return bad(fmt.Sprintf("Broken trace chain at entry %d", id))
		}
		if timestamp.Valid {
			var e models.TraceEntry
			if err := json.Unmarshal(summary, &e); err != nil || e.ID != id || e.Timestamp != timestamp.Int64 ||
				strings.ToLower(e.Agent) != agent || strings.ToLower(e.Project) != project ||
				strings.ToLower(e.Tool) != tool || e.Outcome != outcome || e.Request != "" || e.Response != "" {
				return bad(fmt.Sprintf("Invalid trace metadata at entry %d", id))
			}
			if traceHash(prev, summary, request, response) != hash {
				return bad(fmt.Sprintf("Invalid trace hash at entry %d", id))
			}
			result.Entries++
			if e.SessionID != "" {
				sessions[e.SessionID] = struct{}{}
			}
		} else if summary != nil || agent != "" || project != "" || tool != "" || outcome != "" || request != "" || response != "" {
			return bad(fmt.Sprintf("Unexpected data at expired trace entry %d", id))
		}
		prevID, prev = id, hash
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	if prevID != tailID || prev != tail {
		return bad("Trace chain does not reach its recorded head")
	}
	result.Sessions = len(sessions)
	result.OK = true
	return result, nil
}

func (s *TraceStore) prune(tx *sql.Tx, cutoff int64) error {
	var expired bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM trace_entries WHERE timestamp < ?)`, cutoff).Scan(&expired); err != nil || !expired {
		return err
	}
	// Never replace altered data or missing links with a trusted prune anchor.
	v, err := s.verify(tx)
	if err != nil {
		return err
	}
	if !v.OK {
		return fmt.Errorf("cannot prune traces with invalid integrity: %s", v.Problems[0])
	}
	// Time and insertion order can differ; keep only IDs and hashes to bridge
	// expired interior links. Fold the entire expired prefix into one anchor.
	if _, err := tx.Exec(`UPDATE trace_entries
		SET timestamp = NULL, summary = NULL, agent = '', project = '', tool = '',
		    outcome = '', request = '', response = ''
		WHERE timestamp < ?`, cutoff); err != nil {
		return err
	}
	var id int64
	var hash string
	err = tx.QueryRow(`SELECT id, hash FROM trace_entries WHERE timestamp IS NULL
		AND id < COALESCE((SELECT MIN(id) FROM trace_entries WHERE timestamp IS NOT NULL), (SELECT tail_id + 1 FROM trace_state))
		ORDER BY id DESC LIMIT 1`).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE trace_state SET anchor_id = ?, anchor_hash = ? WHERE singleton = 1`, id, hash); err != nil {
		return err
	}
	_, err = tx.Exec(`DELETE FROM trace_entries WHERE id <= ?`, id)
	return err
}
