package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"oramcp/backend/hardening"
	"oramcp/backend/memory"
	"oramcp/backend/models"
)

// knowledgeInstructions is appended to the MCP initialize instructions so agents
// know how to use the project memory and hardening tools.
const knowledgeInstructions = `dbridge also exposes a per-project memory and a read-only hardening rules repository.

At the start of every session:
1. Call hardening_get_rules with project_path set to the absolute path of the repository you work in, and follow those rules for the whole session. MUST rules are mandatory.
2. Call mem_context with the same project_path to recover what previous agent sessions learned.

During the session, call mem_save proactively after any decision, bug fix root cause, discovery, convention or configuration change worth remembering. Use topic_key for knowledge that evolves (e.g. "architecture/auth-model"). Wrap secrets in <private>...</private>; they are redacted before storage.
Use mem_search then mem_get for progressive recall. When mem_save returns conflict candidates, read them and record a verdict with mem_judge.
Before finishing, call mem_session_end with a summary (## Goal, ## Discoveries, ## Accomplished, ## Next Steps, ## Relevant Files).

Always pass project_path when the server runs over HTTP/SSE: the server cannot know your working directory. Hardening rules are managed only by the user in the dbridge app; agents cannot change them.`

const projectPathDescription = "Absolute path of the repository or folder you are working in. Required over HTTP/SSE; defaults to the server process working directory over stdio."

// AttachKnowledge enables the project memory and hardening tools.
// Either argument may be nil, in which case its tools report as unavailable.
func (s *MCPServer) AttachKnowledge(mem *memory.Manager, hard *hardening.Store) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.memoryMgr = mem
	s.hardeningStore = hard
}

func (s *MCPServer) knowledge() (*memory.Manager, *hardening.Store) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.memoryMgr, s.hardeningStore
}

