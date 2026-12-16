package hardening

import (
	"fmt"
	"strings"
)

// RenderMarkdown renders an effective rule set as compact markdown for agents.
func RenderMarkdown(e Effective) string {
	var b strings.Builder
	b.WriteString("# Hardening rules\n\n")
	fmt.Fprintf(&b, "Path: `%s`\n", e.Path)
	if len(e.Workspaces) > 0 {
		names := make([]string, len(e.Workspaces))
		for i, w := range e.Workspaces {
			names[i] = w.Name
		}
		fmt.Fprintf(&b, "Workspaces: %s\n", strings.Join(names, ", "))
	} else {
		b.WriteString("Workspaces: none\n")
	}
	if len(e.Rules) == 0 {
		b.WriteString("\nNo rules apply to this path.\n")
		return b.String()
	}
	sections := []struct{ sev, title string }{
		{SeverityMust, "MUST"}, {SeverityShould, "SHOULD"}, {SeverityInfo, "INFO"},
	}
	for _, sec := range sections {
		var rs []EffectiveRule
		for _, r := range e.Rules {
			if r.Rule.Severity == sec.sev {
				rs = append(rs, r)
			}
		}
		if len(rs) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n", sec.title)
		for _, r := range rs {
			meta := []string{"source: " + r.Source}
			if r.Rule.Category != "" {
				meta = append(meta, "category: "+r.Rule.Category)
			}
			if r.Rule.Key != "" {
				meta = append(meta, "key: "+r.Rule.Key)
			}
			fmt.Fprintf(&b, "- **%s** (%s)\n", r.Rule.Title, strings.Join(meta, ", "))
			for _, line := range strings.Split(strings.TrimSpace(r.Rule.Content), "\n") {
				fmt.Fprintf(&b, "  %s\n", strings.TrimRight(line, " \t\r"))
			}
		}
	}
	return b.String()
}
