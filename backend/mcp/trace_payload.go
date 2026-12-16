package mcp

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"oramcp/backend/audit"
	"oramcp/backend/memory"
)

const (
	traceOmitted = "[OMITTED]"
	traceMaxJSON = 64 << 10
)

var credentialText = regexp.MustCompile(`(?i)(bearer\s+|basic\s+|-----BEGIN |\b(?:gh[pousr]_|github_pat_|sk-|xox[baprs]-|eyJ[A-Za-z0-9_]+\.))`)

func (t *traceExchange) label(s string) string {
	if s == "" {
		return ""
	}
	for _, private := range t.private {
		if private != "" && strings.Contains(s, private) {
			return traceOmitted
		}
	}
	if len(s) > 512 || strings.ContainsFunc(s, unicode.IsControl) ||
		credentialText.MatchString(s) || audit.Redact(s) != s || memory.Redact(s) != s {
		return traceOmitted
	}
	return s
}

func (t *traceExchange) uri(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "oracle" && u.Scheme != "dbridge") {
		return traceOmitted
	}
	decoded, err := url.PathUnescape(s)
	if err != nil || t.label(decoded) == traceOmitted {
		return traceOmitted
	}
	return t.label(s)
}

func traceMethod(method string) string {
	switch method {
	case "", "initialize", "initialized", "notifications/initialized", "logging/setLevel", "ping",
		"notifications/cancelled", "notifications/progress", "notifications/roots/list_changed",
		"tools/list", "tools/call", "resources/list", "resources/read", "resources/templates/list", "prompts/list":
		return method
	default:
		return traceOmitted
	}
}

func traceTool(name string) string {
	switch name {
	case "", "oracle_list_connections", "oracle_switch_connection", "oracle_list_tables", "oracle_describe_table",
		"oracle_query", "oracle_execute_plsql", "ssh_list_hosts", "ssh_exec", "ssh_read_file", "ssh_list_dir", "ssh_stat",
		"ssh_write_file", "ssh_mkdir", "ssh_rename", "ssh_delete", "ssh_download", "ssh_upload":
		return name
	default:
		if knownMemoryTools[name] || name == "hardening_get_rules" {
			return name
		}
		return traceOmitted
	}
}

