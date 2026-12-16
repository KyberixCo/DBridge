package memory

import (
	"fmt"
	"strings"
)

const (
	defaultContextBytes = 16 * 1024
	maxContextBytes     = 64 * 1024
)

// budgetWriter appends lines while keeping the total under a byte budget.
type budgetWriter struct {
	sb  strings.Builder
	max int
}

func (w *budgetWriter) add(line string) bool {
	if w.sb.Len()+len(line)+1 > w.max {
		return false
	}
	w.sb.WriteString(line)
	w.sb.WriteByte('\n')
	return true
}

// Context renders a markdown digest of pinned and recent observations and
// recent session summaries. The output never exceeds MaxBytes (default 16 KiB,
// clamped to 64 KiB) and never splits a UTF-8 rune.
func (s *Store) Context(in ContextInput) (string, error) {
	budget := in.MaxBytes
	if budget <= 0 {
		budget = defaultContextBytes
	}
	if budget > maxContextBytes {
		budget = maxContextBytes
	}
	rows, err := s.db.Query(`SELECT ` + obsCols + ` FROM observations o WHERE o.deleted_at IS NULL AND o.status = 'active'
		ORDER BY o.pinned DESC, o.updated_at DESC, o.id DESC LIMIT 200`)
	if err != nil {
		return "", err
	}
	var pinned, recent []Observation
	for rows.Next() {
		o, err := scanObservation(rows)
		if err != nil {
			rows.Close()
			return "", err
		}
		if in.ExcludeTopics[o.TopicKey] && o.TopicKey != "" {
			continue
		}
		if o.Pinned {
			pinned = append(pinned, o)
		} else if o.Type != "session_summary" {
			recent = append(recent, o)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	sessions, err := s.Sessions(5)
	if err != nil {
		return "", err
	}

	w := &budgetWriter{max: budget}
	line := func(o Observation) string {
		l := fmt.Sprintf("- #%d [%s] %s", o.ID, o.Type, o.Title)
		if o.TopicKey != "" {
			l += " (" + o.TopicKey + ")"
		}
		if !in.Compact {
			l += " — " + preview(o.Content, 300)
		}
		return l
	}
	header := "# Project memory"
	if in.Title != "" {
		header = in.Title
	}
	ok := w.add(header)
	section := func(title string, n int, each func(i int) string) {
		if !ok || n == 0 {
			return
		}
		if !w.add("\n## " + title) {
			ok = false
			return
		}
		for i := 0; i < n; i++ {
			if !w.add(each(i)) {
				ok = false
				return
			}
		}
	}
	section("Pinned", len(pinned), func(i int) string { return line(pinned[i]) })
	section("Recent observations", len(recent), func(i int) string { return line(recent[i]) })
	var done []Session
	for _, se := range sessions {
		if se.EndedAt != nil && se.Summary != "" {
			done = append(done, se)
		}
	}
	section("Recent sessions", len(done), func(i int) string {
		l := fmt.Sprintf("- %s (%s)", done[i].ID, done[i].EndedAt.Format("2006-01-02"))
		if !in.Compact {
			l += " — " + preview(done[i].Summary, 300)
		}
		return l
	})
	out := w.sb.String()
	if out == "" {
		out = truncateBytes(header+"\n", budget)
	}
	return out, nil
}
