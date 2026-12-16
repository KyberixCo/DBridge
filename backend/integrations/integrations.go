package integrations

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"oramcp/backend/models"
)

// ServerName is the key dbridge registers itself under in client configurations.
const ServerName = "dbridge"

// legacyServerNames are entries written by earlier versions; they are replaced on configure.
var legacyServerNames = []string{"dbridge-oracle"}

// Options controls how a client launches or reaches dbridge.
type Options struct {
	Executable   string // absolute path to dbridge; resolved from os.Executable when empty
	Transport    string // "stdio" (default, recommended) or "http"
	Inspect      bool   // --inspect: pinned read-only Oracle inspection, no SSH
	NoSSH        bool   // --no-ssh: hide SSH tools from this client
	Port         int    // HTTP transport port
	Token        string // HTTP bearer token
	WorkspaceDir string // for workspace-scoped targets
}

type client struct {
	id, name, description string
	format                string // "json" | "toml"
	key                   string // JSON object holding servers
	workspace             bool
	httpCapable           bool
	path                  func(opts Options) (string, error)
	detect                func(path string) bool
	entry                 func(command string, args []string) map[string]interface{}
}

func home() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}

// appConfigDir mirrors each OS' per-user application config directory.
func appConfigDir() string {
	switch runtime.GOOS {
	case "windows":
		if v := os.Getenv("APPDATA"); v != "" {
			return v
		}
		return filepath.Join(home(), "AppData", "Roaming")
	case "darwin":
		return filepath.Join(home(), "Library", "Application Support")
	default:
		if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
			return v
		}
		return filepath.Join(home(), ".config")
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func dirExists(path string) bool { return exists(filepath.Dir(path)) }

func jetBrainsInstalled() bool {
	switch runtime.GOOS {
	case "windows":
		return exists(filepath.Join(appConfigDir(), "JetBrains")) || exists(filepath.Join(os.Getenv("LOCALAPPDATA"), "JetBrains"))
	case "darwin":
		return exists(filepath.Join(appConfigDir(), "JetBrains"))
	default:
		return exists(filepath.Join(appConfigDir(), "JetBrains")) || exists(filepath.Join(home(), ".local", "share", "JetBrains"))
	}
}

func copilotJetBrainsPath() string {
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home(), "AppData", "Local")
		}
		return filepath.Join(base, "github-copilot", "intellij", "mcp.json")
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home(), ".config")
	}
	return filepath.Join(base, "github-copilot", "intellij", "mcp.json")
}

func codexConfigPath() string {
	if v := os.Getenv("CODEX_HOME"); v != "" {
		return filepath.Join(v, "config.toml")
	}
	return filepath.Join(home(), ".codex", "config.toml")
}

func stdioEntry(withType bool) func(string, []string) map[string]interface{} {
	return func(command string, args []string) map[string]interface{} {
		entry := map[string]interface{}{"command": command, "args": args}
		if withType {
			entry["type"] = "stdio"
		}
		return entry
	}
}

func fixed(path string) func(Options) (string, error) {
	return func(Options) (string, error) { return path, nil }
}

