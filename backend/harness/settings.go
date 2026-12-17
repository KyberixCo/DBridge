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
	// Exemption describes the tasks that may skip the protocol.
	Exemption string `json:"exemption"`
}

// DefaultExemption is used when Settings.Exemption is empty.
const DefaultExemption = "A task that does not read or change this codebase (an isolated script, a one-off shell command, a general question) may skip the protocol."

// DefaultSettings returns the configuration a project starts with.
func DefaultSettings() Settings {
	return Settings{
		AutoSync:       true,
		EmbedMustRules: true,
		LocalOnly:      true,
		Targets:        Targets{CopilotInstructions: true, RepoInstructions: true},
		Methodology:    Methodology{ODD: true, TestFirst: true, Memory: true, CloseReport: true},
	}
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
