package hardening

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// EffectiveRule is a rule that applies to a path, with its provenance.
type EffectiveRule struct {
	Rule      Rule     `json:"rule"`
	Source    string   `json:"source"` // "global" | "workspace:<name>" | "path:<path>"
	Overrides []string `json:"overrides"`
}

// Effective is the resolved rule set for a path.
type Effective struct {
	Path        string          `json:"path"`
	Workspaces  []Workspace     `json:"workspaces"`
	Rules       []EffectiveRule `json:"rules"`
	GeneratedAt time.Time       `json:"generatedAt"`
}

// canon makes p absolute and clean, resolving symlinks on the longest existing
// ancestor so that not-yet-existing paths still compare consistently.
func canon(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	p = filepath.Clean(p)
	cur, rest := p, ""
	for {
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// within reports whether p equals root or lies under it, comparing by path
// segments (so /a/bc is not under /a/b).
func within(root, p string, fold bool) bool {
	if fold {
		root, p = strings.ToLower(root), strings.ToLower(p)
	}
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func pathDepth(p string) int {
	p = strings.TrimPrefix(p, filepath.VolumeName(p))
	return len(strings.FieldsFunc(p, func(r rune) bool { return r == filepath.Separator || r == '/' }))
}

type cand struct {
	rule   Rule
	source string
	level  int
	depth  int
}

// Effective resolves the enabled rules that apply to path.
func (s *Store) Effective(path string) (Effective, error) {
	if strings.TrimSpace(path) == "" {
		return Effective{}, fmt.Errorf("path is required")
	}
	if _, err := os.Stat(path); err != nil && !os.IsNotExist(err) {
		return Effective{}, err
	}
	return s.effective(canon(path), canon)
}

// EffectiveGitPath resolves scopes against a Git path, not against the
// working-tree symlink at that path. The repository root must be canonical.
func (s *Store) EffectiveGitPath(root, path string) (Effective, error) {
	if !filepath.IsAbs(path) {
		return Effective{}, fmt.Errorf("Git path must be absolute")
	}
	return s.effective(filepath.Clean(path), func(configured string) string {
		configured = filepath.Clean(configured)
		fold := runtime.GOOS == "windows"
		if within(root, configured, fold) {
			return configured
		}
		// Normalize aliases at or above the repository boundary (e.g.
		// macOS /var), never a live symlink inside the worktree.
		var resolved string
		for p := configured; ; p = filepath.Dir(p) {
			if resolvedPath, err := filepath.EvalSymlinks(p); err == nil && within(root, resolvedPath, fold) && within(resolvedPath, root, fold) {
				rel, err := filepath.Rel(p, configured)
				if err == nil {
					resolved = filepath.Join(root, rel)
				}
			}
			if p == filepath.Dir(p) {
				break
			}
		}
		if resolved != "" {
			return resolved
		}
		// A workspace root can also contain the repository.
		if ancestor := canon(configured); within(ancestor, root, fold) {
			return ancestor
		}
		return configured
	})
}

func (s *Store) effective(target string, policyPath func(string) string) (Effective, error) {
	fold := runtime.GOOS == "windows"
	out := Effective{Path: target, Workspaces: []Workspace{}, Rules: []EffectiveRule{}, GeneratedAt: now()}

	wss, err := s.ListWorkspaces()
	if err != nil {
		return out, err
	}
	matched := map[string]Workspace{}
	for _, ws := range wss {
		for _, root := range ws.Roots {
			if within(policyPath(root), target, fold) {
				matched[ws.ID] = ws
				out.Workspaces = append(out.Workspaces, ws)
				break
			}
		}
	}

	rules, err := s.ListRules(RuleFilter{})
	if err != nil {
		return out, err
	}
	var cands []cand
	for _, r := range rules {
		switch r.Scope {
		case ScopeGlobal:
			cands = append(cands, cand{r, "global", 0, 0})
		case ScopeWorkspace:
			if ws, ok := matched[r.WorkspaceID]; ok {
				cands = append(cands, cand{r, "workspace:" + ws.Name, 1, 0})
			}
		case ScopePath:
			rp := policyPath(r.Path)
			if within(rp, target, fold) {
				cands = append(cands, cand{r, "path:" + r.Path, 2, pathDepth(rp)})
			}
		}
	}

	// Specificity order, least to most: level, depth, priority, recency.
	spec := func(a, b cand) bool {
		if a.level != b.level {
			return a.level < b.level
		}
		if a.depth != b.depth {
			return a.depth < b.depth
		}
		if a.rule.Priority != b.rule.Priority {
			return a.rule.Priority < b.rule.Priority
		}
		return a.rule.UpdatedAt.Before(b.rule.UpdatedAt)
	}
	byKey := map[string][]cand{}
	for _, c := range cands {
		if c.rule.Key != "" {
			byKey[c.rule.Key] = append(byKey[c.rule.Key], c)
		}
	}
	overrides := map[string][]string{} // winner ID -> replaced IDs
	dropped := map[string]bool{}
	for _, group := range byKey {
		if len(group) < 2 {
			continue
		}
		sort.SliceStable(group, func(i, j int) bool { return spec(group[i], group[j]) })
		win := group[len(group)-1]
		for _, c := range group[:len(group)-1] {
			dropped[c.rule.ID] = true
			overrides[win.rule.ID] = append(overrides[win.rule.ID], c.rule.ID)
		}
	}

	var kept []cand
	for _, c := range cands {
		if !dropped[c.rule.ID] {
			kept = append(kept, c)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		a, b := kept[i], kept[j]
		if a.level != b.level {
			return a.level < b.level
		}
		if a.depth != b.depth {
			return a.depth < b.depth
		}
		if a.rule.Priority != b.rule.Priority {
			return a.rule.Priority > b.rule.Priority
		}
		if a.rule.Title != b.rule.Title {
			return a.rule.Title < b.rule.Title
		}
		return a.rule.ID < b.rule.ID
	})
	for _, c := range kept {
		ov := overrides[c.rule.ID]
		if ov == nil {
			ov = []string{}
		}
		out.Rules = append(out.Rules, EffectiveRule{Rule: c.rule, Source: c.source, Overrides: ov})
	}
	return out, nil
}
