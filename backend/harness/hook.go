package harness

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	KindHook     = "copilot-hook"
	hookFileName = "dbridge-advisory.json"
)

type hookEntry struct {
	Type       string `json:"type"`
	Command    string `json:"command"`
	TimeoutSec int    `json:"timeoutSec,omitempty"`
}

type copilotHookConfig struct {
	Version int `json:"version"`
	Hooks   struct {
		SessionStart []hookEntry `json:"sessionStart"`
	} `json:"hooks"`
}

func hookPath(dir string) string {
	return filepath.Join(dir, ".github", "hooks", hookFileName)
}

// quoteCommand quotes an executable path for both POSIX shells and PowerShell,
// the shells Copilot hooks use to run the command string.
func quoteCommand(executable string) string {
	quoted := strings.ReplaceAll(executable, "'", "''")
	if runtime.GOOS != "windows" {
		quoted = strings.ReplaceAll(executable, "'", "'\"'\"'")
	}
	return "'" + quoted + "'"
}

// hookContent renders the advisory Copilot harness hook configuration.
func hookContent(executable string) string {
	var cfg copilotHookConfig
	cfg.Version = 1
	cfg.Hooks.SessionStart = []hookEntry{{
		Type: "command", Command: quoteCommand(executable) + " hook", TimeoutSec: 10,
	}}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return ""
	}
	return string(data) + "\n"
}

// hookOwned reports whether content is a DBridge-shaped advisory hook, so an
// outdated copy can be upgraded while any other file is left untouched.
func hookOwned(content string) bool {
	dec := json.NewDecoder(strings.NewReader(content))
	dec.DisallowUnknownFields()
	var cfg copilotHookConfig
	if err := dec.Decode(&cfg); err != nil {
		return false
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return false
	}
	if cfg.Version != 1 || len(cfg.Hooks.SessionStart) != 1 {
		return false
	}
	e := cfg.Hooks.SessionStart[0]
	// Only the exact generated shape (`'<path>' hook`, timeout 10) is owned;
	// a loosely similar user hook stays classified as modified.
	return e.Type == "command" && e.TimeoutSec == 10 &&
		strings.HasPrefix(e.Command, "'") && strings.HasSuffix(e.Command, "' hook")
}

func executablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(exe) || strings.ContainsAny(exe, "\x00\r\n") {
		return "", errors.New("invalid DBridge executable path")
	}
	return exe, nil
}
