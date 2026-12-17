package repocheck

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"unicode/utf8"

	"oramcp/backend/hardening"
)

type rulesSource interface {
	approvalStore
	EffectiveGitPath(string, string) (hardening.Effective, error)
}

type Finding struct {
	Rule hardening.Rule
	Path string
}

// Evaluate compares tracked changes with HEAD. Staged mode only reads the
// index; both modes leave deleted paths alone so violations can be removed.
func (r Repository) Evaluate(ctx context.Context, rules rulesSource, staged bool) ([]Finding, error) {
	if staged {
		pinned, cleanup, err := r.pinIndex(ctx)
		if err != nil {
			return nil, err
		}
		defer cleanup()
		r = pinned
	}
	source, err := r.changes(ctx, staged)
	if err != nil {
		return nil, err
	}
	paths, err := source.status(ctx)
	if err != nil {
		return nil, err
	}
	if len(paths) > 2000 {
		return nil, errors.New("more than 2000 changed paths; split the check")
	}
	globs := make(map[string][]string)
	var findings []Finding
	var commands []hardening.Rule
	queued := make(map[string]bool)
	for _, change := range paths {
		p := change.path
		if !filepath.IsLocal(filepath.FromSlash(p)) {
			return nil, errors.New("Git returned a non-local changed path")
		}
		eff, err := rules.EffectiveGitPath(r.Root, filepath.Join(r.Root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		var patch []byte
		loaded := false
		for _, er := range eff.Rules {
			rule := er.Rule
			if rule.Check == nil {
				continue
			}
			var match bool
			switch c := rule.Check; c.Kind {
			case hardening.CheckForbiddenPath:
				list, cached := globs[c.Glob]
				if !cached {
					list, err = source.paths(ctx, ":(top,glob)"+c.Glob)
					if err != nil {
						return nil, err
					}
					slices.Sort(list)
					globs[c.Glob] = list
				}
				_, match = slices.BinarySearch(list, p)
			case hardening.CheckForbiddenDiff:
				if change.unchangedRename {
					continue
				}
				if !loaded {
					binary, err := source.binary(ctx, p)
					if err != nil {
						return nil, err
					}
					if !binary {
						spec := []string{":(top,literal)" + p}
						if change.renamedFrom != "" {
							spec = append(spec, ":(top,literal)"+change.renamedFrom)
						}
						patch, err = source.read(ctx, []string{
							"--patch", "--text", "--unified=0", "--inter-hunk-context=0",
							"--output-indicator-new=+", "--output-indicator-old=-", "--line-prefix=",
						}, spec...)
						if err != nil {
							return nil, err
						}
					}
					loaded = true
				}
				re, err := regexp.Compile(c.Regex)
				if err != nil {
					return nil, err
				}
				match = addedMatch(patch, re)
			case hardening.CheckCommand:
				if !queued[rule.ID] {
					commands = append(commands, rule)
					queued[rule.ID] = true
				}
				continue
			}
			if match {
				findings = append(findings, Finding{rule, p})
			}
		}
	}
	for _, rule := range commands {
		failed, err := r.command(ctx, rules, rule, staged)
		if err != nil {
			return nil, err
		}
		if failed {
			findings = append(findings, Finding{rule, "."})
		}
	}
	return findings, nil
}

func addedMatch(patch []byte, re *regexp.Regexp) bool {
	inHunk, matched := false, false
	for line := range bytes.SplitSeq(patch, []byte("\n")) {
		switch {
		case bytes.HasPrefix(line, []byte("diff --git ")):
			inHunk = false
		case bytes.HasPrefix(line, []byte("@@ ")):
			inHunk = true
		case inHunk && len(line) > 0 && (line[0] == '+' || line[0] == '-'):
			if bytes.ContainsRune(line, 0) || !utf8.Valid(line) {
				return false // binary diff, only path checks apply
			}
			if line[0] == '+' && re.Match(bytes.TrimSuffix(line[1:], []byte("\r"))) {
				matched = true
			}
		}
	}
	return matched
}
