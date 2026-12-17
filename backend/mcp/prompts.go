package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

const startPromptName = "dbridge_start"

// startProtocol is the session-start protocol returned by the dbridge_start prompt.
const startProtocol = `Start this session under the DBridge agent contract. It is mandatory for any task that reads or changes this codebase.

1. Follow every MUST rule below for the whole session; follow SHOULD rules unless you state why not. Call hardening_get_rules with project_path again when you move to another repository.
2. Call mem_context with project_path to recover decisions and conventions from earlier sessions.
3. Work this way: questions, reviews and plans are read-only; explore the code before editing; write a failing test first when a deterministic test applies; at the end report what was verified, what failed or was skipped, and what remains.
4. Save decisions, bug root causes and conventions with mem_save; call mem_session_end with a summary before finishing.

If the task does not touch this codebase (an isolated script, a one-off command), say "DBridge exemption: <reason>" and skip the protocol.`

// promptsList returns the prompts the server offers (none in inspection mode).
func (s *MCPServer) promptsList() []map[string]interface{} {
	if s.inspectionProfile != nil {
		return []map[string]interface{}{}
	}
	return []map[string]interface{}{{
		"name":        startPromptName,
		"title":       "Start a DBridge-governed session",
		"description": "Loads the DBridge agent contract and the hardening rules that apply to project_path.",
		"arguments": []map[string]interface{}{{
			"name":        "project_path",
			"description": projectPathDescription,
			"required":    false,
		}},
	}}
}

// getPrompt renders a prompt; unknown prompts are an error.
func (s *MCPServer) getPrompt(ctx context.Context, raw json.RawMessage) (map[string]interface{}, error) {
	var params struct {
		Name      string            `json:"name"`
		Arguments map[string]string `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, fmt.Errorf("invalid params")
	}
	if params.Name != startPromptName || s.inspectionProfile != nil {
		return nil, fmt.Errorf("unknown prompt %q", params.Name)
	}
	args := map[string]interface{}{}
	if p := params.Arguments["project_path"]; p != "" {
		args["project_path"] = p
	}
	text := startProtocol
	if _, store := s.knowledge(); store != nil {
		rules, _ := s.hardeningGetRules(ctx, store, args)
		text += "\n\n" + rules
	}
	return map[string]interface{}{
		"description": "DBridge session start",
		"messages": []map[string]interface{}{{
			"role":    "user",
			"content": map[string]interface{}{"type": "text", "text": text},
		}},
	}, nil
}