func clients() []client {
	vscodeUser := filepath.Join(appConfigDir(), "Code", "User", "mcp.json")
	insidersUser := filepath.Join(appConfigDir(), "Code - Insiders", "User", "mcp.json")
	return []client{
		{
			id: "vscode", name: "VS Code · GitHub Copilot", description: "User-level mcp.json; Copilot agent mode and other VS Code MCP clients discover it automatically.",
			format: "json", key: "servers", httpCapable: true, path: fixed(vscodeUser), detect: dirExists, entry: stdioEntry(true),
		},
		{
			id: "vscode-insiders", name: "VS Code Insiders", description: "User-level mcp.json for VS Code Insiders.",
			format: "json", key: "servers", httpCapable: true, path: fixed(insidersUser), detect: dirExists, entry: stdioEntry(true),
		},
		{
			id: "vscode-workspace", name: "VS Code workspace (.vscode/mcp.json)", description: "Project-scoped configuration shared with the repository. HTTP tokens are prompted, never written.",
			format: "json", key: "servers", workspace: true, httpCapable: true,
			path: func(o Options) (string, error) {
				if strings.TrimSpace(o.WorkspaceDir) == "" {
					return "", errors.New("select a workspace folder first")
				}
				return filepath.Join(o.WorkspaceDir, ".vscode", "mcp.json"), nil
			},
			detect: func(string) bool { return true }, entry: stdioEntry(true),
		},
		{
			id: "copilot-jetbrains", name: "IntelliJ / JetBrains · GitHub Copilot", description: "Copilot for JetBrains IDEs (agent mode) reads github-copilot/intellij/mcp.json.",
			format: "json", key: "servers", path: fixed(copilotJetBrainsPath()),
			detect: func(p string) bool { return dirExists(filepath.Dir(p)) || jetBrainsInstalled() }, entry: stdioEntry(true),
		},
		{
			id: "junie", name: "IntelliJ / JetBrains · Junie", description: "JetBrains Junie agent user-level MCP configuration (~/.junie/mcp/mcp.json).",
			format: "json", key: "mcpServers", path: fixed(filepath.Join(home(), ".junie", "mcp", "mcp.json")),
			detect: func(p string) bool { return exists(filepath.Join(home(), ".junie")) || jetBrainsInstalled() }, entry: stdioEntry(false),
		},
		{
			id: "codex", name: "OpenAI Codex (CLI · IDE extension)", description: "Codex reads [mcp_servers] from ~/.codex/config.toml; shared by the CLI and the VS Code/JetBrains extensions.",
			format: "toml", path: fixed(codexConfigPath()), detect: dirExists,
		},
		{
			id: "copilot-cli", name: "GitHub Copilot CLI", description: "~/.copilot/mcp-config.json used by the Copilot coding agent CLI.",
			format: "json", key: "mcpServers", path: fixed(filepath.Join(home(), ".copilot", "mcp-config.json")), detect: dirExists,
			entry: func(command string, args []string) map[string]interface{} {
				return map[string]interface{}{"type": "local", "command": command, "args": args, "tools": []string{"*"}}
			},
		},
		{
			id: "claude-desktop", name: "Claude Desktop", description: "claude_desktop_config.json (STDIO launch).",
			format: "json", key: "mcpServers", path: fixed(filepath.Join(appConfigDir(), "Claude", "claude_desktop_config.json")), detect: dirExists, entry: stdioEntry(false),
		},
		{
			id: "cursor", name: "Cursor", description: "~/.cursor/mcp.json",
			format: "json", key: "mcpServers", httpCapable: true, path: fixed(filepath.Join(home(), ".cursor", "mcp.json")), detect: dirExists, entry: stdioEntry(false),
		},
		{
			id: "windsurf", name: "Windsurf", description: "~/.codeium/windsurf/mcp_config.json",
			format: "json", key: "mcpServers", path: fixed(filepath.Join(home(), ".codeium", "windsurf", "mcp_config.json")), detect: dirExists, entry: stdioEntry(false),
		},
	}
}

func findClient(id string) (client, bool) {
	for _, c := range clients() {
		if c.id == id {
			return c, true
		}
	}
	return client{}, false
}

// Targets lists every supported client, whether it looks installed and whether
// dbridge is already registered in it.
func Targets(workspaceDir string) []models.MCPClientTarget {
	opts := Options{WorkspaceDir: workspaceDir}
	var out []models.MCPClientTarget
	for _, c := range clients() {
		path, err := c.path(opts)
		target := models.MCPClientTarget{ID: c.id, Name: c.name, Description: c.description, Format: c.format, Workspace: c.workspace}
		if err == nil {
			target.ConfigPath = path
			target.Detected = c.detect(path)
			target.Configured = isConfigured(c, path)
		}
		out = append(out, target)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Detected && !out[j].Detected })
	return out
}

func isConfigured(c client, path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if c.format == "toml" {
		return tomlHeader(ServerName).Match(data)
	}
	root := map[string]interface{}{}
	if json.Unmarshal(stripJSONCommentsAndTrailingCommas(data), &root) != nil {
		return false
	}
	servers, _ := root[c.key].(map[string]interface{})
	_, ok := servers[ServerName]
	return ok
}

