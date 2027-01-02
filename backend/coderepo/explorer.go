package coderepo

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"oramcp/backend/codeintel"
)

// The read-only views the desktop app shows. Paths are repository-relative,
// and no error carries an absolute path.

const (
	maxSearchResults = 50
	maxListEntries   = 500
	maxRelations     = 100
	maxOmissions     = 200
	maxSourceBytes   = 16 << 10 // Per declaration.
	maxResponseBytes = 64 << 10 // Source in one response.
	impactDepth      = 3
)

var (
	// ErrDeclarationChanged reports a selected declaration that the current
	// snapshot no longer holds at that location.
	ErrDeclarationChanged = errors.New("the declaration moved or was removed; search again")
	errIndex              = errors.New("could not index the selected repository; check source readability and index limits")
)

// Declaration identifies one declaration by where it is, not only by name.
type Declaration struct {
	Path      string `json:"path"`
	Line      int    `json:"line"`
	Column    int    `json:"column"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Language  string `json:"language"`
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
	// Version is the content of the file it was read from. A selection made
	// on other content is refused, so that a homonym cannot take its place.
	Version string `json:"version"`
}

// Use is one occurrence. From is the declaration containing it and Target the
// proven destination; either is nil when unknown.
type Use struct {
	Path   string       `json:"path"`
	Line   int          `json:"line"`
	Column int          `json:"column"`
	Name   string       `json:"name"`
	Kind   string       `json:"kind"`
	Depth  int          `json:"depth,omitempty"`
	From   *Declaration `json:"from,omitempty"`
	Target *Declaration `json:"target,omitempty"`
}

// State says what the snapshot behind an answer is worth. Incomplete means an
// empty answer does not prove that there is nothing to find.
type State struct {
	RefreshedAt  string `json:"refreshedAt"`
	Stale        bool   `json:"stale"`
	Incomplete   bool   `json:"incomplete"`
	OmittedCount int    `json:"omittedCount"`
	PartialCount int    `json:"partialCount"`
}

// Status describes the selected repository and its index.
type Status struct {
	State
	Root         string                    `json:"root"`
	DurationMs   int64                     `json:"durationMs"`
	Files        int                       `json:"files"`
	Declarations int                       `json:"declarations"`
	References   int                       `json:"references"`
	Omissions    []codeintel.SkippedSource `json:"omissions"`
	Partial      []string                  `json:"partial"` // Parsed with errors.
	Failure      string                    `json:"failure,omitempty"`
}

// Listing is the content of one folder.
type Listing struct {
	State
	Folder    string                `json:"folder"`
	Entries   []codeintel.FileEntry `json:"entries"`
	Truncated bool                  `json:"truncated"`
}

// SourcedDeclaration is a declaration with its current code, when readable.
type SourcedDeclaration struct {
	Declaration     Declaration `json:"declaration"`
	Source          string      `json:"source,omitempty"`
	SourceTruncated bool        `json:"sourceTruncated,omitempty"`
}

// Results answers a search or a file outline.
type Results struct {
	State
	Declarations []SourcedDeclaration `json:"declarations"`
	Truncated    bool                 `json:"truncated"`
}

// Detail is one declaration with its relations.
type Detail struct {
	State
	SourcedDeclaration
	References         []Use `json:"references"`
	UnprovenReferences []Use `json:"unprovenReferences"`
	Callers            []Use `json:"callers"`
	UnprovenCallers    []Use `json:"unprovenCallers"`
	Calls              []Use `json:"calls"`
	UnresolvedCalls    []Use `json:"unresolvedCalls"`
	Impact             []Use `json:"impact"`
	Truncated          bool  `json:"truncated"`
}

// view runs read over the current snapshot of one selection.
func (s *Session) view(ctx context.Context, id uint64, read func(*Repository, Snapshot, State) error) error {
	return s.Do(ctx, id, func(ctx context.Context, repository *Repository) error {
		snapshot, err := repository.Snapshot(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errIndex
		}
		counts := snapshot.Index.Counts()
		return read(repository, snapshot, State{
			RefreshedAt: snapshot.RefreshedAt.UTC().Format(time.RFC3339),
			Stale:       snapshot.Stale, Incomplete: snapshot.Stale || counts.Omitted+counts.Partial > 0,
			OmittedCount: counts.Omitted, PartialCount: counts.Partial,
		})
	})
}

// Status refreshes and reports the selected repository.
func (s *Session) Status(ctx context.Context, id uint64) (Status, error) {
	var out Status
	err := s.view(ctx, id, func(repository *Repository, snapshot Snapshot, state State) error {
		counts := snapshot.Index.Counts()
		omissions := append([]codeintel.SkippedSource{}, snapshot.Index.SkippedSources()...)
		partial := append([]string{}, snapshot.Index.Partial()...)
		out = Status{
			Partial: partial[:min(len(partial), maxOmissions)],
			State:   state, Root: repository.Path(), DurationMs: snapshot.Duration.Milliseconds(),
			Files: counts.Files, Declarations: counts.Declarations, References: counts.References,
			Omissions: omissions[:min(len(omissions), maxOmissions)],
		}
		if snapshot.Stale {
			out.Failure = errIndex.Error()
		}
		return nil
	})
	return out, err
}

func relative(path string) error {
	if path != "" && (path == "." || !fs.ValidPath(path)) {
		return fmt.Errorf("path must be relative to the repository")
	}
	return nil
}

// Files lists one folder of the indexed sources.
func (s *Session) Files(ctx context.Context, id uint64, folder string) (Listing, error) {
	var out Listing
	if err := relative(folder); err != nil {
		return out, err
	}
	err := s.view(ctx, id, func(_ *Repository, snapshot Snapshot, state State) error {
		entries := snapshot.Index.List(folder)
		out = Listing{State: state, Folder: folder, Entries: entries[:min(len(entries), maxListEntries)], Truncated: len(entries) > maxListEntries}
		return nil
	})
	return out, err
}

// Outline returns the declarations of one indexed file.
func (s *Session) Outline(ctx context.Context, id uint64, file string) (Results, error) {
	var out Results
	if err := relative(file); err != nil {
		return out, err
	}
	err := s.view(ctx, id, func(repository *Repository, snapshot Snapshot, state State) error {
		symbols := snapshot.Index.Declarations(file)
		out = results(repository, snapshot, state, symbols[:min(len(symbols), maxListEntries)], len(symbols) > maxListEntries)
		return nil
	})
	return out, err
}

// Search finds declarations by symbol name or word.
func (s *Session) Search(ctx context.Context, id uint64, query string) (Results, error) {
	var out Results
	if len(query) > 4096 {
		return out, fmt.Errorf("query exceeds the size limit")
	}
	err := s.view(ctx, id, func(repository *Repository, snapshot Snapshot, state State) error {
		symbols, truncated := snapshot.Index.Search(query, maxSearchResults)
		out = results(repository, snapshot, state, symbols, truncated)
		return nil
	})
	return out, err
}

func results(repository *Repository, snapshot Snapshot, state State, symbols []codeintel.Symbol, truncated bool) Results {
	out := Results{State: state, Declarations: make([]SourcedDeclaration, 0, len(symbols)), Truncated: truncated}
	budget := maxResponseBytes
	for _, symbol := range symbols {
		entry := sourced(repository, snapshot.Index, symbol, budget)
		budget -= len(entry.Source)
		out.Declarations = append(out.Declarations, entry)
	}
	return out
}

func sourced(repository *Repository, index *codeintel.Index, symbol codeintel.Symbol, budget int) SourcedDeclaration {
	out := SourcedDeclaration{Declaration: *declaration(index, &symbol)}
	if budget <= 0 {
		out.SourceTruncated = true
		return out
	}
	if text, truncated, ok := repository.Source(index, symbol, min(budget, maxSourceBytes)); ok {
		out.Source, out.SourceTruncated = text, truncated
	}
	return out
}

// Declaration returns the relations of the declaration selected earlier. It
// answers ErrDeclarationChanged rather than pick another one with the name.
func (s *Session) Declaration(ctx context.Context, id uint64, selected Declaration) (Detail, error) {
	var out Detail
	err := s.view(ctx, id, func(repository *Repository, snapshot Snapshot, state State) error {
		index := snapshot.Index
		symbol, found := index.Declaration(codeintel.Location{Path: selected.Path, Line: selected.Line, Column: selected.Column})
		if !found || symbol.Name != selected.Name || symbol.Kind != selected.Kind ||
			index.Version(symbol.Path) != selected.Version {
			return ErrDeclarationChanged
		}
		relations := index.Relations(symbol, impactDepth)
		out = Detail{State: state, SourcedDeclaration: sourced(repository, index, symbol, maxSourceBytes), Truncated: relations.Impact.Truncated}
		reference := func(r codeintel.Reference) Use {
			return Use{Path: r.Path, Line: r.Line, Column: r.Column, Name: r.Name, Kind: r.Kind, Target: declaration(index, r.Target)}
		}
		caller := func(c codeintel.Caller) Use {
			use := reference(c.Reference)
			use.From = declaration(index, c.From)
			return use
		}
		out.References = uses(relations.References, reference, &out.Truncated)
		out.UnprovenReferences = uses(relations.UnprovenReferences, reference, &out.Truncated)
		out.Callers = uses(relations.Callers, caller, &out.Truncated)
		out.UnprovenCallers = uses(relations.UnprovenCallers, caller, &out.Truncated)
		out.Calls = uses(relations.Calls, reference, &out.Truncated)
		out.UnresolvedCalls = uses(relations.UnresolvedCalls, reference, &out.Truncated)
		out.Impact = uses(relations.Impact.Steps, func(step codeintel.ImpactStep) Use {
			return Use{
				Path: step.Site.Path, Line: step.Site.Line, Column: step.Site.Column, Depth: step.Depth,
				From: declaration(index, step.From), Target: declaration(index, step.Target),
			}
		}, &out.Truncated)
		return nil
	})
	return out, err
}

func uses[T any](rows []T, convert func(T) Use, truncated *bool) []Use {
	*truncated = *truncated || len(rows) > maxRelations
	rows = rows[:min(len(rows), maxRelations)]
	out := make([]Use, len(rows))
	for n, row := range rows {
		out[n] = convert(row)
	}
	return out
}

func declaration(index *codeintel.Index, symbol *codeintel.Symbol) *Declaration {
	if symbol == nil {
		return nil
	}
	return &Declaration{
		Path: symbol.Path, Line: symbol.Line, Column: symbol.Column, Name: symbol.Name, Kind: symbol.Kind,
		Language: symbol.Language, StartLine: symbol.StartLine, EndLine: symbol.EndLine,
		Version: index.Version(symbol.Path),
	}
}
