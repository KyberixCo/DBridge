package harness

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"oramcp/backend/hardening"
)

// File kinds.
const (
	KindCopilot   = "copilot-instructions"
	KindAgentsMD  = "agents-md"
	KindRepoRules = "repo-instructions"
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
	Path    string
	Kind    string
	Level   string
	Repo    string // repository the file is about (relative to its root, or the repo name)
	GitRoot string // repository that contains Path ("" when not in a repository)
	Whole   bool   // DBridge owns the whole file
	Prefix  string // content before the block in whole files (front matter)
	Body    string
}

func (d desired) content() string {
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

func contractFiles(dir, gitRoot, level, repo string, body string, t Targets) []desired {
	var out []desired
	if t.CopilotInstructions {
		out = append(out, desired{Path: filepath.Join(dir, ".github", "copilot-instructions.md"), Kind: KindCopilot, Level: level, Repo: repo, GitRoot: gitRoot, Body: body})
	}
	if t.AgentsMD {
		out = append(out, desired{Path: filepath.Join(dir, "AGENTS.md"), Kind: KindAgentsMD, Level: level, Repo: repo, GitRoot: gitRoot, Body: body})
	}
	return out
}

// plan computes every file the harness manages for project.
func plan(project hardening.Workspace, rules RulesSource, s Settings) ([]desired, error) {
	var out []desired
	seenRepo := map[string]bool{}
	for _, rawRoot := range project.Roots {
		root := filepath.Clean(rawRoot)
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		rootEff, err := rules.Effective(root)
		if err != nil {
			return nil, err
		}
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
		body := renderContract(contractInput{Level: level, ProjectName: project.Name, RepoName: repoName, Repos: rels, Rules: rootEff.Rules, Settings: s})
		out = append(out, contractFiles(root, gitRoot, level, repoName, body, s.Targets)...)

		for i, repo := range repos {
			if seenRepo[repo] {
				continue
			}
			seenRepo[repo] = true
			repoEff, err := rules.Effective(repo)
			if err != nil {
				return nil, err
			}
			rel := rels[i]
			if s.Targets.RepoInstructions {
				if extra := extraRules(rootEff.Rules, repoEff.Rules); len(extra) > 0 {
					out = append(out, desired{
						Path: repoRulesPath(root, rel), Kind: KindRepoRules, Level: LevelWorkspace, Repo: rel, GitRoot: gitRoot, Whole: true,
						Prefix: "---\napplyTo: \"" + rel + "/**\"\n---\n",
						Body:   renderRepoRules(project.Name, rel, extra),
					})
				}
			}
			repoBody := renderContract(contractInput{Level: LevelRepo, ProjectName: project.Name, RepoName: filepath.Base(repo), Rules: repoEff.Rules, Settings: s})
			out = append(out, contractFiles(repo, repo, LevelRepo, rel, repoBody, s.Targets)...)
		}
	}
	return out, nil
}

// staleRepoRules lists DBridge-owned repository instruction files under the
// project roots that the current plan no longer wants.
func staleRepoRules(project hardening.Workspace, want []desired) []desired {
	wanted := map[string]bool{}
	for _, d := range want {
		wanted[d.Path] = true
	}
	var out []desired
	for _, rawRoot := range project.Roots {
		root := filepath.Clean(rawRoot)
		matches, _ := filepath.Glob(filepath.Join(root, ".github", "instructions", "dbridge-repo-*.instructions.md"))
		gitRoot := ""
		if isRepo(root) {
			gitRoot = root
		}
		for _, m := range matches {
			if wanted[m] {
				continue
			}
			content, _, err := readFile(m)
			if err != nil {
				continue
			}
			if _, ok := findBlock(content); ok {
				out = append(out, desired{Path: m, Kind: KindRepoRules, Level: LevelWorkspace, GitRoot: gitRoot, Whole: true})
			}
		}
	}
	return out
}