// LaunchArgs builds the dbridge STDIO arguments for opts.
func LaunchArgs(opts Options) []string {
	args := []string{"--mcp"}
	if opts.Inspect {
		args = append(args, "--inspect")
	}
	if opts.NoSSH && !opts.Inspect {
		args = append(args, "--no-ssh")
	}
	return args
}

// ResolveExecutable returns the absolute, symlink-free path of the running binary.
func ResolveExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("could not locate dbridge executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Abs(exe)
}

// Configure registers dbridge in one client and returns a human-readable summary.
func Configure(id string, opts Options) (string, error) {
	c, ok := findClient(id)
	if !ok {
		return "", fmt.Errorf("unknown MCP client %q", id)
	}
	transport := opts.Transport
	if transport == "" || transport == "command" {
		transport = "stdio"
	}
	if transport != "stdio" && transport != "http" {
		return "", fmt.Errorf("unsupported transport %q", opts.Transport)
	}
	if transport == "http" && !c.httpCapable {
		return "", fmt.Errorf("%s is configured over STDIO only", c.name)
	}
	path, err := c.path(opts)
	if err != nil {
		return "", err
	}
	command := opts.Executable
	if command == "" && transport == "stdio" {
		if command, err = ResolveExecutable(); err != nil {
			return "", err
		}
	}
	args := LaunchArgs(opts)

	if c.format == "toml" {
		if err := writeCodexConfig(path, command, args); err != nil {
			return "", err
		}
		return fmt.Sprintf("%s configured (STDIO) at %s", c.name, path), nil
	}

	secret := transport == "http" && !c.workspace
	err = safeMergeJSONFile(path, func(root map[string]interface{}) error {
		servers, _ := root[c.key].(map[string]interface{})
		if servers == nil {
			// VS Code also accepts "mcpServers" from older extensions; reuse it if that is what exists.
			if alt, ok := root["mcpServers"].(map[string]interface{}); ok && c.key == "servers" {
				servers, c.key = alt, "mcpServers"
			} else {
				servers = map[string]interface{}{}
			}
		}
		for _, legacy := range legacyServerNames {
			delete(servers, legacy)
		}
		if transport == "http" {
			if opts.Port <= 0 || opts.Token == "" {
				return errors.New("HTTP transport needs the server port and bearer token")
			}
			url := fmt.Sprintf("http://127.0.0.1:%d/mcp", opts.Port)
			header := "Bearer " + opts.Token
			if c.workspace {
				// Never commit the token to a repository: VS Code prompts and stores it securely.
				header = "Bearer ${input:dbridge-token}"
				inputs, _ := root["inputs"].([]interface{})
				filtered := inputs[:0]
				for _, in := range inputs {
					if m, ok := in.(map[string]interface{}); !ok || m["id"] != "dbridge-token" {
						filtered = append(filtered, in)
					}
				}
				root["inputs"] = append(filtered, map[string]interface{}{
					"type": "promptString", "id": "dbridge-token", "description": "DBridge MCP bearer token", "password": true,
				})
			}
			entry := map[string]interface{}{"url": url, "headers": map[string]interface{}{"Authorization": header}}
			if c.key == "servers" {
				entry["type"] = "http"
			}
			servers[ServerName] = entry
		} else {
			servers[ServerName] = c.entry(command, args)
		}
		root[c.key] = servers
		return nil
	}, secret)
	if err != nil {
		return "", err
	}
	mode := "STDIO"
	if transport == "http" {
		mode = "HTTP + bearer token"
	}
	if opts.Inspect {
		mode += ", inspection"
	}
	return fmt.Sprintf("%s configured (%s) at %s", c.name, mode, path), nil
}

var reTrailingCommas = regexp.MustCompile(`,\s*([}\]])`)

