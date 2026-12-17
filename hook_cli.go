package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"oramcp/backend/hardening"
)

type hookEvent struct {
	HookEventName string `json:"hook_event_name"`
	Source        string `json:"source"`
	Cwd           string `json:"cwd"`
}

func hookAdvisory(projectName string) string {
	lead := "This workspace is governed by DBridge."
	if projectName != "" {
		lead = fmt.Sprintf("DBridge project %q governs this workspace.", projectName)
	}
	return lead + " Follow the DBridge contract (.github/copilot-instructions.md and any applyTo instructions): at session start, before any other MCP tool call, call hardening_get_rules and mem_context with project_path set to the repository path, then follow every MUST rule. If the task does not read or change this codebase, apply the exemption stated in the contract and reply with \"DBridge exemption: <reason>\"."
}

// runHookCLI answers Copilot harness hook events. It is advisory: it only emits
// sessionStart additionalContext, never a permission decision, and exits 0.
func runHookCLI(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, open func() (*hardening.Store, error)) int {
	emit := func(additional string) int {
		out := map[string]string{}
		if additional != "" {
			out["additionalContext"] = additional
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
	var event hookEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return emit("")
	}
	if !strings.EqualFold(event.HookEventName, "SessionStart") && !(event.HookEventName == "" && event.Source != "") {
		return emit("")
	}
	projectName := ""
	if open != nil && strings.TrimSpace(event.Cwd) != "" {
		if store, err := open(); err == nil && store != nil {
			if ws, ok, err := store.ProjectForPath(event.Cwd); err == nil && ok {
				projectName = ws.Name
			}
			_ = store.Close()
		}
	}
	return emit(hookAdvisory(projectName))
}