func traceObject(raw []byte) map[string]interface{} {
	var out map[string]interface{}
	if len(raw) <= traceMaxJSON {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func traceJSON(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil || len(data) > traceMaxJSON {
		return traceOmitted
	}
	return string(data)
}

func traceString(v interface{}) string {
	s, _ := v.(string)
	return s
}

func (t *traceExchange) request(req JSONRPCRequest, resource string) (payload, tool, declared string) {
	if req.Method == "" {
		return traceOmitted, "", ""
	}
	out := map[string]interface{}{"jsonrpc": "2.0", "method": traceMethod(req.Method)}
	if len(req.ID) > 0 {
		out["id"] = traceOmitted
	}
	if len(req.Params) == 0 {
		return traceJSON(out), "", ""
	}
	params := traceObject(req.Params)
	out["params"] = traceOmitted
	safe := map[string]interface{}{}
	if params == nil {
		return traceJSON(out), "", ""
	}
	switch req.Method {
	case "initialize":
		if meta, ok := params["clientInfo"].(map[string]interface{}); ok {
			declared = t.label(traceString(meta["name"]))
			safe["clientInfo"] = map[string]interface{}{
				"name": declared, "version": traceOmitted,
			}
		}
		for _, version := range supportedProtocolVersions {
			if params["protocolVersion"] == version {
				safe["protocolVersion"] = version
				break
			}
		}
	case "tools/call":
		tool = traceTool(traceString(params["name"]))
		safe["name"] = tool
		if args, ok := params["arguments"].(map[string]interface{}); ok {
			values := map[string]interface{}{}
			for key, v := range args {
				switch key {
				case "overwrite", "recursive", "parents":
					switch v.(type) {
					case bool:
						values[key] = v
					default:
						values[key] = traceOmitted
					}
				case "max_rows", "max_bytes", "max_entries", "limit", "query", "block", "command", "content", "path", "project_path", "session_id", "table_name",
					"remote_path", "local_path", "from", "to", "host", "connection_id", "title":
					values[key] = traceOmitted
				default:
					values["_omitted"] = traceOmitted
				}
			}
			safe["arguments"] = values
		}
	case "resources/read":
		safe["uri"] = traceOmitted
		if resource != "" {
			safe["uri"] = t.uri(resource)
		}
	case "notifications/cancelled":
		safe["requestId"] = traceOmitted
	}
	if len(safe) > 0 {
		if len(safe) < len(params) {
			safe["_omitted"] = traceOmitted
		}
		out["params"] = safe
	}
	return traceJSON(out), tool, declared
}

func (t *traceExchange) response(method, tool string, data []byte) (payload, outcome string) {
	if len(data) == 0 {
		return "", "notification"
	}
	in := traceObject(data)
	if in == nil {
		// Results larger than the capture limit need not be decoded to
		// determine the RPC outcome; the dispatcher records it separately.
		return traceOmitted, "success"
	}
	out := map[string]interface{}{"jsonrpc": "2.0", "id": traceOmitted}
	if err, ok := in["error"].(map[string]interface{}); ok {
		out["error"] = map[string]interface{}{"code": err["code"], "message": traceOmitted}
		return traceJSON(out), "error"
	}
	result, _ := in["result"].(map[string]interface{})
	if failed, _ := result["isError"].(bool); failed {
		out["result"] = map[string]interface{}{"isError": true, "content": traceOmitted}
		return traceJSON(out), "error"
	}
	out["result"] = t.result(method, tool, result)
	return traceJSON(out), "success"
}

func (t *traceExchange) result(method, tool string, result map[string]interface{}) interface{} {
	switch method {
	case "initialize":
		return map[string]interface{}{"protocolVersion": t.label(traceString(result["protocolVersion"])), "instructions": traceOmitted}
	case "tools/call":
		body := interface{}(traceOmitted)
		// Only process text from tools that return known structured envelopes.
		// Memory, shell file reads and human-readable responses are opaque.
		switch tool {
		case "oracle_query", "oracle_execute_plsql", "ssh_exec", "ssh_download", "ssh_upload",
			"ssh_list_dir", "ssh_stat", "ssh_mkdir", "ssh_rename", "ssh_delete", "ssh_write_file":
			if content, ok := result["content"].([]interface{}); ok && len(content) == 1 {
				if item, ok := content[0].(map[string]interface{}); ok {
					if value := traceObject([]byte(traceString(item["text"]))); value != nil {
						body = structuralTraceResult(value, true)
					}
				}
			}
		}
		return map[string]interface{}{"isError": false, "content": []interface{}{map[string]interface{}{"type": "text", "text": body}}}
	case "tools/list", "resources/list", "resources/read":
		key := map[string]string{"tools/list": "tools", "resources/list": "resources", "resources/read": "contents"}[method]
		items, _ := result[key].([]interface{})
		captured := make([]interface{}, 0, min(len(items), 50))
		for _, item := range items[:min(len(items), 50)] {
			obj, _ := item.(map[string]interface{})
			if method == "tools/list" {
				captured = append(captured, map[string]interface{}{"name": traceTool(traceString(obj["name"])), "_omitted": traceOmitted})
			} else {
				captured = append(captured, map[string]interface{}{"uri": t.uri(traceString(obj["uri"])), "_omitted": traceOmitted})
			}
		}
		return map[string]interface{}{key: captured, "count": len(items)}
	default:
		if len(result) == 0 {
			return map[string]interface{}{}
		}
		return traceOmitted
	}
}

func structuralTraceResult(value map[string]interface{}, allowWrapper bool) map[string]interface{} {
	out := map[string]interface{}{"_omitted": traceOmitted}
	for key, v := range value {
		switch key {
		case "rowCount", "rowsAffected", "executionMs", "exitCode", "bytes", "size", "stdoutBytes", "stderrBytes",
			"success", "timedOut", "stdoutTruncated", "stderrTruncated", "isDir", "isLink", "truncated":
			switch v.(type) {
			case float64, bool:
				out[key] = v
			}
		case "rows", "output", "stdout", "stderr", "columns", "error", "entries":
			out[key] = traceOmitted
		case "result": // known single SSH response wrapper, no nested objects within it
			if obj, ok := v.(map[string]interface{}); ok && allowWrapper {
				out[key] = structuralTraceResult(obj, false)
			}
		}
	}
	return out
}
