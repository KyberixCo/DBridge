package harness

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"oramcp/backend/hardening"
)

// File kinds.
const (
	KindCopilot   = "copilot-instructions"
	KindAgentsMD  = "agents-md"
	KindRepoRules = "repo-instructions"
	KindAgent     = "agent"
)

const (
	maxRepoDepth = 3
	maxRepos     = 200
)

// RulesSource resolves the effective hardening rules of a path.
type RulesSource interface {
	Effective(path string) (hardening.Effective, error)
}

// desired is one managed file and the content DBridge wants in it.
type desired struct {
	Path         string
	Kind         string
	Level        string
	Repo         string // repository the file is about (relative to its root, or the repo name)
	GitRoot      string // repository that contains Path ("" when not in a repository)
	Whole        bool   // DBridge owns the whole file
	Prefix       string // content before the block in whole files (front matter)
	LegacyPrefix string // expected front matter of a legacy agent with only a body checksum
	Body         string
}

func (d desired) content() string {
	if d.Kind == KindHook {
		return d.Body
	}
	if d.Kind == KindAgent {
		return d.Prefix + renderSignedBlock(d.Body, agentSHA(d.Prefix, d.Body, "\n")) + "\n"
	}
	return d.Prefix + renderBlock(d.Body) + "\n"
}

var skipDirs = map[string]bool{"node_modules": true, "vendor": true, "target": true, "build": true, "dist": true}

func isRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// discoverRepos returns the repositories below root (root itself excluded),
// up to maxRepoDepth levels deep, without descending into a found repository.
func discoverRepos(root string) []string {
	var out []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if depth > maxRepoDepth || len(out) >= maxRepos {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || skipDirs[e.Name()] {
				continue
			}
			child := filepath.Join(dir, e.Name())
			if isRepo(child) {
				out = append(out, child)
				if len(out) >= maxRepos {
					return
				}
				continue
			}
			walk(child, depth+1)
		}
	}
	walk(root, 1)
	sort.Strings(out)
	return out
}

// RepositoryRoots lists the Git repositories discovered for a project.
func RepositoryRoots(project hardening.Workspace) []string {
	seen := map[string]bool{}
	var paths []string
	for _, raw := range project.Roots {
		root := filepath.Clean(raw)
		repos := discoverRepos(root)
		if isRepo(root) {
			repos = append(repos, root)
		}
		for _, repo := range repos {
			if !seen[repo] {
				seen[repo] = true
				paths = append(paths, repo)
			}
		}
	}
	sort.Strings(paths)
	return paths
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func repoSlug(rel string) string {
	s := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(rel), "-"), "-")
	if s == "" {
		return "repo"
	}
	return s
}

// repoRulesPath is where a project root keeps the instructions of one repository.
func repoRulesPath(root, rel string) string {
	return filepath.Join(root, ".github", "instructions", "dbridge-repo-"+repoSlug(rel)+".instructions.md")
}

// applyTo escapes the repository path for VS Code globs before quoting it as YAML.
func applyTo(rel string) string {
	var glob strings.Builder
	for _, r := range rel {
		switch r {
		case '{':
			// The VS Code glob splitter tracks braces even inside a
			// character class. An empty alternation closes that state
			// without matching an extra character.
			glob.WriteString("[{]{,}")
		case '}', '[', ']', '*', '?', ',', ' ':
			glob.WriteByte('[')
			glob.WriteRune(r)
			glob.WriteByte(']')
		default:
			glob.WriteRune(r)
		}
	}
	return strconv.Quote(glob.String() + "/**")
}

func contractFiles(dir, gitRoot, level, repo string, in contractInput) []desired {
	t := in.Settings.Targets
	body := renderContract(in)
	var out []desired
	if t.CopilotInstructions {
		out = append(out, desired{Path: filepath.Join(dir, ".github", "copilot-instructions.md"), Kind: KindCopilot, Level: level, Repo: repo, GitRoot: gitRoot, Body: body})
	}
	if t.AgentsMD {
		out = append(out, desired{Path: filepath.Join(dir, "AGENTS.md"), Kind: KindAgentsMD, Level: level, Repo: repo, GitRoot: gitRoot, Body: body})
	}
	if t.Agents {
		out = append(out, agentFiles(dir, gitRoot, level, repo, in)...)
	}
	if t.CopilotHook {
		out = append(out, desired{
			Path: hookPath(dir), Kind: KindHook, Level: level, Repo: repo, GitRoot: gitRoot, Whole: true,
			Body: hookContent(in.Executable),
		})
	}
	return out
}

