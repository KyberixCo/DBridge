package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"oramcp/backend/hardening"
)

// File statuses.
const (
	StatusMissing  = "missing"  // file or managed block absent
	StatusCurrent  = "current"  // block matches what DBridge would write
	StatusOutdated = "outdated" // block written by DBridge, rules or settings changed since
	StatusModified = "modified" // block edited by hand; sync keeps it unless forced
	StatusStale    = "stale"    // DBridge file no longer wanted (repository rules gone)
	StatusBroken   = "broken"   // DBridge markers damaged; the file is never touched
)

// Actions reported by Sync and Uninstall.
const (
	ActionNone    = "none"
	ActionWritten = "written"
	ActionRemoved = "removed"
	ActionSkipped = "skipped" // hand-edited block left untouched
	ActionFailed  = "failed"
)

// FileStatus describes one managed file.
type FileStatus struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Level  string `json:"level"`
	Repo   string `json:"repo"`
	Status string `json:"status"`
	Action string `json:"action,omitempty"`
	Error  string `json:"error,omitempty"`
}

func statusOf(d desired) (string, string, error) {
	content, exists, err := readFile(d.Path)
	if err != nil {
		return "", "", err
	}
	if !exists {
		return StatusMissing, content, nil
	}
	if d.Kind == KindHook {
		if content == d.Body {
			return StatusCurrent, content, nil
		}
		if hookOwned(content) {
			return StatusOutdated, content, nil
		}
		return StatusModified, content, nil
	}
	if hasBrokenMarkers(content) {
		return StatusBroken, content, nil
	}
	b, ok := findBlock(content)
	if !ok {
		if d.Kind == KindAgent && (content != "" || !isSymlink(d.Path)) {
			return StatusModified, content, nil // occupied by an unmanaged file
		}
		return StatusMissing, content, nil
	}
	if d.Kind == KindAgent {
		prefix, suffix := content[:b.start], content[b.end:]
		signed := agentSHA(prefix, b.body, suffix) == b.sha
		// Older versions signed only the body. Never assume changed or
		// unverifiable legacy front matter belongs to DBridge.
		legacy := d.LegacyPrefix != "" && prefix == d.LegacyPrefix && suffix == "\n" && bodySHA(b.body) == b.sha
		if !signed && !legacy {
			return StatusModified, content, nil
		}
	} else if bodySHA(b.body) != b.sha {
		return StatusModified, content, nil
	}
	if d.Body == "" { // stale file: any content is unwanted
		return StatusStale, content, nil
	}
	if b.body != d.Body || (d.Whole && content != d.content()) {
		return StatusOutdated, content, nil
	}
	return StatusCurrent, content, nil
}

func fileStatus(d desired, status string) FileStatus {
	return FileStatus{Path: d.Path, Kind: d.Kind, Level: d.Level, Repo: d.Repo, Status: status}
}

// Status reports every file the harness manages for project.
func Status(project hardening.Workspace, rules RulesSource, s Settings) ([]FileStatus, error) {
	want, dirs, err := plan(project, rules, s)
	if err != nil {
		return nil, err
	}
	out := make([]FileStatus, 0, len(want))
	for _, d := range append(want, staleFiles(project, want, dirs)...) {
		st, _, err := statusOf(d)
		fs := fileStatus(d, st)
		if err != nil {
			fs.Status, fs.Error = StatusMissing, err.Error()
		}
		out = append(out, fs)
	}
	return out, nil
}

// Preview returns the content DBridge would write to path.
func Preview(project hardening.Workspace, rules RulesSource, s Settings, path string) (string, error) {
	want, _, err := plan(project, rules, s)
	if err != nil {
		return "", err
	}
	for _, d := range want {
		if filepath.Clean(path) == d.Path {
			if d.Whole {
				return d.content(), nil
			}
			return renderBlock(d.Body) + "\n", nil
		}
	}
	return "", fmt.Errorf("%s is not managed by the DBridge harness", path)
}

// Sync writes every missing or outdated file. Hand-edited blocks are kept
// unless force is set. Repository instruction files no longer wanted are removed.
func Sync(project hardening.Workspace, rules RulesSource, s Settings, force bool) ([]FileStatus, error) {
	want, dirs, err := plan(project, rules, s)
	if err != nil {
		return nil, err
	}
	var out []FileStatus
	for _, d := range want {
		out = append(out, apply(d, s, force))
	}
	for _, d := range staleFiles(project, want, dirs) {
		out = append(out, remove(d, force))
	}
	return out, nil
}

