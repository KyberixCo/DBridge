package main

import (
	"path/filepath"
	"testing"
)

func TestStdioCodeRootOption(t *testing.T) {
	root := t.TempDir()
	opts, err := parseStdioOptions([]string{"--mcp", "--code-root", root})
	if err != nil || opts.codeRoot != root {
		t.Fatalf("code root option: %+v, %v", opts, err)
	}
	for _, args := range [][]string{
		{"--mcp", "--inspect", "--code-root", root},
		{"--mcp", "--code-root", filepath.Base(root)},
		{"--mcp", "--code-root="},
	} {
		if _, err := parseStdioOptions(args); err == nil {
			t.Fatalf("accepted unsafe code root option %v", args)
		}
	}
}
