package hardening

import (
	"errors"
	"path"
	"regexp"
	"strings"
)

const (
	CheckForbiddenPath = "forbidden_path"
	CheckForbiddenDiff = "forbidden_diff"
	CheckCommand       = "command"
)

// RuleCheck is a tagged check definition. A nil check is prompt-only.
// Storing or importing a command does not authorize running it.
type RuleCheck struct {
	Kind  string   `json:"kind"`
	Glob  string   `json:"glob,omitempty"`
	Regex string   `json:"regex,omitempty"`
	Argv  []string `json:"argv,omitempty"`
}

// Validate rejects malformed check definitions without evaluating them.
func (c *RuleCheck) Validate() error {
	if c == nil {
		return nil
	}
	switch c.Kind {
	case CheckForbiddenPath:
		if strings.TrimSpace(c.Glob) == "" || c.Regex != "" || len(c.Argv) != 0 ||
			strings.HasPrefix(c.Glob, "/") || strings.ContainsAny(c.Glob, "\x00\r\n") {
			return errors.New("forbidden_path check requires only a repository-relative glob")
		}
		for _, part := range strings.Split(c.Glob, "/") {
			if part == ".." || part == "." {
				return errors.New("forbidden_path check glob must not contain dot segments")
			}
		}
		if _, err := path.Match(c.Glob, ""); err != nil {
			return errors.New("forbidden_path check glob is invalid")
		}
	case CheckForbiddenDiff:
		if c.Regex == "" || c.Glob != "" || len(c.Argv) != 0 {
			return errors.New("forbidden_diff check requires only a regex")
		}
		if _, err := regexp.Compile(c.Regex); err != nil {
			return errors.New("forbidden_diff check regex is invalid")
		}
	case CheckCommand:
		if len(c.Argv) == 0 || strings.TrimSpace(c.Argv[0]) == "" || c.Glob != "" || c.Regex != "" {
			return errors.New("command check requires only argv with a non-empty executable")
		}
		for _, arg := range c.Argv {
			if strings.ContainsRune(arg, 0) {
				return errors.New("command check arguments cannot contain NUL")
			}
		}
	default:
		return errors.New("unknown rule check kind")
	}
	return nil
}
