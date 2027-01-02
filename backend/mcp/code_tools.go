package mcp

import (
	"context"
	"fmt"

	"oramcp/backend/codeintel"
	"oramcp/backend/coderepo"
)

const (
	codeDefaultLimit = 25
	codeMaxLimit     = 100
	codeMaxNameBytes = 4096
	codeMaxOmissions = 25

	codeDefaultDepth     = 3
	codeMaxSourceBytes   = 16 << 10 // Per declaration.
	codeMaxResponseBytes = 64 << 10 // Source in one response.
)

// ConfigureCodeRepository opts in to a single, operator-selected Git root.
// Call it before starting the dedicated STDIO transport.
func (s *MCPServer) ConfigureCodeRepository(path string) error {
	if s.inspectionProfile != nil || s.codeRepository != nil {
		return fmt.Errorf("code repository cannot be set in inspection mode or configured twice")
	}
	repository, err := coderepo.Open(context.Background(), path)
	if err != nil {
		return err
	}
	s.codeRepository = repository
	return nil
}

// CloseCodeRepository releases the root after the transport stops.
func (s *MCPServer) CloseCodeRepository() {
	if s.codeRepository != nil {
		_ = s.codeRepository.Close()
	}
}

func (s *MCPServer) codeToolsAvailable() bool {
	return s.codeRepository != nil && s.inspectionProfile == nil
}

func (s *MCPServer) codeTools() []ToolDefinition {
	if !s.codeToolsAvailable() {
		return nil
	}
	definition := func(name, title, description, argument, value string, extra map[string]interface{}) ToolDefinition {
		properties := map[string]interface{}{argument: str(value)}
		for key, schema := range extra {
			properties[key] = schema
		}
		return ToolDefinition{
			Name: name, Title: title, Description: description,
			Annotations: &ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true},
			InputSchema: map[string]interface{}{
				"type": "object", "properties": properties, "required": []string{argument},
			},
		}
	}
	limit := integer("Maximum results (default 25, max 100)", 1, codeMaxLimit)
	limited := map[string]interface{}{"limit": limit}
	return []ToolDefinition{
		definition("code_explore", "Explore code", "Start here. Name symbols or words and get their declarations with current source, their callers, what they call, and the call paths among them, from the operator-selected local repository.", "query", "Symbol names or words", nil),
		definition("code_symbols", "Find code declarations", "Find declarations in the operator-selected local repository by exact name, optionally with their current source.", "name", "Declaration name",
			map[string]interface{}{"limit": limit, "source": boolean("Include each declaration's source")}),
		definition("code_references", "Find code references", "Find syntactic references to an exact name in the operator-selected local repository. A match includes target only when source alone proves a unique declaration.", "name", "Exact reference name", limited),
		definition("code_calls", "Find outgoing calls", "Find calls inside a named routine in the operator-selected local repository. A match includes target only when source alone proves a unique declaration.", "name", "Exact caller name", limited),
		definition("code_callers", "Find callers", "Find who calls a name in the operator-selected local repository, with the calling declaration. A match without target is a same-named call whose destination is unknown.", "name", "Called declaration name", limited),
		definition("code_impact", "Assess change impact", "Follow proven calls upwards to list what transitively uses a declaration. Same-named calls with unknown destinations are listed separately and not followed, so an empty result does not prove a change is safe.", "name", "Declaration name",
			map[string]interface{}{"limit": limit, "depth": integer("Levels of callers to follow (default 3, max 5)", 1, codeintel.MaxImpactDepth)}),
	}
}

func isCodeTool(name string) bool {
	switch name {
	case "code_symbols", "code_references", "code_calls", "code_callers", "code_impact", "code_explore":
		return true
	}
	return false
}

