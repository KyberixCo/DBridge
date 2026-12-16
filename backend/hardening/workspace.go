package hardening

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Workspace is a named group of root folders.
type Workspace struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Roots       []string  `json:"roots"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type scanner interface{ Scan(dest ...any) error }

const wsCols = `id, name, description, roots, created_at, updated_at`

func scanWorkspace(sc scanner) (Workspace, error) {
	var ws Workspace
	var roots, c, u string
	if err := sc.Scan(&ws.ID, &ws.Name, &ws.Description, &roots, &c, &u); err != nil {
		return Workspace{}, err
	}
	ws.Roots = unmarshalList(roots)
	ws.CreatedAt, ws.UpdatedAt = parseTime(c), parseTime(u)
	return ws, nil
}

// normalizeWorkspace validates and cleans a workspace (without touching ID/timestamps).
func normalizeWorkspace(ws Workspace) (Workspace, error) {
	ws.Name = strings.TrimSpace(ws.Name)
	ws.Description = strings.TrimSpace(ws.Description)
	if ws.Name == "" {
		return ws, errors.New("workspace name is required")
	}
	seen := map[string]bool{}
	roots := []string{}
	for _, r := range ws.Roots {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if !filepath.IsAbs(r) {
			return ws, fmt.Errorf("workspace root %q must be an absolute path", r)
		}
		r = filepath.Clean(r)
		if !seen[r] {
			seen[r] = true
			roots = append(roots, r)
		}
	}
	if len(roots) == 0 {
		return ws, errors.New("workspace needs at least one root folder")
	}
	ws.Roots = roots
	return ws, nil
}

// ListWorkspaces returns all workspaces ordered by name.
func (s *Store) ListWorkspaces() ([]Workspace, error) {
	rows, err := s.db.Query(`SELECT ` + wsCols + ` FROM workspaces ORDER BY name_lower`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Workspace{}
	for rows.Next() {
		ws, err := scanWorkspace(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ws)
	}
	return out, rows.Err()
}

// GetWorkspace returns one workspace by ID.
func (s *Store) GetWorkspace(id string) (Workspace, error) {
	ws, err := scanWorkspace(s.db.QueryRow(`SELECT `+wsCols+` FROM workspaces WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Workspace{}, fmt.Errorf("workspace %q: %w", id, ErrNotFound)
	}
	return ws, err
}

// SaveWorkspace creates (empty ID) or updates a workspace.
func (s *Store) SaveWorkspace(ws Workspace) (Workspace, error) {
	ws, err := normalizeWorkspace(ws)
	if err != nil {
		return Workspace{}, err
	}
	var out Workspace
	err = s.write(func(tx *sql.Tx) error {
		t := now()
		if ws.ID == "" {
			ws.ID = newID()
			ws.CreatedAt = t
		} else {
			var created string
			err := tx.QueryRow(`SELECT created_at FROM workspaces WHERE id = ?`, ws.ID).Scan(&created)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("workspace %q: %w", ws.ID, ErrNotFound)
			}
			if err != nil {
				return err
			}
			ws.CreatedAt = parseTime(created)
		}
		ws.UpdatedAt = t
		if err := putWorkspace(tx, ws); err != nil {
			return err
		}
		out = ws
		return nil
	})
	return out, err
}

// putWorkspace upserts an already normalized workspace.
func putWorkspace(tx *sql.Tx, ws Workspace) error {
	var other string
	err := tx.QueryRow(`SELECT id FROM workspaces WHERE name_lower = ? AND id <> ?`,
		strings.ToLower(ws.Name), ws.ID).Scan(&other)
	if err == nil {
		return fmt.Errorf("workspace name %q already exists", ws.Name)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = tx.Exec(`INSERT INTO workspaces (id, name, name_lower, description, roots, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, name_lower=excluded.name_lower,
		description=excluded.description, roots=excluded.roots, updated_at=excluded.updated_at`,
		ws.ID, ws.Name, strings.ToLower(ws.Name), ws.Description, marshalList(ws.Roots),
		fmtTime(ws.CreatedAt), fmtTime(ws.UpdatedAt))
	return err
}

// DeleteWorkspace removes a workspace and, by cascade, its rules.
func (s *Store) DeleteWorkspace(id string) error {
	return s.write(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM rules WHERE workspace_id = ?`, id); err != nil {
			return err
		}
		res, err := tx.Exec(`DELETE FROM workspaces WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("workspace %q: %w", id, ErrNotFound)
		}
		return nil
	})
}
