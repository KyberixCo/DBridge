package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"oramcp/backend/hardening"
)

func hookAdvisory(projectName string) string {
	lead := "This workspace is governed by DBridge."
	if projectName != "" {
		lead = fmt.Sprintf("DBridge project %q governs this workspace.", projectName)
	}
	return lead + " Follow the DBridge contract (.github/copilot-instructions.md and any applyTo instructions): at session start, before any other MCP tool call, call hardening_get_rules and mem_context with project_path set to the repository path, then follow every MUST rule. If the task does not read or change this codebase, apply the exemption stated in the contract and reply with \"DBridge exemption: <reason>\"."
}

// normalizeHookKey matches payload keys regardless of case and separators, so
// hook_event_name, hookEventName and HookEventName all resolve alike.
func normalizeHookKey(key string) string {
	return strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(key))
}

// runHookCLI answers Copilot harness hook events. It is advisory: it only emits
// sessionStart context, never a permission decision, and exits 0.
func runHookCLI(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, open func() (*hardening.Store, error)) int {
	emit := func(additional string) int {
		var out any = map[string]any{}
		if additional != "" {
			// VS Code's Copilot harness reads hookSpecificOutput.additionalContext.
			out = map[string]any{
				"hookSpecificOutput": map[string]string{
					"hookEventName":     "SessionStart",
					"additionalContext": additional,
				},
			}
		}
		data, err := json.Marshal(out)
		if err != nil {
			data = []byte("{}")
		}
		_, _ = stdout.Write(append(data, '\n'))
		return 0
	}
	data, err := io.ReadAll(io.LimitReader(stdin, 1<<20))
	if err != nil {
		return emit("")
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return emit("")
	}
	var eventName, source, cwd string
	for key, value := range raw {
		switch normalizeHookKey(key) {
		case "hookeventname", "eventname":
			_ = json.Unmarshal(value, &eventName)
		case "source":
			_ = json.Unmarshal(value, &source)
		case "cwd":
			_ = json.Unmarshal(value, &cwd)
		}
	}
	if eventName != "" {
		if normalizeHookKey(eventName) != "sessionstart" {
			return emit("")
		}
	} else if strings.TrimSpace(source) == "" {
		// The camelCase sessionStart payload has no event-name field; source
		// is only present on session start events.
		return emit("")
	}
	projectName := ""
	if open != nil && strings.TrimSpace(cwd) != "" {
		if store, err := open(); err == nil && store != nil {
			if ws, ok, err := store.ProjectForPath(cwd); err == nil && ok {
				projectName = ws.Name
			}
			_ = store.Close()
		}
	}
	return emit(hookAdvisory(projectName))
}