func schema(props map[string]interface{}, required ...string) map[string]interface{} {
	props["project_path"] = map[string]interface{}{"type": "string", "description": projectPathDescription}
	out := map[string]interface{}{"type": "object", "properties": props}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func str(desc string) map[string]interface{} {
	return map[string]interface{}{"type": "string", "description": desc}
}

func enumStr(desc string, values ...string) map[string]interface{} {
	return map[string]interface{}{"type": "string", "description": desc, "enum": values}
}

func integer(desc string, min, max int) map[string]interface{} {
	return map[string]interface{}{"type": "integer", "description": desc, "minimum": min, "maximum": max}
}

const maxMemoryID = 1<<53 - 1

func boolean(desc string) map[string]interface{} {
	return map[string]interface{}{"type": "boolean", "description": desc}
}

var memoryTypes = []string{"decision", "architecture", "bugfix", "pattern", "config", "discovery", "learning"}

func knowledgeToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "hardening_get_rules",
			Description: "Returns the baseline rules the agent must follow for a repository or folder: global rules, rules of every workspace containing the path, and folder-specific rules (more specific rules override generic ones with the same key). Read-only: rules are managed by the user in the dbridge app. Call it at the start of every session.",
			InputSchema: schema(map[string]interface{}{
				"format": enumStr("Output format (default markdown)", "markdown", "json"),
			}),
		},
		{
			Name:        "mem_current_project",
			Description: "Resolves the project (repository root) whose memory the other mem_* tools will use for the given path, and returns its stats.",
			InputSchema: schema(map[string]interface{}{}),
		},
		{
			Name:        "mem_save",
			Description: "Saves a durable, agent-curated memory (decision, root cause, discovery, convention, config) in the project memory. Same topic_key updates the existing memory and keeps version history; exact duplicates are deduplicated. Returns possible conflicting memories to judge with mem_judge.",
			InputSchema: schema(map[string]interface{}{
				"title":      str("Short, searchable title"),
				"type":       enumStr("Memory type", memoryTypes...),
				"content":    str("Structured content, e.g. **What** / **Why** / **Where** / **Learned**. Wrap secrets in <private>...</private>."),
				"topic_key":  str("Optional stable key for evolving knowledge, e.g. architecture/auth-model"),
				"scope":      enumStr("Visibility scope (default project)", "project", "personal"),
				"session_id": str("Optional session id from mem_session_start"),
			}, "title", "type", "content"),
		},
		{
			Name:        "mem_search",
			Description: "Full-text search (accent-insensitive) over project memories. Returns compact previews; use mem_get for full content.",
			InputSchema: schema(map[string]interface{}{
				"query": str("Search terms"),
				"type":  enumStr("Optional type filter", memoryTypes...),
				"scope": enumStr("Optional scope filter", "project", "personal"),
				"limit": integer("Max results (default 10, max 50)", 1, 50),
			}, "query"),
		},
		{
			Name:        "mem_get",
			Description: "Returns the full content of one memory, its relations and optionally its version history.",
			InputSchema: schema(map[string]interface{}{
				"id":              integer("Memory id", 1, maxMemoryID),
				"include_history": boolean("Include previous versions (default false)"),
			}, "id"),
		},
		{
			Name:        "mem_context",
			Description: "Returns a size-bounded digest of pinned and recent memories and recent session summaries. Call it at session start.",
			InputSchema: schema(map[string]interface{}{
				"max_bytes": integer("Budget in bytes (default 16384, max 65536)", 1024, 65536),
				"compact":   boolean("Only types and titles, no content previews"),
			}),
		},
		{
			Name:        "mem_update",
			Description: "Updates fields of an existing memory. Title/content changes keep the previous version in history. Omitted fields are unchanged.",
			InputSchema: schema(map[string]interface{}{
				"id":        integer("Memory id", 1, maxMemoryID),
				"title":     str("New title"),
				"content":   str("New content"),
				"type":      enumStr("New type", memoryTypes...),
				"topic_key": str("New topic key"),
			}, "id"),
		},
		{
			Name:        "mem_delete",
			Description: "Soft-deletes a memory that is wrong or obsolete. The user can restore it from the dbridge app.",
			InputSchema: schema(map[string]interface{}{
				"id": integer("Memory id", 1, maxMemoryID),
			}, "id"),
		},
		{
			Name:        "mem_session_start",
			Description: "Starts an agent session in the project memory and returns its id.",
			InputSchema: schema(map[string]interface{}{
				"session_id": str("Optional explicit session id"),
			}),
		},
		{
			Name:        "mem_session_end",
			Description: "Ends a session atomically, storing its summary as a session_summary memory. An ended session cannot be reopened.",
			InputSchema: schema(map[string]interface{}{
				"session_id": str("Session id from mem_session_start"),
				"summary":    str("Markdown summary: ## Goal, ## Discoveries, ## Accomplished, ## Next Steps, ## Relevant Files"),
			}, "session_id", "summary"),
		},
		{
			Name:        "mem_judge",
			Description: "Records your verdict on a pending relation between two memories returned by mem_save.",
			InputSchema: schema(map[string]interface{}{
				"relation_id": str("Relation id from mem_save candidates"),
				"relation":    enumStr("Verdict", "related", "compatible", "scoped", "conflicts_with", "supersedes", "not_conflict"),
				"reasoning":   str("Short justification"),
				"confidence":  map[string]interface{}{"type": "number", "description": "Confidence between 0 and 1"},
			}, "relation_id", "relation"),
		},
		{
			Name:        "mem_save_prompt",
			Description: "Stores the user's request that motivated the current work, to preserve intent across sessions.",
			InputSchema: schema(map[string]interface{}{
				"content":    str("User prompt text"),
				"session_id": str("Optional session id"),
			}, "content"),
		},
	}
}

var knownMemoryTools = func() map[string]bool {
	out := map[string]bool{}
	for _, def := range knowledgeToolDefinitions() {
		if strings.HasPrefix(def.Name, "mem_") {
			out[def.Name] = true
		}
	}
	return out
}()

func isKnowledgeTool(name string) bool {
	return strings.HasPrefix(name, "mem_") || strings.HasPrefix(name, "hardening_")
}

func argString(args map[string]interface{}, key string) string {
	v, _ := args[key].(string)
	return strings.TrimSpace(v)
}

func argInt(args map[string]interface{}, key string) (int64, bool) {
	switch v := args[key].(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		n, err := v.Int64()
		return n, err == nil
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n, err == nil
	}
	return 0, false
}

func argFloat(args map[string]interface{}, key string) float64 {
	switch v := args[key].(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f
	}
	return 0
}

