// Package contextchain resolves the context an agent works in from its
// location: repository → project → global. Memory, hardening rules and the
// DB/SSH resources exposed to agents all inherit along this chain.
package contextchain

import (
	"oramcp/backend/hardening"
	"oramcp/backend/memory"
	"oramcp/backend/models"
)

// Level is one layer of the chain.
type Level string

const (
	LevelRepo    Level = "repo"
	LevelProject Level = "project"
	LevelGlobal  Level = "global"
)

// Chain is the resolved context for a path. Repo and Project are nil when the
// path is not inside a repository or not inside a project; Global always exists.
type Chain struct {
	Path    string               `json:"path"`
	Repo    *memory.Project      `json:"repo,omitempty"`
	Project *hardening.Workspace `json:"project,omitempty"`
}

// Resolve builds the chain for path. A path that cannot be resolved to a
// repository (home, filesystem root, missing) yields the global context only.
// hard may be nil, in which case no project is resolved.
func Resolve(path string, hard *hardening.Store) Chain {
	c := Chain{Path: path}
	repo, err := memory.ResolveProject(path)
	if err != nil {
		return c
	}
	c.Repo = &repo
	if hard != nil {
		if ws, ok, err := hard.ProjectForPath(repo.Root); err == nil && ok {
			c.Project = &ws
		}
	}
	return c
}

// Levels lists the layers present, closest first.
func (c Chain) Levels() []Level {
	out := []Level{}
	if c.Repo != nil {
		out = append(out, LevelRepo)
	}
	if c.Project != nil {
		out = append(out, LevelProject)
	}
	return append(out, LevelGlobal)
}

// Key identifies the resource context: "project:<id>" inside a project, else
// "global". Repositories share their project's resources.
func (c Chain) Key() string {
	if c.Project != nil {
		return "project:" + c.Project.ID
	}
	return "global"
}

// VisibleConnections returns the connections an agent may use in the context
// of project (nil = global context): global ones plus those the project links.
func VisibleConnections(all []models.ConnectionProfile, project *hardening.Workspace) []models.ConnectionProfile {
	linked := idSet(project, func(w *hardening.Workspace) []string { return w.ConnectionIDs })
	out := []models.ConnectionProfile{}
	for _, c := range all {
		if c.Global || linked[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

// VisibleSSH returns the SSH hosts visible in the context of project (nil =
// global context). Callers still apply the MCP-enabled and host-key checks.
func VisibleSSH(all []models.SSHProfile, project *hardening.Workspace) []models.SSHProfile {
	linked := idSet(project, func(w *hardening.Workspace) []string { return w.SSHProfileIDs })
	out := []models.SSHProfile{}
	for _, p := range all {
		if p.Global || linked[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

func idSet(project *hardening.Workspace, ids func(*hardening.Workspace) []string) map[string]bool {
	set := map[string]bool{}
	if project != nil {
		for _, id := range ids(project) {
			set[id] = true
		}
	}
	return set
}
