package hardening

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Workspace is a named group of root folders.
type Workspace struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Roots       []string `json:"roots"`
	// ConnectionIDs and SSHProfileIDs link DB connections and SSH hosts to the
	// project (references; a resource can be linked to several projects).
	ConnectionIDs []string `json:"connectionIds"`
	SSHProfileIDs []string `json:"sshProfileIds"`
	// DefaultConnectionID is the DB connection agents use inside this project
	// unless they switch explicitly.
	DefaultConnectionID string    `json:"defaultConnectionId"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type scanner interface{ Scan(dest ...any) error }

const wsCols = `id, name, description, roots, connection_ids, ssh_profile_ids, default_connection_id, created_at, updated_at`

func scanWorkspace(sc scanner) (Workspace, error) {
	var ws Workspace
	var roots, conns, sshs, c, u string
	if err := sc.Scan(&ws.ID, &ws.Name, &ws.Description, &roots, &conns, &sshs, &ws.DefaultConnectionID, &c, &u); err != nil {
		return Workspace{}, err
	}
	ws.Roots = unmarshalList(roots)
	ws.ConnectionIDs = unmarshalList(conns)
	ws.SSHProfileIDs = unmarshalList(sshs)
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
	ws.ConnectionIDs = cleanIDs(ws.ConnectionIDs)
	ws.SSHProfileIDs = cleanIDs(ws.SSHProfileIDs)
	ws.DefaultConnectionID = strings.TrimSpace(ws.DefaultConnectionID)
	return ws, nil
}

// cleanIDs trims, drops empty entries and removes duplicates keeping order.
func cleanIDs(ids []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// checkRootOverlap rejects a workspace whose roots equal, contain or lie inside
// a root of another workspace: a repository must resolve to one project.
func checkRootOverlap(tx *sql.Tx, ws Workspace) error {
	rows, err := tx.Query(`SELECT id, name, roots FROM workspaces WHERE id <> ?`, ws.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	fold := runtime.GOOS == "windows"
	for rows.Next() {
		var id, name, roots string
		if err := rows.Scan(&id, &name, &roots); err != nil {
			return err
		}
		for _, other := range unmarshalList(roots) {
			o := canon(other)
			for _, mine := range ws.Roots {
				m := canon(mine)
				if within(o, m, fold) || within(m, o, fold) {
					return fmt.Errorf("root %q overlaps root %q of project %q: a folder can belong to only one project", mine, other, name)
				}
			}
		}
	}
	return rows.Err()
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
	if err := checkRootOverlap(tx, ws); err != nil {
		return err
	}
	return putWorkspaceUnchecked(tx, ws)
}

// putWorkspaceUnchecked writes the row without the name and overlap checks.
func putWorkspaceUnchecked(tx *sql.Tx, ws Workspace) error {
	_, err := tx.Exec(`INSERT INTO workspaces (id, name, name_lower, description, roots,
		connection_ids, ssh_profile_ids, default_connection_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, name_lower=excluded.name_lower,
		description=excluded.description, roots=excluded.roots,
		connection_ids=excluded.connection_ids, ssh_profile_ids=excluded.ssh_profile_ids,
		default_connection_id=excluded.default_connection_id, updated_at=excluded.updated_at`,
		ws.ID, ws.Name, strings.ToLower(ws.Name), ws.Description, marshalList(ws.Roots),
		marshalList(ws.ConnectionIDs), marshalList(ws.SSHProfileIDs), ws.DefaultConnectionID,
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
