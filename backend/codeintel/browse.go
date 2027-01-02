package codeintel

import (
	"encoding/hex"
	"slices"
	"strings"
)

// partialKind carries through the parse cache that a file parsed with errors.
const partialKind = "internal-partial-analysis"

// Partial returns the indexed files whose declarations or destinations may be
// incomplete because the parser could not read them whole.
func (i *Index) Partial() []string { return slices.Clone(i.partial) }

// Counts summarizes a snapshot. Omitted sources are not counted in Files.
type Counts struct {
	Files, Declarations, References, Omitted, Partial int
}

// Counts reports how much of the repository the snapshot holds.
func (i *Index) Counts() Counts {
	return Counts{len(i.digests), len(i.symbols), len(i.references), len(i.skipped), len(i.partial)}
}

// FileEntry is one immediate child of a listed folder.
type FileEntry struct {
	Path         string `json:"path"`
	Directory    bool   `json:"directory,omitempty"`
	Files        int    `json:"files,omitempty"` // Below a directory.
	Declarations int    `json:"declarations,omitempty"`
	Omitted      string `json:"omitted,omitempty"` // Why the file was not analyzed.
	Partial      bool   `json:"partial,omitempty"` // Analyzed with parse errors.
}

// List returns the folders and then the sources directly below folder, which is
// repository-relative and empty for the root. It only reads the snapshot.
func (i *Index) List(folder string) []FileEntry {
	prefix := ""
	if folder != "" {
		prefix = folder + "/"
	}
	declared := map[string]int{}
	for _, symbol := range i.symbols {
		declared[symbol.Path]++
	}
	directories, files := map[string]int{}, []FileEntry{}
	add := func(name, omitted string) {
		rest, found := strings.CutPrefix(name, prefix)
		if !found {
			return
		}
		if child, _, nested := strings.Cut(rest, "/"); nested {
			directories[prefix+child]++
			return
		}
		files = append(files, FileEntry{Path: name, Declarations: declared[name], Omitted: omitted, Partial: slices.Contains(i.partial, name)})
	}
	for name := range i.digests {
		add(name, "")
	}
	for _, skipped := range i.skipped {
		add(skipped.Path, skipped.Reason)
	}
	out := []FileEntry{}
	for name, count := range directories {
		out = append(out, FileEntry{Path: name, Directory: true, Files: count})
	}
	byPath := func(a, b FileEntry) int { return strings.Compare(a.Path, b.Path) }
	slices.SortFunc(out, byPath)
	slices.SortFunc(files, byPath)
	return append(out, files...)
}

// Declarations returns what a file declares, in source order.
func (i *Index) Declarations(file string) []Symbol {
	out := []Symbol{}
	for _, symbol := range i.symbols {
		if symbol.Path == file {
			out = append(out, symbol)
		}
	}
	slices.SortStableFunc(out, func(a, b Symbol) int { return a.Line - b.Line })
	return out
}

// Declaration returns the declaration at exactly this location.
func (i *Index) Declaration(at Location) (Symbol, bool) { return i.declarationAt(at) }

// Search returns the declarations a query names, like Explore, up to limit.
func (i *Index) Search(query string, limit int) ([]Symbol, bool) {
	return i.selectDeclarations(query, limit)
}

// Version identifies the content a file had in this snapshot.
func (i *Index) Version(file string) string {
	digest := i.digests[file]
	return hex.EncodeToString(digest[:])
}

// Relations is everything the snapshot knows about one declaration. Proven
// relations are kept apart from same-named uses with an unknown destination.
type Relations struct {
	References         []Reference
	UnprovenReferences []Reference
	Callers            []Caller
	UnprovenCallers    []Caller
	Calls              []Reference
	UnresolvedCalls    []Reference
	Impact             Impact
}

// Relations follows the identity of symbol, so that same-named declarations do
// not share proven relations.
func (i *Index) Relations(symbol Symbol, depth int) Relations {
	var out Relations
	for _, ref := range i.filterReferences(func(Reference) bool { return true }) {
		switch {
		case ref.Target != nil && ref.Target.Location == symbol.Location:
			out.References = append(out.References, ref)
		case ref.Target == nil && mayName(ref.Name, symbol.Name):
			out.UnprovenReferences = append(out.UnprovenReferences, ref)
		}
	}
	from := i.enclosing()
	for _, ref := range i.uses() {
		caller := from(ref)
		switch {
		case ref.Target != nil && ref.Target.Location == symbol.Location:
			out.Callers = append(out.Callers, Caller{Reference: ref, From: caller})
		case ref.Target == nil && mayName(ref.Name, symbol.Name):
			out.UnprovenCallers = append(out.UnprovenCallers, Caller{Reference: ref, From: caller})
		}
		if caller != nil && caller.Location == symbol.Location {
			if ref.Target != nil {
				out.Calls = append(out.Calls, ref)
			} else {
				out.UnresolvedCalls = append(out.UnresolvedCalls, ref)
			}
		}
	}
	out.Impact = i.impact(symbol.Name, depth, func(s Symbol) bool { return s.Location == symbol.Location })
	return out
}
