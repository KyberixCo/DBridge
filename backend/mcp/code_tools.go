package mcp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"oramcp/backend/codeintel"
	"oramcp/backend/repocheck"
)

const (
	codeDefaultLimit = 25
	codeMaxLimit     = 100
	codeMaxNameBytes = 4096
	codeMaxOmissions = 25
)

type codeRepository struct {
	root  *os.Root
	index *codeintel.RepositoryIndex
}

// ConfigureCodeRepository opts in to a single, operator-selected Git root.
// Call it before starting the dedicated STDIO transport.
func (s *MCPServer) ConfigureCodeRepository(path string) error {
	if s.inspectionProfile != nil || s.codeRepository != nil {
		return fmt.Errorf("code repository cannot be set in inspection mode or configured twice")
	}
	if !filepath.IsAbs(path) {
		return fmt.Errorf("code root must be an absolute Git repository path")
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("resolve code root: %w", err)
	}
	home, _ := os.UserHomeDir()
	home, _ = filepath.EvalSymlinks(home)
	if canonical == filepath.Dir(canonical) || (home != "" && strings.EqualFold(canonical, home)) {
		return fmt.Errorf("code root must not be a home or filesystem root")
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return fmt.Errorf("open code root: %w", err)
	}
	marker, err := root.Lstat(".git")
	if err != nil || (!marker.IsDir() && !marker.Mode().IsRegular()) {
		root.Close()
		return fmt.Errorf("code root must be the root of a Git repository or worktree")
	}
	// A marker alone is not a Git repository. Use the existing local
	// no-fetch Git resolution, then require an exact match (not an ancestor).
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	repo, err := repocheck.OpenRepository(ctx, canonical)
	if err != nil {
		root.Close()
		return fmt.Errorf("validate code root (local Git required): %w", err)
	}
	if repo.Root != canonical && !(runtime.GOOS == "windows" && strings.EqualFold(repo.Root, canonical)) {
		root.Close()
		return fmt.Errorf("code root must match the Git worktree root")
	}
	pinned, pinErr := root.Stat(".")
	current, pathErr := os.Stat(canonical)
	if pinErr != nil || pathErr != nil || !os.SameFile(pinned, current) {
		root.Close()
		return fmt.Errorf("code root changed during validation")
	}
	s.codeRepository = &codeRepository{root: root, index: codeintel.NewRepositoryIndex(root.FS())}
	return nil
}

// CloseCodeRepository releases the root after the transport stops.
func (s *MCPServer) CloseCodeRepository() {
	if s.codeRepository != nil {
		_ = s.codeRepository.root.Close()
	}
}

func (s *MCPServer) codeToolsAvailable() bool {
	return s.codeRepository != nil && s.inspectionProfile == nil
}

func (s *MCPServer) codeTools() []ToolDefinition {
	if !s.codeToolsAvailable() {
		return nil
	}
	definition := func(name, title, description, argument string) ToolDefinition {
		return ToolDefinition{
			Name: name, Title: title, Description: description,
			Annotations: &ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true},
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name":  str(argument),
					"limit": integer("Maximum results (default 25, max 100)", 1, codeMaxLimit),
				},
				"required": []string{"name"},
			},
		}
	}
	return []ToolDefinition{
		definition("code_symbols", "Find code declarations", "Find declarations in the operator-selected local repository by exact name.", "Declaration name"),
		definition("code_references", "Find code references", "Find syntactic references to an exact name in the operator-selected local repository. Supported Java and JavaScript matches include the uniquely resolved declaration as target.", "Exact reference name"),
		definition("code_calls", "Find outgoing calls", "Find calls inside a named routine in the operator-selected local repository. Supported Java and JavaScript matches include an optional target declaration.", "Exact caller name"),
	}
}

func isCodeTool(name string) bool {
	switch name {
	case "code_symbols", "code_references", "code_calls":
		return true
	}
	return false
}

func (s *MCPServer) callCodeTool(ctx context.Context, tool string, args map[string]interface{}) (string, bool) {
	name := args["name"].(string) // validated against the tool schema
	if len(name) > codeMaxNameBytes {
		return "name exceeds the code query size limit", true
	}
	limit := codeDefaultLimit
	if n, ok := args["limit"].(float64); ok {
		limit = int(n)
	}
	index, err := s.codeRepository.index.Refresh(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err().Error(), true
		}
		// Do not return absolute/root paths or raw parser/OS errors to clients.
		return "could not index the selected repository; check source readability and index limits", true
	}

	var matches interface{}
	var truncated bool
	switch tool {
	case "code_symbols":
		matches, truncated = codeRows(index.Symbols(name), limit)
	case "code_references":
		matches, truncated = codeRows(index.References(name), limit)
	case "code_calls":
		matches, truncated = codeRows(index.Calls(name), limit)
	}
	omissions := index.SkippedSources()
	return toJSON(struct {
		Matches      interface{}               `json:"matches"`
		Truncated    bool                      `json:"truncated"`
		OmittedCount int                       `json:"omittedCount"`
		Omissions    []codeintel.SkippedSource `json:"omissions,omitempty"`
	}{matches, truncated, len(omissions), omissions[:min(len(omissions), codeMaxOmissions)]}), false
}

func codeRows[T any](rows []T, limit int) ([]T, bool) {
	return rows[:min(len(rows), limit)], len(rows) > limit
}