func argBool(args map[string]interface{}, key string) bool {
	switch v := args[key].(type) {
	case bool:
		return v
	case string:
		b, _ := strconv.ParseBool(v)
		return b
	}
	return false
}

func toJSON(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("encoding error: %v", err)
	}
	return string(data)
}

// workingPath returns the project_path argument or the process working directory.
func (s *MCPServer) workingPath(args map[string]interface{}) (string, error) {
	if p := argString(args, "project_path"); p != "" {
		return p, nil
	}
	getwd := s.getwd
	if getwd == nil {
		getwd = os.Getwd
	}
	return getwd()
}

func projectError(err error) string {
	return fmt.Sprintf("Could not resolve the project: %v. Pass 'project_path' with the absolute path of the repository or folder you are working in.", err)
}

// callKnowledgeTool executes a mem_* or hardening_* tool and records it in the audit log.
func (s *MCPServer) callKnowledgeTool(name string, args map[string]interface{}, clientInfo string) (string, bool) {
	start := time.Now()
	out, isErr := s.dispatchKnowledgeTool(name, args)

	entry := models.AuditLogEntry{
		ID:          fmt.Sprintf("log-%d", time.Now().UnixNano()),
		Timestamp:   time.Now(),
		ClientInfo:  clientInfo,
		ToolName:    name,
		Query:       auditSummary(name, args),
		Allowed:     true,
		ExecutionMs: time.Since(start).Milliseconds(),
	}
	if isErr {
		entry.Error = out
	}
	s.auditMgr.Record(entry)
	return out, isErr
}

func auditSummary(name string, args map[string]interface{}) string {
	parts := []string{}
	for _, key := range []string{"project_path", "title", "query", "id", "session_id", "relation_id", "relation", "topic_key"} {
		if v, ok := args[key]; ok && v != nil && fmt.Sprint(v) != "" {
			parts = append(parts, fmt.Sprintf("%s=%v", key, v))
		}
	}
	summary := memory.Redact(strings.Join(parts, " "))
	if runes := []rune(summary); len(runes) > 500 {
		summary = string(runes[:500])
	}
	return summary
}

