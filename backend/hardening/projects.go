package hardening

import (
	"database/sql"
	"runtime"
	"strings"
)

// ProjectForPath returns the workspace (project) whose root contains path.
// When several roots match (only possible with data saved before overlapping
// roots were rejected) the deepest root wins. ok is false when no project
// contains path.
func (s *Store) ProjectForPath(path string) (ws Workspace, ok bool, err error) {
	if strings.TrimSpace(path) == "" {
		return Workspace{}, false, nil
	}
	target := canon(path)
	fold := runtime.GOOS == "windows"
	wss, err := s.ListWorkspaces()
	if err != nil {
		return Workspace{}, false, err
	}
	best := -1
	for _, w := range wss {
		for _, root := range w.Roots {
			r := canon(root)
			if within(r, target, fold) && pathDepth(r) > best {
				best, ws, ok = pathDepth(r), w, true
			}
		}
	}
	return ws, ok, nil
}

// Resource kinds that projects can link.
const (
	ResourceConnection = "connection"
	ResourceSSH        = "ssh"
)

// UnlinkResource removes a deleted DB connection or SSH profile from every
// project that links it (and clears it as default connection).
func (s *Store) UnlinkResource(kind, id string) error {
	return s.write(func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT ` + wsCols + ` FROM workspaces`)
		if err != nil {
			return err
		}
		var wss []Workspace
		for rows.Next() {
			ws, err := scanWorkspace(rows)
			if err != nil {
				rows.Close()
				return err
			}
			wss = append(wss, ws)
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, ws := range wss {
			changed := false
			switch kind {
			case ResourceConnection:
				ws.ConnectionIDs, changed = without(ws.ConnectionIDs, id)
				if ws.DefaultConnectionID == id {
					ws.DefaultConnectionID, changed = "", true
				}
			case ResourceSSH:
				ws.SSHProfileIDs, changed = without(ws.SSHProfileIDs, id)
			}
			if !changed {
				continue
			}
			if _, err := tx.Exec(`UPDATE workspaces SET connection_ids = ?, ssh_profile_ids = ?,
				default_connection_id = ?, updated_at = ? WHERE id = ?`,
				marshalList(ws.ConnectionIDs), marshalList(ws.SSHProfileIDs),
				ws.DefaultConnectionID, fmtTime(now()), ws.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func without(ids []string, id string) ([]string, bool) {
	out := make([]string, 0, len(ids))
	removed := false
	for _, v := range ids {
		if v == id {
			removed = true
			continue
		}
		out = append(out, v)
	}
	return out, removed
}
