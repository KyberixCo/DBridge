package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/hardening"
)

func runHook(t *testing.T, input string, open func() (*hardening.Store, error)) (int, map[string]any, string) {
	t.Helper()
	var out bytes.Buffer
	code := runHookCLI(context.Background(), strings.NewReader(input), &out, &bytes.Buffer{}, open)
	var decoded map[string]any
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not JSON: %q: %v", out.String(), err)
	}
	return code, decoded, out.String()
}

func TestHookCLIAdvisorySessionStart(t *testing.T) {
	noStore := func() (*hardening.Store, error) { return nil, errors.New("unavailable") }
	for _, input := range []string{
		`{"sessionId":"s1","timestamp":1700000000000,"cwd":"/work","source":"startup"}`,
		`{"hook_event_name":"SessionStart","session_id":"s1","timestamp":"2026-01-01T00:00:00Z","cwd":"/work","source":"new"}`,
		`{"HookEventName":"SessionStart","SessionId":"s1","Cwd":"/work"}`,
		`{"hookEventName":"sessionStart","cwd":"/work","source":"resume"}`,
	} {
		code, decoded, raw := runHook(t, input, noStore)
		specific, _ := decoded["hookSpecificOutput"].(map[string]any)
		text, _ := specific["additionalContext"].(string)
		if code != 0 || specific["hookEventName"] != "SessionStart" || !strings.Contains(text, "hardening_get_rules") || !strings.Contains(text, "mem_context") {
			t.Fatalf("sessionStart hook must only add advisory context: code=%d %s", code, raw)
		}
		if _, top := decoded["additionalContext"]; top || strings.Contains(raw, "permissionDecision") || strings.Contains(raw, "decision") {
			t.Fatalf("advisory hook must use hookSpecificOutput only and never decide permissions: %s", raw)
		}
	}
}

func TestHookCLIProjectsAndOtherEvents(t *testing.T) {
	base := t.TempDir()
	projectRoot := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(projectRoot, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(base, "hardening.db")
	open := func() (*hardening.Store, error) { return hardening.Open(dbPath) }
	store, err := open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveWorkspace(hardening.Workspace{Name: "Shop", Roots: []string{projectRoot}}); err != nil {
		t.Fatal(err)
	}
	store.Close()

	code, decoded, raw := runHook(t, `{"sessionId":"s1","timestamp":1,"cwd":"`+filepath.ToSlash(filepath.Join(projectRoot, "sub"))+`","source":"startup"}`, open)
	specific, _ := decoded["hookSpecificOutput"].(map[string]any)
	text, _ := specific["additionalContext"].(string)
	if code != 0 || !strings.Contains(text, "Shop") {
		t.Fatalf("expected project name in advisory context: %s", raw)
	}
	for _, input := range []string{
		`{"sessionId":"s1","timestamp":1,"cwd":"` + filepath.ToSlash(projectRoot) + `","toolName":"bash","toolArgs":{}}`,
		`{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":[]}`,
		`{"hook_event_name":"SessionEnd","reason":"complete"}`,
		`{"HookEventName":"SessionEnd","Cwd":"/work","Source":"startup"}`,
		`not json`,
		``,
	} {
		code, decoded, raw := runHook(t, input, open)
		if code != 0 || len(decoded) != 0 {
			t.Fatalf("non-sessionStart input must return {} with exit 0: %q -> %s", input, raw)
		}
	}
}
