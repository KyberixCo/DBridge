package sshbridge

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"oramcp/backend/models"
)

// MaxCommandLength bounds a single command sent by an agent.
const MaxCommandLength = 8 * 1024

// NormalizePolicy fills missing fields with safe defaults and clamps limits.
func NormalizePolicy(p models.SSHPolicy) models.SSHPolicy {
	def := models.DefaultSSHPolicy()
	switch p.Mode {
	case models.SSHModeReadOnly, models.SSHModeAllowlist, models.SSHModeFull:
	default:
		p.Mode = def.Mode
	}
	if p.AllowedCommands == nil {
		p.AllowedCommands = []string{}
	}
	if p.DeniedPatterns == nil {
		p.DeniedPatterns = def.DeniedPatterns
	}
	p.TimeoutSeconds = clamp(p.TimeoutSeconds, def.TimeoutSeconds, 1, 600)
	p.MaxOutputKB = clamp(p.MaxOutputKB, def.MaxOutputKB, 1, 4096)
	p.MaxCommandsPerMinute = clamp(p.MaxCommandsPerMinute, def.MaxCommandsPerMinute, 1, 600)
	p.MaxTransferMB = clamp(p.MaxTransferMB, def.MaxTransferMB, 1, 2048)
	p.TransferTimeoutSeconds = clamp(p.TransferTimeoutSeconds, def.TransferTimeoutSeconds, 10, 3600)
	roots := make([]string, 0, len(p.RemoteRoots))
	for _, root := range p.RemoteRoots {
		root = strings.TrimSpace(root)
		if root != "" && strings.HasPrefix(root, "/") {
			root = path.Clean(root)
		}
		roots = append(roots, root) // invalid entries are kept so ValidatePolicy can reject them
	}
	p.RemoteRoots = roots
	return p
}