func (s *MCPServer) dispatchKnowledgeTool(name string, args map[string]interface{}) (string, bool) {
	memMgr, hardStore := s.knowledge()

	if name == "hardening_get_rules" {
		return s.hardeningGetRules(hardStore, args)
	}

	if !knownMemoryTools[name] {
		return fmt.Sprintf("Unknown tool '%s'", name), true
	}
	if memMgr == nil {
		return "Project memory is not available in this dbridge instance.", true
	}
	path, err := s.workingPath(args)
	if err != nil {
		return projectError(err), true
	}
	store, project, err := memMgr.Open(path)
	if err != nil {
		return projectError(err), true
	}

	switch name {
	case "mem_current_project":
		stats, err := store.Stats()
		if err != nil {
			return fmt.Sprintf("Failed to read memory stats: %v", err), true
		}
		return toJSON(map[string]interface{}{"project": project, "stats": stats}), false

	case "mem_save":
		res, err := store.Save(memory.SaveInput{
			SessionID: argString(args, "session_id"),
			Type:      argString(args, "type"),
			Title:     argString(args, "title"),
			Content:   argString(args, "content"),
			Scope:     argString(args, "scope"),
			TopicKey:  argString(args, "topic_key"),
		})
		if err != nil {
			return fmt.Sprintf("mem_save failed: %v", err), true
		}
		out := map[string]interface{}{
			"id":              res.Observation.ID,
			"action":          res.Action,
			"revision":        res.Observation.RevisionCount,
			"candidateStatus": res.CandidateStatus,
		}
		if len(res.Candidates) > 0 {
			out["candidates"] = res.Candidates
			out["judgment_required"] = "Possible related or conflicting memories found. Read them with mem_get and record a verdict for each with mem_judge."
		}
		return toJSON(out), false

	case "mem_search":
		query := argString(args, "query")
		if query == "" {
			return "Missing 'query' argument", true
		}
		limit, _ := argInt(args, "limit")
		hits, err := store.Search(memory.SearchInput{
			Query: query,
			Type:  argString(args, "type"),
			Scope: argString(args, "scope"),
			Limit: int(limit),
		})
		if err != nil {
			return fmt.Sprintf("mem_search failed: %v", err), true
		}
		if len(hits) == 0 {
			return "No memories found.", false
		}
		return toJSON(hits), false

	case "mem_get":
		id, ok := argInt(args, "id")
		if !ok {
			return "Missing or invalid 'id' argument", true
		}
		detail, err := store.Get(id)
		if err != nil {
			return fmt.Sprintf("mem_get failed: %v", err), true
		}
		if !argBool(args, "include_history") {
			detail.Versions = nil
		}
		return toJSON(detail), false

	case "mem_context":
		maxBytes, _ := argInt(args, "max_bytes")
		ctxText, err := store.Context(memory.ContextInput{MaxBytes: int(maxBytes), Compact: argBool(args, "compact")})
		if err != nil {
			return fmt.Sprintf("mem_context failed: %v", err), true
		}
		return ctxText, false

	case "mem_update":
		id, ok := argInt(args, "id")
		if !ok {
			return "Missing or invalid 'id' argument", true
		}
		obs, err := store.Update(id, memory.UpdateInput{
			Title:    argString(args, "title"),
			Content:  argString(args, "content"),
			Type:     argString(args, "type"),
			TopicKey: argString(args, "topic_key"),
		})
		if err != nil {
			return fmt.Sprintf("mem_update failed: %v", err), true
		}
		return toJSON(map[string]interface{}{"id": obs.ID, "revision": obs.RevisionCount, "updatedAt": obs.UpdatedAt}), false

	case "mem_delete":
		id, ok := argInt(args, "id")
		if !ok {
			return "Missing or invalid 'id' argument", true
		}
		if err := store.Delete(id, false); err != nil {
			return fmt.Sprintf("mem_delete failed: %v", err), true
		}
		return fmt.Sprintf("Memory %d soft-deleted.", id), false

	case "mem_session_start":
		sess, err := store.StartSession(argString(args, "session_id"), project.Root)
		if err != nil {
			return fmt.Sprintf("mem_session_start failed: %v", err), true
		}
		return toJSON(sess), false

	case "mem_session_end":
		id := argString(args, "session_id")
		summary := argString(args, "summary")
		if id == "" || summary == "" {
			return "Missing 'session_id' or 'summary' argument", true
		}
		sess, err := store.EndSession(id, summary)
		if err != nil {
			return fmt.Sprintf("mem_session_end failed: %v", err), true
		}
		return toJSON(sess), false

	case "mem_judge":
		relID := argString(args, "relation_id")
		relation := argString(args, "relation")
		if relID == "" || relation == "" {
			return "Missing 'relation_id' or 'relation' argument", true
		}
		if err := store.Judge(relID, relation, argString(args, "reasoning"), argFloat(args, "confidence")); err != nil {
			return fmt.Sprintf("mem_judge failed: %v", err), true
		}
		return fmt.Sprintf("Relation %s judged as %s.", relID, relation), false

	case "mem_save_prompt":
		content := argString(args, "content")
		if content == "" {
			return "Missing 'content' argument", true
		}
		id, err := store.SavePrompt(argString(args, "session_id"), content)
		if err != nil {
			return fmt.Sprintf("mem_save_prompt failed: %v", err), true
		}
		return toJSON(map[string]interface{}{"id": id}), false
	}

	return fmt.Sprintf("Unknown tool '%s'", name), true
}

func (s *MCPServer) hardeningGetRules(store *hardening.Store, args map[string]interface{}) (string, bool) {
	if store == nil {
		return "Hardening rules are not available in this dbridge instance.", true
	}
	path, err := s.workingPath(args)
	if err != nil {
		return projectError(err), true
	}

	warning := ""
	target := path
	if argString(args, "project_path") == "" {
		// Without an explicit path, scope to the enclosing project when possible.
		if project, err := memory.ResolveProject(path); err == nil {
			target = project.Root
		} else {
			warning = fmt.Sprintf("WARNING: no project_path given and the server working directory (%s) is not a project; only rules matching it are shown. Pass project_path to get the rules of your repository.\n\n", path)
		}
	}

	eff, err := store.Effective(target)
	if err != nil {
		return fmt.Sprintf("hardening_get_rules failed: %v", err), true
	}
	if argString(args, "format") == "json" {
		return toJSON(eff), false
	}
	return warning + hardening.RenderMarkdown(eff), false
}
