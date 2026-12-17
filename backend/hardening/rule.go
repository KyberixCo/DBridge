package hardening

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Rule is a single hardening rule.
type Rule struct {
	ID          string     `json:"id"`
	Key         string     `json:"key"`
	Scope       string     `json:"scope"`
	WorkspaceID string     `json:"workspaceId"`
	Path        string     `json:"path"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Category    string     `json:"category"`
	Severity    string     `json:"severity"`
	Priority    int        `json:"priority"`
	Enabled     bool       `json:"enabled"`
	Tags        []string   `json:"tags"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	Check       *RuleCheck `json:"check,omitempty"`
}

// RuleFilter narrows ListRules results.
type RuleFilter struct {
	Scope           string `json:"scope"`
	WorkspaceID     string `json:"workspaceId"`
	Path            string `json:"path"`
	Query           string `json:"query"`
	IncludeDisabled bool   `json:"includeDisabled"`
}

var keyRe = regexp.MustCompile(`^[a-z0-9]+(?:[._:/-][a-z0-9]+)*$`)

const ruleCols = `id, key, scope, COALESCE(workspace_id, ''), path, title, content, category, severity, priority, enabled, tags, created_at, updated_at, check_json`

func scanRule(sc scanner) (Rule, error) {
	var r Rule
	var en int
	var tags, c, u string
	var check sql.NullString
	if err := sc.Scan(&r.ID, &r.Key, &r.Scope, &r.WorkspaceID, &r.Path, &r.Title, &r.Content,
		&r.Category, &r.Severity, &r.Priority, &en, &tags, &c, &u, &check); err != nil {
		return Rule{}, err
	}
	if check.Valid {
		if err := json.Unmarshal([]byte(check.String), &r.Check); err != nil {
			return Rule{}, fmt.Errorf("decode check for rule %q: %w", r.ID, err)
		}
		if err := r.Check.Validate(); err != nil {
			return Rule{}, fmt.Errorf("rule %q: %w", r.ID, err)
		}
	}
	r.Enabled = en != 0
	r.Tags = unmarshalList(tags)
	r.CreatedAt, r.UpdatedAt = parseTime(c), parseTime(u)
	return r, nil
}

func validScope(s string) bool {
	return s == ScopeGlobal || s == ScopeWorkspace || s == ScopePath
}

// normalizeRule validates and cleans a rule (without touching ID/timestamps or
// checking that the workspace exists).
func normalizeRule(r Rule) (Rule, error) {
	if err := r.Check.Validate(); err != nil {
		return r, err
	}
	r.Key = strings.ToLower(strings.TrimSpace(r.Key))
	if r.Key != "" && !keyRe.MatchString(r.Key) {
		return r, fmt.Errorf("invalid key %q: use a lowercase slug (letters, digits, . _ : / -)", r.Key)
	}
	if !validScope(r.Scope) {
		return r, fmt.Errorf("invalid scope %q: must be global, workspace or path", r.Scope)
	}
	r.Title = strings.TrimSpace(r.Title)
	r.Content = strings.TrimSpace(r.Content)
	if r.Title == "" {
		return r, errors.New("rule title is required")
	}
	if r.Content == "" {
		return r, errors.New("rule content is required")
	}
	r.Category = strings.TrimSpace(r.Category)
	r.Severity = strings.ToLower(strings.TrimSpace(r.Severity))
	if r.Severity == "" {
		r.Severity = SeverityShould
	}
	if r.Severity != SeverityMust && r.Severity != SeverityShould && r.Severity != SeverityInfo {
		return r, fmt.Errorf("invalid severity %q: must be must, should or info", r.Severity)
	}
	r.WorkspaceID = strings.TrimSpace(r.WorkspaceID)
	r.Path = strings.TrimSpace(r.Path)
	switch r.Scope {
	case ScopeGlobal:
		if r.WorkspaceID != "" || r.Path != "" {
			return r, errors.New("global rules cannot have a workspace or a path")
		}
	case ScopeWorkspace:
		if r.WorkspaceID == "" {
			return r, errors.New("workspace rules require a workspaceId")
		}
		if r.Path != "" {
			return r, errors.New("workspace rules cannot have a path")
		}
	case ScopePath:
		if r.Path == "" {
			return r, errors.New("path rules require a path")
		}
		if !filepath.IsAbs(r.Path) {
			return r, fmt.Errorf("rule path %q must be an absolute path", r.Path)
		}
		if r.WorkspaceID != "" {
			return r, errors.New("path rules cannot have a workspace")
		}
		r.Path = filepath.Clean(r.Path)
	}
	seen := map[string]bool{}
	tags := []string{}
	for _, t := range r.Tags {
		t = strings.TrimSpace(t)
		if t != "" && !seen[t] {
			seen[t] = true
			tags = append(tags, t)
		}
	}
	r.Tags = tags
	return r, nil
}