// plan computes every file the harness manages for project, and the folders
// that hold a contract (project roots and repositories).
func plan(project hardening.Workspace, rules RulesSource, s Settings) ([]desired, []string, error) {
	var out []desired
	var dirs []string
	seenRepo := map[string]bool{}
	executable := ""
	if s.Targets.CopilotHook {
		var err error
		if executable, err = executablePath(); err != nil {
			return nil, nil, err
		}
	}
	for _, rawRoot := range project.Roots {
		root := filepath.Clean(rawRoot)
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		rootEff, err := rules.Effective(root)
		if err != nil {
			return nil, nil, err
		}
		dirs = append(dirs, root)
		repos := discoverRepos(root)
		rels := make([]string, 0, len(repos))
		for _, r := range repos {
			rel, _ := filepath.Rel(root, r)
			rels = append(rels, filepath.ToSlash(rel))
		}
		level, gitRoot, repoName := LevelWorkspace, "", ""
		if isRepo(root) {
			level, gitRoot, repoName = LevelWorkspaceRepo, root, filepath.Base(root)
			seenRepo[root] = true
		}
		out = append(out, contractFiles(root, gitRoot, level, repoName, contractInput{Level: level, ProjectName: project.Name, RepoName: repoName, Repos: rels, Rules: rootEff.Rules, Settings: s, Executable: executable})...)

		for i, repo := range repos {
			if seenRepo[repo] {
				continue
			}
			seenRepo[repo] = true
			repoEff, err := rules.Effective(repo)
			if err != nil {
				return nil, nil, err
			}
			dirs = append(dirs, repo)
			rel := rels[i]
			if s.Targets.RepoInstructions {
				if extra := extraRules(rootEff.Rules, repoEff.Rules); len(extra) > 0 {
					out = append(out, desired{
						Path: repoRulesPath(root, rel), Kind: KindRepoRules, Level: LevelWorkspace, Repo: rel, GitRoot: gitRoot, Whole: true,
						Prefix: "---\napplyTo: " + applyTo(rel) + "\n---\n",
						Body:   renderRepoRules(project.Name, rel, extra),
					})
				}
			}
			out = append(out, contractFiles(repo, repo, LevelRepo, rel, contractInput{Level: LevelRepo, ProjectName: project.Name, RepoName: filepath.Base(repo), Rules: repoEff.Rules, Settings: s, Executable: executable})...)
		}
	}
	return out, dirs, nil
}

// staleFiles lists DBridge-owned whole files (repository instructions at the
// project roots, role agents in every contract folder) the plan no longer wants.
func staleFiles(project hardening.Workspace, want []desired, dirs []string) []desired {
	wanted := map[string]bool{}
	byFoldedPath := map[string][]string{}
	for _, d := range want {
		wanted[d.Path] = true
		key := strings.ToLower(d.Path)
		byFoldedPath[key] = append(byFoldedPath[key], d.Path)
	}
	var out []desired
	// scan lists dir entries named prefix*suffix (no glob: folder names may hold glob characters).
	scan := func(dir, prefix, suffix, kind, level, gitRoot string) {

		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			name := e.Name()
			if (!e.Type().IsRegular() && !(kind == KindAgent && e.Type()&os.ModeSymlink != 0)) ||
				!strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
				continue
			}
			m := filepath.Join(dir, name)
			if wanted[m] {
				continue
			}
			if aliases := byFoldedPath[strings.ToLower(m)]; len(aliases) > 0 {
				// A case-only path alias is not stale on a case-insensitive
				// volume. Use file identity rather than assuming from GOOS.
				info, err := os.Stat(m)
				alias := false
				for _, path := range aliases {
					other, statErr := os.Stat(path)
					alias = alias || (err == nil && statErr == nil && os.SameFile(info, other))
				}
				if alias {
					continue
				}
			}
			content, _, err := readFile(m)
			if err != nil {
				continue
			}
			owned := false
			if kind == KindHook {
				owned = hookOwned(content)
			} else {
				_, owned = findBlock(content)
			}
			if owned {
				out = append(out, desired{Path: m, Kind: kind, Level: level, GitRoot: gitRoot, Whole: true})
			}
		}
	}
	roots := map[string]bool{}
	for _, rawRoot := range project.Roots {
		root := filepath.Clean(rawRoot)
		roots[root] = true
		gitRoot := ""
		if isRepo(root) {
			gitRoot = root
		}
		scan(filepath.Join(root, ".github", "instructions"), "dbridge-repo-", ".instructions.md", KindRepoRules, LevelWorkspace, gitRoot)
	}
	for _, dir := range dirs {
		level, gitRoot := LevelRepo, dir
		if roots[dir] {
			level, gitRoot = LevelWorkspace, ""
			if isRepo(dir) {
				level, gitRoot = LevelWorkspaceRepo, dir
			}
		}
		scan(filepath.Join(dir, ".github", "agents"), "dbridge-", ".agent.md", KindAgent, level, gitRoot)
		scan(filepath.Join(dir, ".github", "hooks"), "dbridge-", ".json", KindHook, level, gitRoot)
	}
	return out
}
