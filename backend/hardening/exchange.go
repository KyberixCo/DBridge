package hardening

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// ImportResult reports how many items an import wrote. Path is filled by callers.
type ImportResult struct {
	Workspaces int    `json:"workspaces"`
	Rules      int    `json:"rules"`
	Path       string `json:"path"`
}

type exportDoc struct {
	Version    int         `json:"version"`
	ExportedAt time.Time   `json:"exportedAt"`
	Workspaces []Workspace `json:"workspaces"`
	Rules      []Rule      `json:"rules"`
}

// ExportJSON serializes all workspaces and rules (including disabled ones).
func (s *Store) ExportJSON() ([]byte, error) {
	wss, err := s.ListWorkspaces()
	if err != nil {
		return nil, err
	}
	rules, err := s.ListRules(RuleFilter{IncludeDisabled: true})
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(exportDoc{Version: 1, ExportedAt: now(), Workspaces: wss, Rules: rules}, "", "  ")
}

// ImportJSON imports an export document in one transaction. With replace the
// existing data is deleted first; otherwise items are upserted by ID. Any
// invalid item aborts the whole import.
func (s *Store) ImportJSON(data []byte, replace bool) (ImportResult, error) {
	var doc exportDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return ImportResult{}, fmt.Errorf("invalid import JSON: %w", err)
	}
	if doc.Version != 1 {
		return ImportResult{}, fmt.Errorf("unsupported import version %d (expected 1)", doc.Version)
	}
	var res ImportResult
	err := s.write(func(tx *sql.Tx) error {
		if replace {
			if _, err := tx.Exec(`DELETE FROM rules`); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM workspaces`); err != nil {
				return err
			}
		}
		t := now()
		for i, ws := range doc.Workspaces {
			if ws.ID != "" && !validWorkspaceID(ws.ID) {
				return fmt.Errorf("workspace #%d: invalid workspace id %q (letters, digits, '-' and '_' only)", i+1, ws.ID)
			}
			n, err := normalizeWorkspace(ws)
			if err != nil {
				return fmt.Errorf("workspace #%d: %w", i+1, err)
			}
			n.ID, n.CreatedAt, n.UpdatedAt = stamp(ws.ID, ws.CreatedAt, ws.UpdatedAt, t)
			if err := putWorkspace(tx, n); err != nil {
				return fmt.Errorf("workspace #%d: %w", i+1, err)
			}
			res.Workspaces++
		}
		for i, r := range doc.Rules {
			n, err := normalizeRule(r)
			if err != nil {
				return fmt.Errorf("rule #%d: %w", i+1, err)
			}
			n.Enabled = r.Enabled
			n.Priority = r.Priority
			n.ID, n.CreatedAt, n.UpdatedAt = stamp(r.ID, r.CreatedAt, r.UpdatedAt, t)
			if err := putRule(tx, n); err != nil {
				return fmt.Errorf("rule #%d: %w", i+1, err)
			}
			res.Rules++
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

// stamp fills a missing ID and timestamps.
func stamp(id string, created, updated, t time.Time) (string, time.Time, time.Time) {
	if id == "" {
		id = newID()
	}
	if created.IsZero() {
		created = t
	}
	if updated.IsZero() {
		updated = t
	}
	return id, created.UTC(), updated.UTC()
}

// validWorkspaceID reports whether id is safe to use as a project key (it
// names the project's memory database file).
func validWorkspaceID(id string) bool {
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return id != ""
}