func clamp(v, def, lo, hi int) int {
	if v <= 0 {
		v = def
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ValidatePolicy rejects policies whose rules cannot be evaluated, so they fail at save time.
func ValidatePolicy(p models.SSHPolicy) error {
	for _, root := range p.RemoteRoots {
		root = strings.TrimSpace(root)
		if root == "" {
			return fmt.Errorf("remote root must not be empty")
		}
		if !strings.HasPrefix(root, "/") || strings.ContainsAny(root, "\x00\r\n") {
			return fmt.Errorf("remote root %q must be an absolute path", root)
		}
	}
	for _, pattern := range p.DeniedPatterns {
		if _, err := regexp.Compile("(?i)" + pattern); err != nil {
			return fmt.Errorf("invalid denied pattern %q: %v", pattern, err)
		}
	}
	for _, entry := range p.AllowedCommands {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		if _, err := tokenize(entry); err != nil {
			return fmt.Errorf("invalid allowed command %q: %v", entry, err)
		}
	}
	return nil
}

// ValidateCommand decides whether an agent may run command under policy.
// It returns the reason in both cases so the decision can be audited.
func ValidateCommand(command string, policy models.SSHPolicy) (bool, string) {
	policy = NormalizePolicy(policy)
	if strings.TrimSpace(command) == "" {
		return false, "empty command"
	}
	if len(command) > MaxCommandLength {
		return false, fmt.Sprintf("command exceeds %d bytes", MaxCommandLength)
	}
	if !utf8.ValidString(command) || strings.ContainsRune(command, 0) {
		return false, "command contains invalid characters"
	}
	for _, pattern := range policy.DeniedPatterns {
		re, err := regexp.Compile("(?i)" + pattern)
		if err != nil {
			return false, "policy has an invalid denied pattern; refusing all commands"
		}
		if re.MatchString(command) {
			return false, fmt.Sprintf("command matches denied pattern %q", pattern)
		}
	}
	if policy.Mode == models.SSHModeFull {
		return true, "allowed by full-access policy (deny patterns checked)"
	}

	tokens, err := tokenize(command)
	if err != nil {
		return false, err.Error()
	}
	if len(tokens) == 0 {
		return false, "empty command"
	}
	for _, token := range tokens[1:] {
		if IsSensitivePath(token) {
			return false, fmt.Sprintf("argument %q refers to a credential or secret file", token)
		}
	}

	if policy.Mode == models.SSHModeAllowlist {
		for _, entry := range policy.AllowedCommands {
			prefix, err := tokenize(entry)
			if err != nil || len(prefix) == 0 || len(prefix) > len(tokens) {
				continue
			}
			match := true
			for i := range prefix {
				if prefix[i] != tokens[i] {
					match = false
					break
				}
			}
			if match {
				return true, fmt.Sprintf("allowed by operator allowlist entry %q", entry)
			}
		}
		return false, "command is not in this host's allowlist"
	}

	return validateReadOnly(tokens)
}

// tokenize splits a command into words using POSIX quoting, and rejects any
// syntax a remote shell could use to chain, substitute, redirect or expand.
func tokenize(command string) ([]string, error) {
	if strings.ContainsAny(command, "$`\\\r\n\x00") {
		return nil, fmt.Errorf("shell expansion, escapes and line breaks are not allowed in this mode")
	}
	var tokens []string
	var current strings.Builder
	inWord := false
	var quote rune
	for _, r := range command {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
			current.WriteRune(r)
		case r == '\'' || r == '"':
			quote = r
			inWord = true
		case r == ' ' || r == '\t':
			if inWord {
				tokens = append(tokens, current.String())
				current.Reset()
				inWord = false
			}
		case strings.ContainsRune(";|&<>()#", r):
			return nil, fmt.Errorf("shell operator %q is not allowed in this mode (use full mode for pipelines)", r)
		default:
			current.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote")
	}
	if inWord {
		tokens = append(tokens, current.String())
	}
	return tokens, nil
}

var sensitivePath = regexp.MustCompile(`(?i)(^|/)(shadow|gshadow|sudoers|master\.passwd)(-|\.|$)|/etc/sudoers\.d|/\.ssh(/|$)|(^|/)id_(rsa|dsa|ecdsa|ed25519)|\.(pem|key|ppk|p12|pfx|jks|keystore|kdbx)$|(^|/)\.env(\.|$)|/proc/[^/]+/environ|(^|/)\.(aws|kube|docker|gnupg|azure|config/gcloud)(/|$)|(^|/)\.(netrc|pgpass|git-credentials|my\.cnf|npmrc|pypirc)$|/etc/ssl/private|/etc/ssh/ssh_host_`)

// IsSensitivePath reports whether a path argument looks like a credential store.
func IsSensitivePath(path string) bool {
	return sensitivePath.MatchString(path)
}

type readOnlyRule struct {
	subcommands []string // first non-flag argument must be one of these, when set
	deniedShort string   // single-letter flags that are forbidden, also when combined (-fn)
	deniedLong  []string // long flags or words that are forbidden (prefix match)
	deniedArgs  []string // exact arguments that are forbidden (case-insensitive)
	requireArg  string   // an argument that must be present (e.g. top -b)

	noPositional     bool   // only flags are accepted (hostname NAME would rename the host)
	positionalPrefix string // positional arguments must start with this (date +FORMAT)
}

var readOnlyCommands = map[string]readOnlyRule{
	"ls": {}, "cat": {}, "head": {}, "wc": {}, "stat": {}, "file": {}, "du": {}, "df": {},
	"free": {}, "uptime": {}, "uname": {}, "whoami": {}, "id": {},
	"hostname": {deniedShort: "bF", deniedLong: []string{"--file", "--boot"}, noPositional: true},
	"date":     {deniedShort: "s", deniedLong: []string{"--set"}, positionalPrefix: "+"}, "pwd": {}, "ps": {}, "pgrep": {},
	"lsblk": {}, "lscpu": {}, "lsof": {}, "ss": {}, "netstat": {}, "nproc": {}, "w": {}, "who": {},
	"last": {}, "vmstat": {}, "iostat": {}, "mpstat": {}, "tree": {}, "readlink": {}, "realpath": {},
	"basename": {}, "dirname": {}, "which": {}, "echo": {}, "md5sum": {}, "sha1sum": {}, "sha256sum": {},
	"diff": {}, "cmp": {}, "zcat": {}, "cut": {}, "test": {}, "grep": {}, "egrep": {}, "fgrep": {}, "zgrep": {},
	"tail":        {deniedShort: "fF", deniedLong: []string{"--follow", "--retry"}},
	"sort":        {deniedShort: "o", deniedLong: []string{"--output", "--compress-program"}},
	"top":         {requireArg: "-b"},
	"dmesg":       {deniedShort: "cCwWDEn", deniedLong: []string{"--clear", "--read-clear", "--follow", "--console"}},
	"find":        {deniedLong: []string{"-exec", "-execdir", "-ok", "-okdir", "-delete", "-fprint", "-fprint0", "-fprintf", "-fls"}},
	"ip":          {deniedArgs: []string{"add", "del", "delete", "set", "flush", "change", "replace", "append", "exec", "netns", "save", "restore"}, deniedLong: []string{"-b", "-batch", "-force"}},
	"getent":      {deniedArgs: []string{"shadow", "gshadow"}},
	"journalctl":  {deniedShort: "f", deniedLong: []string{"--follow", "--vacuum", "--rotate", "--flush", "--sync", "--relinquish-var", "--smart-relinquish-var", "--setup-keys", "--update-catalog", "--output-fields"}},
	"systemctl":   {subcommands: []string{"status", "is-active", "is-enabled", "is-failed", "list-units", "list-unit-files", "list-timers", "list-sockets", "show", "cat", "--version"}},
	"timedatectl": {subcommands: []string{"status", "show", "list-timezones"}},
	"hostnamectl": {subcommands: []string{"status"}},
	"docker":      {subcommands: []string{"ps", "logs", "inspect", "images", "stats", "version", "info", "top", "port"}, deniedShort: "f", deniedLong: []string{"--follow"}},
	"kubectl":     {subcommands: []string{"get", "describe", "logs", "top", "version", "cluster-info", "api-resources", "events"}, deniedShort: "fw", deniedLong: []string{"--follow", "--watch"}, deniedArgs: []string{"secret", "secrets", "secrets/", "--raw"}},
	"crontab":     {subcommands: []string{"-l"}},
	"dpkg":        {subcommands: []string{"-l", "-L", "-s", "--list", "--listfiles", "--status"}},
	"rpm":         {subcommands: []string{"-q", "-qa", "-qi", "-ql", "-qf"}},
	"apt":         {subcommands: []string{"list", "show", "policy"}},
	"nginx":       {subcommands: []string{"-t", "-T", "-v", "-V"}},
}

func validateReadOnly(tokens []string) (bool, string) {
	name := tokens[0]
	if strings.Contains(name, "/") {
		return false, "commands must be invoked by name, not by path, in read-only mode"
	}
	rule, ok := readOnlyCommands[name]
	if !ok {
		return false, fmt.Sprintf("%q is not in the read-only command set (switch the host to allowlist or full mode)", name)
	}
	args := tokens[1:]
	if rule.subcommands != nil {
		sub := ""
		for _, arg := range args {
			if !strings.HasPrefix(arg, "-") || contains(rule.subcommands, arg) {
				sub = arg
				break
			}
		}
		if !contains(rule.subcommands, sub) {
			return false, fmt.Sprintf("%s only allows: %s", name, strings.Join(rule.subcommands, ", "))
		}
	}
	if rule.requireArg != "" && !contains(args, rule.requireArg) {
		return false, fmt.Sprintf("%s requires %s in read-only mode", name, rule.requireArg)
	}
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			if rule.noPositional {
				return false, fmt.Sprintf("%s only accepts flags in read-only mode", name)
			}
			if rule.positionalPrefix != "" && !strings.HasPrefix(arg, rule.positionalPrefix) {
				return false, fmt.Sprintf("%s arguments must start with %q in read-only mode", name, rule.positionalPrefix)
			}
		}
		lower := strings.ToLower(arg)
		for _, denied := range rule.deniedArgs {
			if lower == denied || (strings.HasSuffix(denied, "/") && strings.HasPrefix(lower, denied)) {
				return false, fmt.Sprintf("%s %s is not allowed in read-only mode", name, arg)
			}
		}
		for _, denied := range rule.deniedLong {
			if arg == denied || strings.HasPrefix(arg, denied+"=") || (strings.HasPrefix(denied, "--") && strings.HasPrefix(arg, denied)) {
				return false, fmt.Sprintf("%s %s is not allowed in read-only mode", name, denied)
			}
		}
		if rule.deniedShort != "" && strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && len(arg) > 1 {
			if strings.ContainsAny(arg[1:], rule.deniedShort) && !isNumeric(arg[1:]) {
				return false, fmt.Sprintf("%s %s is not allowed in read-only mode", name, arg)
			}
		}
	}
	return true, fmt.Sprintf("allowed by read-only command set (%s)", name)
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// ShellQuote quotes a single POSIX shell word.
func ShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// ReadFileCommand builds the remote command for ssh_read_file. It reads one more
// byte than requested so truncation can be reported.
func ReadFileCommand(path string, maxBytes int) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("path is required")
	}
	if len(path) > 4096 || strings.ContainsAny(path, "\x00\r\n") || !utf8.ValidString(path) {
		return "", fmt.Errorf("path contains invalid characters")
	}
	return fmt.Sprintf("head -c %d -- %s", maxBytes+1, ShellQuote(path)), nil
}