// Uninstall removes every DBridge block and file of project, keeping
// hand-edited blocks unless force is set. Content outside blocks is kept.
func Uninstall(project hardening.Workspace, rules RulesSource, s Settings, force bool) ([]FileStatus, error) {
	all := s
	all.Targets = Targets{CopilotInstructions: true, AgentsMD: true, RepoInstructions: true, Agents: true, CopilotHook: true}
	for _, r := range all.Agents.all() {
		r.Enabled = true
	}
	want, dirs, err := plan(project, rules, all)
	if err != nil {
		return nil, err
	}
	var out []FileStatus
	for _, d := range append(want, staleFiles(project, want, dirs)...) {
		r := remove(d, force)
		if r.Action == ActionNone && r.Status == StatusMissing {
			continue // never installed here
		}
		out = append(out, r)
	}
	return out, nil
}

func apply(d desired, s Settings, force bool) FileStatus {
	st, content, err := statusOf(d)
	fs := fileStatus(d, st)
	fail := func(err error) FileStatus {
		fs.Action, fs.Error = ActionFailed, err.Error()
		return fs
	}
	if err != nil {
		return fail(err)
	}
	switch {
	case st == StatusBroken:
		fs.Action, fs.Error = ActionSkipped, "DBridge markers are damaged; fix or remove them by hand"
		return fs
	case d.Kind == KindAgent && st == StatusModified && !strings.Contains(content, beginPrefix):
		fs.Action, fs.Error = ActionSkipped, "An unmanaged file already uses this agent path"
		return fs
	case d.Kind == KindHook && st == StatusModified:
		fs.Action, fs.Error = ActionSkipped, "An unmanaged file already uses this hook path"
		return fs
	case st == StatusCurrent:
		fs.Action = ActionNone
		if err := syncExclude(d, s); err != nil {
			return fail(err)
		}
		return fs
	case st == StatusModified && !force:
		fs.Action = ActionSkipped
		return fs
	}
	var next string
	if d.Whole {
		next = d.content()
	} else if b, ok := findBlock(content); ok {
		next = content[:b.start] + renderBlock(d.Body) + content[b.end:]
	} else if strings.TrimSpace(content) == "" {
		next = renderBlock(d.Body) + "\n"
	} else {
		// The contract goes first so it frames the rest of the file.
		next = renderBlock(d.Body) + "\n\n" + content
	}
	if err := writeContent(d.Path, next, isCRLF(d.Path)); err != nil {
		return fail(err)
	}
	if err := syncExclude(d, s); err != nil {
		return fail(fmt.Errorf("written, but .git/info/exclude update failed: %w", err))
	}
	fs.Status, fs.Action = StatusCurrent, ActionWritten
	return fs
}

// syncExclude keeps the file's .git/info/exclude entry in line with LocalOnly.
func syncExclude(d desired, s Settings) error {
	if d.GitRoot == "" {
		return nil
	}
	if s.LocalOnly {
		return addExclude(d.GitRoot, d.Path)
	}
	return removeExclude(d.GitRoot, d.Path)
}

func remove(d desired, force bool) FileStatus {
	st, content, err := statusOf(d)
	fs := fileStatus(d, st)
	if err != nil {
		fs.Action, fs.Error = ActionFailed, err.Error()
		return fs
	}
	if st == StatusMissing {
		fs.Action = ActionNone
		return fs
	}
	if st == StatusBroken || (st == StatusModified && !force) {
		fs.Action = ActionSkipped
		return fs
	}
	if d.Kind == KindHook && content != d.Body && !hookOwned(content) {
		fs.Action, fs.Error = ActionSkipped, "An unmanaged file already uses this hook path"
		return fs
	}
	b, _ := findBlock(content)
	if d.Kind == KindAgent && b.end == 0 {
		fs.Action, fs.Error = ActionSkipped, "An unmanaged file already uses this agent path"
		return fs
	}
	rest := content[:b.start] + strings.TrimLeft(content[b.end:], "\n")
	if d.Kind == KindAgent || d.Kind == KindHook {
		rest = "" // All verified agent content and the hook file are managed.
	}
	if (d.Whole || strings.TrimSpace(rest) == "") && !isSymlink(d.Path) {
		err = os.Remove(d.Path)
		if err == nil {
			// Only the .github folders DBridge may have created; never the
			// folder that holds them.
			switch d.Kind {
			case KindCopilot, KindHook:
				removeEmptyDirs(filepath.Dir(d.Path), filepath.Dir(filepath.Dir(d.Path)))
			case KindRepoRules, KindAgent:
				removeEmptyDirs(filepath.Dir(d.Path), filepath.Dir(filepath.Dir(filepath.Dir(d.Path))))
			}
		}
	} else {
		err = writeContent(d.Path, rest, isCRLF(d.Path))
	}
	if err != nil {
		fs.Action, fs.Error = ActionFailed, err.Error()
		return fs
	}
	if d.GitRoot != "" {
		_ = removeExclude(d.GitRoot, d.Path)
	}
	fs.Status, fs.Action = StatusMissing, ActionRemoved
	return fs
}
