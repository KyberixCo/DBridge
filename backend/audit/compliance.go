package audit

import (
	"encoding/json"
	"errors"
	"sort"

	"oramcp/backend/models"
)

const (
	complianceScanLimit   = 5000
	complianceSessionTail = 100
)

var requiredSessionStart = [2]string{"hardening_get_rules", "mem_context"}

// ListSessionCompliance derives, per recorded MCP session, whether the session
// start calls ran successfully before the first other tool call. It reads only
// the sanitized trace summaries of retained exchanges.
func (s *TraceStore) ListSessionCompliance(project string) ([]models.SessionCompliance, error) {
	rows, err := s.db.Query("SELECT summary"+visibleTraces+" ORDER BY id DESC LIMIT ?",
		s.now().UnixMilli(), traceDayMS, complianceScanLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []models.TraceEntry
	for rows.Next() {
		var summary []byte
		var e models.TraceEntry
		if err := rows.Scan(&summary); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(summary, &e); err != nil {
			return nil, errors.New("invalid trace summary")
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Scan back to chronological order per session.
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Timestamp != entries[j].Timestamp {
			return entries[i].Timestamp < entries[j].Timestamp
		}
		return entries[i].ID < entries[j].ID
	})
	grouped := map[string][]models.TraceEntry{}
	var order []string
	for _, e := range entries {
		if e.SessionID == "" {
			continue // no session identity: cannot be attributed to one session
		}
		if _, ok := grouped[e.SessionID]; !ok {
			order = append(order, e.SessionID)
		}
		grouped[e.SessionID] = append(grouped[e.SessionID], e)
	}
	out := make([]models.SessionCompliance, 0, len(order))
	for _, id := range order {
		sessionEntries := grouped[id]
		if project != "" {
			matched := false
			for _, e := range sessionEntries {
				if e.Project == project {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, evaluateCompliance(sessionEntries))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].LastAt != out[j].LastAt {
			return out[i].LastAt > out[j].LastAt
		}
		return out[i].SessionID > out[j].SessionID
	})
	if len(out) > complianceSessionTail {
		out = out[:complianceSessionTail]
	}
	return out, nil
}

func evaluateCompliance(entries []models.TraceEntry) models.SessionCompliance {
	first := entries[0]
	result := models.SessionCompliance{
		SessionID: first.SessionID,
		Transport: first.Transport,
		StartedAt: first.Timestamp,
		LastAt:    entries[len(entries)-1].Timestamp,
	}
	for _, e := range entries {
		if result.Agent == "" && e.Agent != "" {
			result.Agent = e.Agent
		}
	}
	firstOther := -1
	for i, e := range entries {
		if e.Method != "tools/call" {
			continue
		}
		if e.Tool != requiredSessionStart[0] && e.Tool != requiredSessionStart[1] {
			firstOther = i
			result.FirstOtherTool = e.Tool
			result.FirstOtherAt = e.Timestamp
			break
		}
	}
	if !(first.Method == "initialize" && first.Outcome == "success") {
		// Without the session's successful initialize as the first recorded
		// exchange, earlier calls may be missing (retention, tracing start).
		result.Status = models.ComplianceInsufficient
		result.Reason = "session start was not observed in traces"
		result.HardeningRules = toolState(entries, requiredSessionStart[0], firstOther)
		result.MemContext = toolState(entries, requiredSessionStart[1], firstOther)
		return result
	}
	result.HardeningRules = toolState(entries, requiredSessionStart[0], firstOther)
	result.MemContext = toolState(entries, requiredSessionStart[1], firstOther)
	if result.HardeningRules == models.ToolSuccess && result.MemContext == models.ToolSuccess {
		result.Status = models.ComplianceObserved
	} else {
		result.Status = models.ComplianceNotObserved
	}
	return result
}

// toolState reports the first successful call before the first other tool
// call, or why it is not satisfied.
func toolState(entries []models.TraceEntry, tool string, firstOther int) string {
	successBefore, successLater, failed := false, false, false
	for i, e := range entries {
		if e.Method != "tools/call" || e.Tool != tool {
			continue
		}
		if e.Outcome == "success" {
			if firstOther < 0 || i < firstOther {
				successBefore = true
			} else {
				successLater = true
			}
		} else if e.Outcome != "notification" {
			failed = true
		}
	}
	switch {
	case successBefore:
		return models.ToolSuccess
	case successLater:
		return models.ToolLate
	case failed:
		return models.ToolFailed
	default:
		return models.ToolMissing
	}
}