// stripJSONCommentsAndTrailingCommas strips single/multiline comments and trailing commas from JSONC.
func stripJSONCommentsAndTrailingCommas(src []byte) []byte {
	var dst []byte
	inString := false
	escaped := false
	n := len(src)

	for i := 0; i < n; i++ {
		b := src[i]

		if inString {
			dst = append(dst, b)
			if escaped {
				escaped = false
			} else if b == '\\' {
				escaped = true
			} else if b == '"' {
				inString = false
			}
			continue
		}

		if b == '"' {
			inString = true
			dst = append(dst, b)
			continue
		}

		if b == '/' && i+1 < n && src[i+1] == '/' {
			for i < n && src[i] != '\n' && src[i] != '\r' {
				i++
			}
			if i < n {
				dst = append(dst, src[i])
			}
			continue
		}

		if b == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++
			continue
		}

		dst = append(dst, b)
	}

	return reTrailingCommas.ReplaceAll(dst, []byte("$1"))
}

// backupOnce keeps the user's original file the first time dbridge edits it.
func backupOnce(path string, data []byte, mode os.FileMode) {
	backup := path + ".dbridge.bak"
	if exists(backup) {
		return
	}
	_ = os.WriteFile(backup, data, mode.Perm()&0600|0600)
}

// writeAtomic replaces path via a temporary file so a crash never leaves a truncated config.
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_ = tmp.Chmod(mode)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func prepareFile(path string) ([]byte, os.FileMode, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, 0, fmt.Errorf("error creating directory %s: %w", filepath.Dir(path), err)
	}
	mode := os.FileMode(0644)
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, 0, err
	}
	if info, statErr := os.Stat(path); statErr == nil {
		mode = info.Mode().Perm()
	}
	if len(data) > 0 {
		backupOnce(path, data, mode)
	}
	return data, mode, nil
}

// safeMergeJSONFile reads, mutates and atomically rewrites a JSON(C) config without
// discarding other servers. Unparseable files are left untouched.
func safeMergeJSONFile(filePath string, mutator func(root map[string]interface{}) error, containsSecret bool) error {
	data, mode, err := prepareFile(filePath)
	if err != nil {
		return err
	}
	root := make(map[string]interface{})
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := json.Unmarshal(stripJSONCommentsAndTrailingCommas(data), &root); err != nil {
			return fmt.Errorf("the file %s contains invalid JSON or syntax error; operation aborted to protect your existing configuration: %w", filePath, err)
		}
	}
	if err := mutator(root); err != nil {
		return err
	}
	newData, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("error formatting JSON: %w", err)
	}
	if containsSecret {
		mode = 0600
	}
	if err := writeAtomic(filePath, append(newData, '\n'), mode); err != nil {
		return fmt.Errorf("error writing to %s: %w", filePath, err)
	}
	return nil
}

func tomlHeader(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^\s*\[\s*mcp_servers\s*\.\s*("` + regexp.QuoteMeta(name) + `"|` + regexp.QuoteMeta(name) + `)\s*(\]|\.)`)
}

var tomlAnyHeader = regexp.MustCompile(`^\s*\[\[?[^\]]+\]\]?\s*(#.*)?$`)

func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u%04X", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// upsertTOMLServer removes any existing [mcp_servers.<name>] table (and its
// sub-tables) and appends a fresh one, leaving the rest of the file byte-for-byte.
func upsertTOMLServer(content, name, command string, args []string) string {
	own := map[string]bool{name: true}
	for _, legacy := range legacyServerNames {
		own[legacy] = true
	}
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var kept []string
	skipping := false
	for _, line := range lines {
		if tomlAnyHeader.MatchString(line) {
			skipping = false
			for n := range own {
				if tomlHeader(n).MatchString(line) {
					skipping = true
				}
			}
		}
		if !skipping {
			kept = append(kept, line)
		}
	}
	out := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = tomlString(a)
	}
	section := fmt.Sprintf("[mcp_servers.%s]\n# Managed by Kyberix DBridge (%s)\ncommand = %s\nargs = [%s]\nstartup_timeout_sec = 20\ntool_timeout_sec = 120\n",
		name, time.Now().Format("2006-01-02"), tomlString(command), strings.Join(quoted, ", "))
	if out == "" {
		return section
	}
	return out + "\n\n" + section
}

func writeCodexConfig(path, command string, args []string) error {
	data, mode, err := prepareFile(path)
	if err != nil {
		return err
	}
	return writeAtomic(path, []byte(upsertTOMLServer(string(data), ServerName, command, args)), mode)
}
