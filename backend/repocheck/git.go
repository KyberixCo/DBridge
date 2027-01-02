// Package repocheck checks local repository changes without mutating the index.
package repocheck

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const maxGitOutput = 32 << 20

type Repository struct {
	Root  string
	git   string
	index string
}

// OpenRepository resolves a non-bare Git worktree without running any hooks.
func OpenRepository(ctx context.Context, dir string) (Repository, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return Repository{}, errors.New("Git executable not found")
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return Repository{}, err
	}
	r := Repository{Root: dir, git: git}
	out, err := r.run(ctx, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return Repository{}, errors.New("path is not a Git worktree or Git could not open the repository")
	}
	r.Root, err = filepath.EvalSymlinks(strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r"))
	if err != nil {
		return Repository{}, fmt.Errorf("resolve repository root: %w", err)
	}
	return r, nil
}

type outputLimit struct{ bytes.Buffer }

func (b *outputLimit) Write(p []byte) (int, error) {
	if b.Len()+len(p) > maxGitOutput {
		return 0, errors.New("Git output exceeded 32 MiB")
	}
	return b.Buffer.Write(p)
}

func (r Repository) run(ctx context.Context, config []string, args ...string) ([]byte, error) {
	flags := []string{"--no-optional-locks", "-c", "core.fsmonitor=false", "-c", "diff.autoRefreshIndex=false"}
	flags = append(flags, config...)
	cmd := exec.CommandContext(ctx, r.git, append(flags, args...)...)
	cmd.Dir = r.Root
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		if r.index != "" && strings.EqualFold(key, "GIT_INDEX_FILE") {
			continue
		}
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_PREFIX", "GIT_EXTERNAL_DIFF",
			"GIT_NO_LAZY_FETCH", "GIT_TERMINAL_PROMPT", "GIT_ALLOW_PROTOCOL", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS",
			"GIT_LITERAL_PATHSPECS", "GIT_GLOB_PATHSPECS", "GIT_NOGLOB_PATHSPECS", "GIT_ICASE_PATHSPECS":
			continue
		}
		// Keep a Git-provided GIT_INDEX_FILE: partial commits may use it.
		cmd.Env = append(cmd.Env, v)
	}
	if r.index != "" {
		cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+r.index)
	}
	cmd.Env = append(cmd.Env, "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=")
	var out outputLimit
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out.Bytes(), nil
}

type diffSource struct {
	repo   Repository
	config []string
	base   []string
	staged bool
}

func (r Repository) changes(ctx context.Context, staged bool) (diffSource, error) {
	out, err := r.run(ctx, nil, "ls-files", "--unmerged", "-z")
	if err != nil {
		return diffSource{}, err
	}
	if len(out) != 0 {
		return diffSource{}, errors.New("unmerged Git index")
	}
	s := diffSource{repo: r, staged: staged, base: []string{
		"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--find-renames", "-l2000",
		"--ignore-submodules=dirty", "--diff-filter=ACMRT",
	}}
	if staged {
		s.base = append(s.base, "--cached", "--ita-invisible-in-index")
	} else {
		// Git can run configured external clean/process filters when reading the
		// working tree. Do not run them implicitly as part of a static check.
		names, err := r.run(ctx, nil, "config", "--null", "--name-only", "--list")
		if err != nil {
			return diffSource{}, err
		}
		for v := range strings.SplitSeq(string(names), "\x00") {
			key := strings.ToLower(v)
			if strings.HasPrefix(key, "filter.") &&
				(strings.HasSuffix(key, ".clean") || strings.HasSuffix(key, ".process") || strings.HasSuffix(key, ".required")) {
				value := ""
				if strings.HasSuffix(key, ".required") {
					value = "false"
				}
				s.config = append(s.config, "-c", v+"="+value)
			}
		}
	}
	base, err := r.run(ctx, nil, "rev-parse", "--verify", "HEAD^{tree}")
	if err != nil {
		// A symbolic HEAD with no target is an unborn branch. Git always
		// recognizes the empty tree of the current object format.
		ref, symErr := r.run(ctx, nil, "symbolic-ref", "-q", "HEAD")
		if symErr != nil {
			return diffSource{}, err
		}
		_, refErr := r.run(ctx, nil, "show-ref", "--verify", "--quiet", strings.TrimSpace(string(ref)))
		var missing *exec.ExitError
		if !errors.As(refErr, &missing) || missing.ExitCode() != 1 {
			return diffSource{}, err
		}
		base, err = r.run(ctx, nil, "hash-object", "-t", "tree", "--stdin")
		if err != nil {
			return diffSource{}, err
		}
	}
	s.base = append(s.base, strings.TrimSpace(string(base)))
	return s, nil
}

func (s diffSource) read(ctx context.Context, options []string, pathspec ...string) ([]byte, error) {
	args := append(append([]string{}, s.base...), options...)
	return s.repo.run(ctx, s.config, append(append(args, "--"), pathspec...)...)
}

func (s diffSource) paths(ctx context.Context, pathspec ...string) ([]string, error) {
	b, err := s.read(ctx, []string{"--name-only", "-z"}, pathspec...)
	if err != nil || len(b) == 0 {
		return nil, err
	}
	if b[len(b)-1] != 0 {
		return nil, errors.New("invalid Git path list")
	}
	return strings.Split(string(b[:len(b)-1]), "\x00"), nil
}

type change struct {
	path, renamedFrom string
	unchangedRename   bool
}

func (s diffSource) status(ctx context.Context) ([]change, error) {
	raw, err := s.read(ctx, []string{"--name-status", "-z"})
	if err != nil || len(raw) == 0 {
		return nil, err
	}
	parts := strings.Split(string(raw), "\x00")
	var out []change
	for i := 0; i < len(parts)-1; {
		status := parts[i]
		i++
		if i >= len(parts)-1 || status == "" {
			return nil, errors.New("invalid Git change record")
		}
		c := change{path: parts[i]}
		i++
		if status[0] == 'R' {
			if i >= len(parts)-1 {
				return nil, errors.New("invalid Git rename record")
			}
			c.renamedFrom, c.path = c.path, parts[i]
			c.unchangedRename = status == "R100"
			i++
		}
		out = append(out, c)
	}
	return out, nil
}

func (s diffSource) binary(ctx context.Context, path string) (bool, error) {
	args := []string{"check-attr", "-z"}
	if s.staged {
		args = append(args, "--cached")
	}
	data, err := s.repo.run(ctx, nil, append(args, "diff", "--", path)...)
	if err != nil {
		return false, err
	}
	result := strings.Split(string(data), "\x00")
	if len(result) != 4 {
		return false, errors.New("invalid Git diff attribute result")
	}
	return result[2] == "unset", nil
}

// Ignored lists the untracked paths that Git's ignore rules exclude, relative
// to the root and slash-separated. An ignored directory is listed once.
func (r Repository) Ignored(ctx context.Context) (map[string]bool, error) {
	out, err := r.run(ctx, nil, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return nil, err
	}
	ignored := map[string]bool{}
	for _, name := range strings.Split(string(out), "\x00") {
		if name = strings.TrimSuffix(name, "/"); name != "" {
			ignored[name] = true
		}
	}
	return ignored, nil
}