// putRule upserts an already normalized rule after checking its workspace.
func putRule(tx *sql.Tx, r Rule) error {
	var ws any
	var check any
	if r.Check != nil {
		raw, err := json.Marshal(r.Check)
		if err != nil {
			return err
		}
		check = string(raw)
	}
	if r.Scope == ScopeWorkspace {
		var one int
		err := tx.QueryRow(`SELECT 1 FROM workspaces WHERE id = ?`, r.WorkspaceID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("workspace %q for rule %q does not exist", r.WorkspaceID, r.Title)
		}
		if err != nil {
			return err
		}
		ws = r.WorkspaceID
	}
	en := 0
	if r.Enabled {
		en = 1
	}
	_, err := tx.Exec(`INSERT INTO rules (id, key, scope, workspace_id, path, title, content, category, severity, priority, enabled, tags, created_at, updated_at, check_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET key=excluded.key, scope=excluded.scope, workspace_id=excluded.workspace_id,
		path=excluded.path, title=excluded.title, content=excluded.content, category=excluded.category,
		severity=excluded.severity, priority=excluded.priority, enabled=excluded.enabled, tags=excluded.tags,
		updated_at=excluded.updated_at, check_json=excluded.check_json`,
		r.ID, r.Key, r.Scope, ws, r.Path, r.Title, r.Content, r.Category, r.Severity, r.Priority, en,
		marshalList(r.Tags), fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt), check)
	return err
}

// SaveRule creates (empty ID) or updates a rule.
func (s *Store) SaveRule(r Rule) (Rule, error) {
	r, err := normalizeRule(r)
	if err != nil {
		return Rule{}, err
	}
	var out Rule
	err = s.write(func(tx *sql.Tx) error {
		t := now()
		if r.ID == "" {
			r.ID = newID()
			r.CreatedAt = t
		} else {
			var created string
			err := tx.QueryRow(`SELECT created_at FROM rules WHERE id = ?`, r.ID).Scan(&created)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("rule %q: %w", r.ID, ErrNotFound)
			}
			if err != nil {
				return err
			}
			r.CreatedAt = parseTime(created)
		}
		r.UpdatedAt = t
		if err := putRule(tx, r); err != nil {
			return err
		}
		out = r
		return nil
	})
	return out, err
}

// GetRule returns one rule by ID.
func (s *Store) GetRule(id string) (Rule, error) {
	r, err := scanRule(s.db.QueryRow(`SELECT `+ruleCols+` FROM rules WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Rule{}, fmt.Errorf("rule %q: %w", id, ErrNotFound)
	}
	return r, err
}

// DeleteRule removes a rule.
func (s *Store) DeleteRule(id string) error {
	return s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec(`DELETE FROM rules WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("rule %q: %w", id, ErrNotFound)
		}
		return nil
	})
}

// SetRuleEnabled toggles a rule.
func (s *Store) SetRuleEnabled(id string, enabled bool) error {
	return s.write(func(tx *sql.Tx) error {
		en := 0
		if enabled {
			en = 1
		}
		res, err := tx.Exec(`UPDATE rules SET enabled = ?, updated_at = ? WHERE id = ?`, en, fmtTime(now()), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("rule %q: %w", id, ErrNotFound)
		}
		return nil
	})
}

func scopeRank(scope string) int {
	switch scope {
	case ScopeGlobal:
		return 0
	case ScopeWorkspace:
		return 1
	}
	return 2
}

// ListRules returns rules matching the filter, ordered by scope, priority desc, title.
func (s *Store) ListRules(f RuleFilter) ([]Rule, error) {
	if f.Scope != "" && !validScope(f.Scope) {
		return nil, fmt.Errorf("invalid scope filter %q", f.Scope)
	}
	q := `SELECT ` + ruleCols + ` FROM rules WHERE 1=1`
	var args []any
	if f.Scope != "" {
		q += ` AND scope = ?`
		args = append(args, f.Scope)
	}
	if f.WorkspaceID != "" {
		q += ` AND workspace_id = ?`
		args = append(args, f.WorkspaceID)
	}
	if !f.IncludeDisabled {
		q += ` AND enabled = 1`
	}
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	wantPath := ""
	if p := strings.TrimSpace(f.Path); p != "" {
		wantPath = filepath.Clean(p)
	}
	needle := strings.ToLower(strings.TrimSpace(f.Query))
	out := []Rule{}
	for rows.Next() {
		r, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		if wantPath != "" && r.Path != wantPath {
			continue
		}
		if needle != "" {
			hay := strings.ToLower(r.Title + "\n" + r.Content + "\n" + strings.Join(r.Tags, "\n"))
			if !strings.Contains(hay, needle) {
				continue
			}
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if ra, rb := scopeRank(a.Scope), scopeRank(b.Scope); ra != rb {
			return ra < rb
		}
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		if ta, tb := strings.ToLower(a.Title), strings.ToLower(b.Title); ta != tb {
			return ta < tb
		}
		return a.ID < b.ID
	})
	return out, nil
}
