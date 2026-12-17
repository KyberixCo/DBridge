// Package harness injects DBridge's master agent contract and a hardening-rules
// snapshot into the instruction files that IDE agents (GitHub Copilot in VS Code
// and JetBrains, and AGENTS.md readers) load on their own, at workspace level
// (each project root) and at repository level (each repository below a root).
package harness

import (
	"encoding/json"
	"strings"
)

// Targets selects which instruction files are managed.
type Targets struct {
	// CopilotInstructions manages .github/copilot-instructions.md (VS Code and JetBrains).
	CopilotInstructions bool `json:"copilotInstructions"`
	// AgentsMD manages AGENTS.md (Copilot, Codex, other AGENTS.md readers).
	AgentsMD bool `json:"agentsMd"`
	// RepoInstructions manages .github/instructions/dbridge-repo-*.instructions.md
	// at each project root, so repository rules apply when the master folder is open.
	RepoInstructions bool `json:"repoInstructions"`
	// Agents manages .github/agents/dbridge-<role>.agent.md role agents.
	Agents bool `json:"agents"`
	// CopilotHook manages an optional, advisory VS Code Copilot harness hook
	// (.github/hooks/dbridge-advisory.json) that calls `dbridge hook`.
	CopilotHook bool `json:"copilotHook"`
}

// RoleConfig configures one role agent.
type RoleConfig struct {
	Enabled bool `json:"enabled"`
	// Models is the ordered model list (first available wins); empty inherits
	// the model selected in the chat.
	Models []string `json:"models"`
	// Effort is the optional reasoning-effort (model dependent, e.g. low, medium, high).
	Effort string `json:"effort"`
}

// AgentRoles configures the role agents.
type AgentRoles struct {
	Orchestrator RoleConfig `json:"orchestrator"`
	Explorer     RoleConfig `json:"explorer"`
	Implementer  RoleConfig `json:"implementer"`
	Verifier     RoleConfig `json:"verifier"`
	Reviewer     RoleConfig `json:"reviewer"`
}

// Methodology selects the parts of the working method the contract requires.
type Methodology struct {
	ODD         bool `json:"odd"`         // authorize, explore, classify
	TestFirst   bool `json:"testFirst"`   // failing test before the fix when applicable
	Memory      bool `json:"memory"`      // mem_context at start, mem_save, mem_session_end
	CloseReport bool `json:"closeReport"` // report verified, failed and pending checks
}

// Settings is the harness configuration of one project.
type Settings struct {
	// Enabled means the harness is installed for the project; auto-sync only
	// touches enabled projects.
	Enabled  bool `json:"enabled"`
	AutoSync bool `json:"autoSync"`
	// EmbedMustRules embeds a snapshot of the MUST rules in the contract.
	EmbedMustRules bool `json:"embedMustRules"`
	// LocalOnly lists written files in the repository's .git/info/exclude so
	// they are not committed by accident.
	LocalOnly   bool        `json:"localOnly"`
	Targets     Targets     `json:"targets"`
	Methodology Methodology `json:"methodology"`
	Agents      AgentRoles  `json:"agents"`
	// Exemption describes the tasks that may skip the protocol.
	Exemption string `json:"exemption"`
}

// DefaultExemption is used when Settings.Exemption is empty.
const DefaultExemption = "A task that does not read or change this codebase (an isolated script, a one-off shell command, a general question) may skip the protocol."

// DefaultSettings returns the configuration a project starts with.
func DefaultSettings() Settings {
	s := Settings{
		AutoSync:       true,
		EmbedMustRules: true,
		LocalOnly:      true,
		Targets:        Targets{CopilotInstructions: true, RepoInstructions: true},
		Methodology:    Methodology{ODD: true, TestFirst: true, Memory: true, CloseReport: true},
		Agents: AgentRoles{
			Orchestrator: RoleConfig{Enabled: true}, Explorer: RoleConfig{Enabled: true},
			Implementer: RoleConfig{Enabled: true}, Verifier: RoleConfig{Enabled: true}, Reviewer: RoleConfig{Enabled: true},
		},
	}
	for _, r := range s.Agents.all() {
		r.Models = []string{}
	}
	return s
}

// SettingsStore persists raw settings values (implemented by hardening.Store).
type SettingsStore interface {
	GetSetting(key string) (string, bool, error)
	PutSetting(key, value string) error
	DeleteSetting(key string) error
}

func settingsKey(projectID string) string { return "harness:project:" + projectID }

// LoadSettings returns the project's settings, or the defaults when none are saved.
func LoadSettings(st SettingsStore, projectID string) (Settings, error) {
	raw, ok, err := st.GetSetting(settingsKey(projectID))
	if err != nil || !ok {
		return DefaultSettings(), err
	}
	s := DefaultSettings()
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return DefaultSettings(), err
	}
	return s, nil
}

// SaveSettings stores the project's settings.
func SaveSettings(st SettingsStore, projectID string, s Settings) error {
	s.Exemption = strings.TrimSpace(s.Exemption)
	for _, r := range s.Agents.all() {
		r.Models = cleanModels(r.Models)
		r.Effort = strings.ToLower(strings.TrimSpace(r.Effort))
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return st.PutSetting(settingsKey(projectID), string(data))
}

// DeleteSettings forgets the project's settings (used when a project is deleted).
func DeleteSettings(st SettingsStore, projectID string) error {
	return st.DeleteSetting(settingsKey(projectID))
}

func (a *AgentRoles) all() []*RoleConfig {
	return []*RoleConfig{&a.Orchestrator, &a.Explorer, &a.Implementer, &a.Verifier, &a.Reviewer}
}

// cleanModels trims names and drops empty and repeated entries, keeping order.
func cleanModels(models []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, m := range models {
		m = strings.TrimSpace(m)
		if m == "" || seen[m] {
			continue
		}
		seen[m] = true
		out = append(out, m)
	}
	return out
}
