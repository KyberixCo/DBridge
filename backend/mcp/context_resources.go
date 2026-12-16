package mcp

import (
	"errors"
	"fmt"

	"oramcp/backend/contextchain"
	"oramcp/backend/models"
)

// chainFor resolves the context of a call from its project_path argument (or
// the server working directory). An unresolvable path yields the global
// context, never an error: an agent can only ever see less, not more.
func (s *MCPServer) chainFor(args map[string]interface{}) contextchain.Chain {
	path, err := s.workingPath(args)
	if err != nil {
		return contextchain.Chain{}
	}
	_, hard := s.knowledge()
	return contextchain.Resolve(path, hard)
}

func chainLabel(chain contextchain.Chain) string {
	if chain.Project != nil {
		return fmt.Sprintf("project %q", chain.Project.Name)
	}
	return "global"
}

func chainSummary(chain contextchain.Chain) map[string]interface{} {
	out := map[string]interface{}{"key": chain.Key()}
	if chain.Project != nil {
		out["project"] = chain.Project.Name
	}
	return out
}

// visibleConnections lists the saved connections (without secrets) an agent in
// chain's context may use: global ones plus those linked to its project.
func (s *MCPServer) visibleConnections(chain contextchain.Chain) []models.ConnectionProfile {
	if s.configMgr == nil {
		return nil
	}
	return contextchain.VisibleConnections(s.configMgr.GetConnections(), chain.Project)
}

func (s *MCPServer) setConnectionOverride(chain contextchain.Chain, id string) {
	s.ctxMu.Lock()
	defer s.ctxMu.Unlock()
	if s.connOverride == nil {
		s.connOverride = map[string]string{}
	}
	s.connOverride[chain.Key()] = id
}

func (s *MCPServer) connectionOverride(chain contextchain.Chain) string {
	s.ctxMu.Lock()
	defer s.ctxMu.Unlock()
	return s.connOverride[chain.Key()]
}

// selectedConnectionID picks the connection id for a context among the visible
// ones: session switch, then the project default, then the saved active
// connection. It returns "" when none of them is visible.
func (s *MCPServer) selectedConnectionID(chain contextchain.Chain, visible []models.ConnectionProfile) string {
	isVisible := func(id string) bool {
		if id == "" {
			return false
		}
		for _, c := range visible {
			if c.ID == id {
				return true
			}
		}
		return false
	}
	if id := s.connectionOverride(chain); isVisible(id) {
		return id
	}
	if chain.Project != nil && isVisible(chain.Project.DefaultConnectionID) {
		return chain.Project.DefaultConnectionID
	}
	all := s.configMgr.GetConnections()
	active := s.configMgr.GetConfig().ActiveConnectionID
	found := false
	for _, c := range all {
		if c.ID == active {
			found = true
		}
	}
	if !found && len(all) > 0 {
		active = all[0].ID // same fallback as the saved active connection
	}
	if isVisible(active) {
		return active
	}
	return ""
}

// connectionFor returns the connection (with its secret) an agent may use in
// chain's context. It never falls back to a connection that is not visible
// there. Inspection mode keeps its pinned profile.
func (s *MCPServer) connectionFor(chain contextchain.Chain) (*models.ConnectionProfile, error) {
	if s.inspectionProfile != nil {
		profile := *s.inspectionProfile
		return &profile, nil
	}
	if s.configMgr == nil || len(s.configMgr.GetConnections()) == 0 {
		return nil, errors.New("No active Oracle connection configured in OraMCP.")
	}
	id := s.selectedConnectionID(chain, s.visibleConnections(chain))
	if id == "" {
		return nil, fmt.Errorf("No Oracle connection is available in the %s context. Link a connection to the project or mark one as global in DBridge.", chainLabel(chain))
	}
	profile := s.configMgr.GetConnectionWithSecret(id)
	if profile == nil {
		return nil, fmt.Errorf("No Oracle connection is available in the %s context. Link a connection to the project or mark one as global in DBridge.", chainLabel(chain))
	}
	return profile, nil
}
