// Package codeintel builds local, read-only source indexes. It does not execute
// source files or resolve a caller-supplied path to a filesystem.
package codeintel

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

const (
	maxFileBytes  = 1 << 20
	maxIndexBytes = 32 << 20
	maxEntries    = 50_000
)

// Location is relative to the indexed repository. Lines and columns are 1-based;
// columns count bytes.
type Location struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Symbol is a declaration extracted from source.
type Symbol struct {
	Location
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Language string `json:"language"`
}

// Reference is a syntactic occurrence, not a claim that a particular
// declaration is its target. Caller is set for calls inside a named routine.
type Reference struct {
	Location
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Caller string `json:"caller,omitempty"`
}

type extract func(string, []byte) ([]Symbol, []Reference)

// Index is one immutable snapshot of source. It retains extracted metadata,
// not source contents.
type Index struct {
	symbols    []Symbol
	references []Reference
}

// Build indexes supported regular files from repository. The filesystem must
// already be confined by its owner; Build does not follow directory symlinks.
func Build(ctx context.Context, repository fs.FS) (*Index, error) {
	index := &Index{}
	var entries, totalBytes int
	err := fs.WalkDir(repository, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		entries++
		if entries > maxEntries {
			return fmt.Errorf("source index exceeds %d directory entries", maxEntries)
		}
		if entry.IsDir() {
			if name != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor" || entry.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		parse := parserFor(name)
		if parse == nil || !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), ".") {
			return nil
		}
		content, err := readSource(repository, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		totalBytes += len(content)
		if totalBytes > maxIndexBytes {
			return fmt.Errorf("source index exceeds %d bytes", maxIndexBytes)
		}
		if len(content) > maxFileBytes {
			return nil
		}
		symbols, refs := parse(name, content)
		index.symbols = append(index.symbols, symbols...)
		index.references = append(index.references, refs...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return index, nil
}

func readSource(repository fs.FS, name string) ([]byte, error) {
	f, err := repository.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxFileBytes+1))
}

func parserFor(name string) extract {
	if path.Ext(name) == ".go" {
		return extractGo
	}
	return nil
}

// Symbols returns declarations matching an exact name.
func (i *Index) Symbols(name string) []Symbol {
	out := []Symbol{}
	for _, symbol := range i.symbols {
		if symbol.Name == name {
			out = append(out, symbol)
		}
	}
	return out
}

// References returns syntactic occurrences of a name.
func (i *Index) References(name string) []Reference {
	return i.filterReferences(func(r Reference) bool { return r.Name == name })
}

// Calls returns call expressions within a named routine.
func (i *Index) Calls(caller string) []Reference {
	return i.filterReferences(func(r Reference) bool { return r.Kind == "call" && r.Caller == caller })
}

func (i *Index) filterReferences(match func(Reference) bool) []Reference {
	out := []Reference{}
	for _, ref := range i.references {
		if match(ref) {
			out = append(out, ref)
		}
	}
	return out
}
