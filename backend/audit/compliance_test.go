package audit

import (
	"testing"

	"oramcp/backend/models"
)

func complianceTrace(session, method, tool, outcome string, ts int64) models.TraceEntry {
	return models.TraceEntry{
		SessionID: session, Method: method, Tool: tool, Outcome: outcome, Timestamp: ts,
		Request: "[omitted]", Response: "[omitted]",
	}
}

func recordCompliance(t *testing.T, s *TraceStore, entries ...models.TraceEntry) {
	t.Helper()
	for _, e := range entries {
		recordTestTrace(t, s, e)
	}
}

func listCompliance(t *testing.T, s *TraceStore, project string) []models.SessionCompliance {
	t.Helper()
	rows, err := s.ListSessionCompliance(project)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestComplianceObservedRequiresBothCallsBeforeOtherTool(t *testing.T) {
	s := openTestTraces(t, t.TempDir())
	now := s.now().UnixMilli()
	recordCompliance(t, s,
		complianceTrace("s1", "initialize", "", "success", now-100),
		complianceTrace("s1", "tools/call", "hardening_get_rules", "success", now-90),
		complianceTrace("s1", "tools/call", "mem_context", "success", now-80),
		complianceTrace("s1", "tools/call", "oracle_query", "success", now-70), // first other tool call
		complianceTrace("s1", "tools/call", "mem_search", "success", now-60),
	)
	rows := listCompliance(t, s, "")
	if len(rows) != 1 {
		t.Fatalf("rows: %+v", rows)
	}
	got := rows[0]
	if got.Status != models.ComplianceObserved || got.HardeningRules != models.ToolSuccess || got.MemContext != models.ToolSuccess ||
		got.FirstOtherTool != "oracle_query" || got.FirstOtherAt != now-70 || got.SessionID != "s1" {
		t.Fatalf("unexpected compliance: %+v", got)
	}
}

func TestComplianceNotObservedCases(t *testing.T) {
	cases := []struct {
		name          string
		entries       func(now int64) []models.TraceEntry
		wantHardening string
		wantMemory    string
	}{
		{
			name: "missing mem_context",
			entries: func(now int64) []models.TraceEntry {
				return []models.TraceEntry{
					complianceTrace("s", "initialize", "", "success", now),
					complianceTrace("s", "tools/call", "hardening_get_rules", "success", now+1),
				}
			},
			wantHardening: models.ToolSuccess, wantMemory: models.ToolMissing,
		},
		{
			name: "failed mem_context",
			entries: func(now int64) []models.TraceEntry {
				return []models.TraceEntry{
					complianceTrace("s", "initialize", "", "success", now),
					complianceTrace("s", "tools/call", "hardening_get_rules", "success", now+1),
					complianceTrace("s", "tools/call", "mem_context", "error", now+2),
				}
			},
			wantHardening: models.ToolSuccess, wantMemory: models.ToolFailed,
		},
		{
			name: "mem_context after another tool",
			entries: func(now int64) []models.TraceEntry {
				return []models.TraceEntry{
					complianceTrace("s", "initialize", "", "success", now),
					complianceTrace("s", "tools/call", "hardening_get_rules", "success", now+1),
					complianceTrace("s", "tools/call", "oracle_query", "success", now+2),
					complianceTrace("s", "tools/call", "mem_context", "success", now+3),
				}
			},
			wantHardening: models.ToolSuccess, wantMemory: models.ToolLate,
		},
		{
			name: "untraced tool name still counts as other tool",
			entries: func(now int64) []models.TraceEntry {
				return []models.TraceEntry{
					complianceTrace("s", "initialize", "", "success", now),
					complianceTrace("s", "tools/call", "[OMITTED]", "success", now+1),
					complianceTrace("s", "tools/call", "hardening_get_rules", "success", now+2),
					complianceTrace("s", "tools/call", "mem_context", "success", now+3),
				}
			},
			wantHardening: models.ToolLate, wantMemory: models.ToolLate,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestTraces(t, t.TempDir())
			now := s.now().UnixMilli()
			recordCompliance(t, s, tc.entries(now)...)
			rows := listCompliance(t, s, "")
			if len(rows) != 1 || rows[0].Status != models.ComplianceNotObserved ||
				rows[0].HardeningRules != tc.wantHardening || rows[0].MemContext != tc.wantMemory {
				t.Fatalf("rows: %+v", rows)
			}
		})
	}
}

func TestComplianceInsufficientWithoutObservedSessionStart(t *testing.T) {
	cases := map[string]func(now int64) []models.TraceEntry{
		"no initialize": func(now int64) []models.TraceEntry {
			return []models.TraceEntry{
				complianceTrace("s", "tools/call", "hardening_get_rules", "success", now),
				complianceTrace("s", "tools/call", "mem_context", "success", now+1),
			}
		},
		"failed initialize": func(now int64) []models.TraceEntry {
			return []models.TraceEntry{
				complianceTrace("s", "initialize", "", "error", now),
				complianceTrace("s", "tools/call", "hardening_get_rules", "success", now+1),
				complianceTrace("s", "tools/call", "mem_context", "success", now+2),
			}
		},
		"initialize not earliest": func(now int64) []models.TraceEntry {
			return []models.TraceEntry{
				complianceTrace("s", "tools/list", "", "success", now),
				complianceTrace("s", "initialize", "", "success", now+1),
				complianceTrace("s", "tools/call", "hardening_get_rules", "success", now+2),
				complianceTrace("s", "tools/call", "mem_context", "success", now+3),
			}
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			s := openTestTraces(t, t.TempDir())
			now := s.now().UnixMilli()
			recordCompliance(t, s, build(now)...)
			rows := listCompliance(t, s, "")
			if len(rows) != 1 || rows[0].Status != models.ComplianceInsufficient || rows[0].Reason == "" {
				t.Fatalf("rows: %+v", rows)
			}
		})
	}
}

func TestComplianceSessionGroupingAndProjectFilter(t *testing.T) {
	s := openTestTraces(t, t.TempDir())
	now := s.now().UnixMilli()
	entry := func(session, project, tool string, ts int64) models.TraceEntry {
		e := complianceTrace(session, "tools/call", tool, "success", ts)
		e.Project = project
		return e
	}
	recordCompliance(t, s,
		complianceTrace("alpha", "initialize", "", "success", now-200),
		entry("alpha", "Acme", "hardening_get_rules", now-190),
		entry("alpha", "Acme", "mem_context", now-180),
		complianceTrace("beta", "initialize", "", "success", now-100),
		entry("beta", "Other", "oracle_query", now-90),
		// Empty session id is not a session and is ignored.
		complianceTrace("", "tools/call", "hardening_get_rules", "success", now-80),
	)
	all := listCompliance(t, s, "")
	if len(all) != 2 || all[0].SessionID != "beta" || all[1].SessionID != "alpha" {
		t.Fatalf("all: %+v", all)
	}
	acme := listCompliance(t, s, "Acme")
	if len(acme) != 1 || acme[0].SessionID != "alpha" || acme[0].Status != models.ComplianceObserved {
		t.Fatalf("acme: %+v", acme)
	}
	if sub := listCompliance(t, s, "Acm"); len(sub) != 0 {
		t.Fatalf("project filter must be exact: %+v", sub)
	}
}