func (s *MCPServer) callCodeTool(ctx context.Context, tool string, args map[string]interface{}) (string, bool) {
	key := "name"
	if tool == "code_explore" {
		key = "query"
	}
	name := args[key].(string) // validated against the tool schema
	if len(name) > codeMaxNameBytes {
		return "name exceeds the code query size limit", true
	}
	limit := codeDefaultLimit
	if n, ok := args["limit"].(float64); ok {
		limit = int(n)
	}
	index, err := s.codeRepository.Refresh(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err().Error(), true
		}
		// Do not return absolute/root paths or raw parser/OS errors to clients.
		return "could not index the selected repository; check source readability and index limits", true
	}

	omissions := index.SkippedSources()
	report := codeReport{OmittedCount: len(omissions), Omissions: omissions[:min(len(omissions), codeMaxOmissions)]}
	sources := &codeSources{repository: s.codeRepository, index: index, budget: codeMaxResponseBytes}

	switch tool {
	case "code_symbols":
		rows, truncated := codeRows(index.Symbols(name), limit)
		if withSource, _ := args["source"].(bool); withSource {
			out := make([]codeDeclaration, len(rows))
			for n, row := range rows {
				out[n] = sources.declaration(row)
			}
			return report.matches(out, truncated), false
		}
		return report.matches(rows, truncated), false
	case "code_references":
		return report.matches(codeRows(index.References(name), limit)), false
	case "code_calls":
		return report.matches(codeRows(index.Calls(name), limit)), false
	case "code_callers":
		return report.matches(codeRows(index.Callers(name), limit)), false
	case "code_impact":
		depth := codeDefaultDepth
		if n, ok := args["depth"].(float64); ok {
			depth = int(n)
		}
		impact := index.Impact(name, depth)
		var stepsCut, unprovenCut bool
		impact.Steps, stepsCut = codeRows(impact.Steps, limit)
		impact.Unproven, unprovenCut = codeRows(impact.Unproven, limit)
		impact.Truncated = impact.Truncated || stepsCut || unprovenCut
		return toJSON(struct {
			codeintel.Impact
			codeReport
		}{impact, report}), false
	default:
		explored := index.Explore(name)
		type entry struct {
			codeDeclaration
			Callers []codeintel.Caller `json:"callers"`
			Calls   []codeintel.Symbol `json:"calls"`
		}
		declarations := make([]entry, len(explored.Declarations))
		for n, found := range explored.Declarations {
			declarations[n] = entry{sources.declaration(found.Symbol), found.Callers, found.Calls}
		}
		return toJSON(struct {
			Declarations []entry              `json:"declarations"`
			Paths        [][]codeintel.Symbol `json:"paths"`
			Truncated    bool                 `json:"truncated"`
			codeReport
		}{declarations, explored.Paths, explored.Truncated, report}), false
	}
}

// codeReport states which sources the snapshot could not include.
type codeReport struct {
	OmittedCount int                       `json:"omittedCount"`
	Omissions    []codeintel.SkippedSource `json:"omissions,omitempty"`
}

func (r codeReport) matches(rows interface{}, truncated bool) string {
	return toJSON(struct {
		Matches   interface{} `json:"matches"`
		Truncated bool        `json:"truncated"`
		codeReport
	}{rows, truncated, r})
}

type codeDeclaration struct {
	codeintel.Symbol
	Source          string `json:"source,omitempty"`
	SourceTruncated bool   `json:"sourceTruncated,omitempty"`
}

// codeSources reads declaration sources within one response budget.
type codeSources struct {
	repository *coderepo.Repository
	index      *codeintel.Index
	budget     int
}

func (c *codeSources) declaration(symbol codeintel.Symbol) codeDeclaration {
	out := codeDeclaration{Symbol: symbol}
	if c.budget <= 0 {
		out.SourceTruncated = true
		return out
	}
	text, truncated, ok := c.repository.Source(c.index, symbol, min(c.budget, codeMaxSourceBytes))
	if ok {
		out.Source, out.SourceTruncated = text, truncated
		c.budget -= len(text)
	}
	return out
}

func codeRows[T any](rows []T, limit int) ([]T, bool) {
	return rows[:min(len(rows), limit)], len(rows) > limit
}
