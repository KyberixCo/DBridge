package codeintel

import (
	"slices"
	"sort"
	"strings"
	"unicode"
)

const (
	// MaxImpactDepth bounds how far Impact follows callers.
	MaxImpactDepth     = 5
	maxImpactSteps     = 500
	maxExploreWords    = 24
	maxExploreResults  = 8
	maxExploreNeighbor = 10
)

// Caller is one use of a name, with the declaration that contains it.
type Caller struct {
	Reference
	From *Symbol `json:"from,omitempty"`
}

// ImpactStep is one proven use on the way up from the requested declaration.
type ImpactStep struct {
	Depth  int      `json:"depth"`
	Site   Location `json:"site"`
	From   *Symbol  `json:"from,omitempty"`
	Target *Symbol  `json:"target"`
}

// Impact lists proven transitive users, and the same-named calls whose
// destination is unknown and therefore was not followed.
type Impact struct {
	Steps     []ImpactStep `json:"steps"`
	Unproven  []Caller     `json:"unproven"`
	Truncated bool         `json:"truncated"`
}

// ExploreEntry is one declaration with its direct neighbors.
type ExploreEntry struct {
	Symbol
	Callers []Caller `json:"callers"`
	Calls   []Symbol `json:"calls"`
}

// Exploration answers one question about several declarations at once.
type Exploration struct {
	Declarations []ExploreEntry `json:"declarations"`
	Paths        [][]Symbol     `json:"paths"`
	Truncated    bool           `json:"truncated"`
}

// uses returns every call and SQL relation with its destination filled in.
func (i *Index) uses() []Reference {
	return i.filterReferences(func(r Reference) bool { return r.Kind == "call" || r.Kind == "relation" })
}

// enclosing finds the declaration named as the caller of each use.
func (i *Index) enclosing() func(Reference) *Symbol {
	named := map[[2]string][]int{}
	for n, symbol := range i.symbols {
		key := [2]string{symbol.Path, symbol.Name}
		named[key] = append(named[key], n)
	}
	for _, list := range named {
		slices.SortStableFunc(list, func(a, b int) int { return i.symbols[a].Line - i.symbols[b].Line })
	}
	return func(ref Reference) *Symbol {
		list := named[[2]string{ref.Path, ref.Caller}]
		// The innermost is the last one starting at or above the use that
		// still contains it.
		after := sort.Search(len(list), func(n int) bool { return i.symbols[list[n]].Line > ref.Line })
		for n := after - 1; n >= 0; n-- {
			if symbol := i.symbols[list[n]]; ref.Line <= symbol.EndLine {
				return &symbol
			}
		}
		return nil
	}
}

// mayName reports that a written name could mean name: exactly, or as the last
// part of a qualified call such as obj.name.
func mayName(written, name string) bool {
	return written == name || strings.HasSuffix(written, "."+name)
}

func matchesUse(ref Reference, name string) bool {
	return mayName(ref.Name, name) || ref.Target != nil && ref.Target.Name == name
}

// Callers returns who uses a name, whether or not the destination is proven.
func (i *Index) Callers(name string) []Caller {
	from := i.enclosing()
	out := []Caller{}
	for _, ref := range i.uses() {
		if matchesUse(ref, name) {
			out = append(out, Caller{Reference: ref, From: from(ref)})
		}
	}
	return out
}

// Impact walks proven uses upwards from the declarations named name.
func (i *Index) Impact(name string, depth int) Impact {
	return i.impact(name, depth, func(s Symbol) bool { return s.Name == name })
}

// impact starts at the declarations seed accepts. name selects the unproven uses.
func (i *Index) impact(name string, depth int, seed func(Symbol) bool) Impact {
	depth = min(max(depth, 1), MaxImpactDepth)
	result := Impact{Steps: []ImpactStep{}, Unproven: []Caller{}}
	from := i.enclosing()
	users := map[Location][]Reference{}
	for _, ref := range i.uses() {
		switch {
		case ref.Target != nil:
			users[ref.Target.Location] = append(users[ref.Target.Location], ref)
		case mayName(ref.Name, name):
			result.Unproven = append(result.Unproven, Caller{Reference: ref, From: from(ref)})
		}
	}
	seen := map[Location]bool{}
	var frontier []Location
	for _, symbol := range i.symbols {
		if seed(symbol) {
			seen[symbol.Location] = true
			frontier = append(frontier, symbol.Location)
		}
	}
	for level := 1; level <= depth && len(frontier) > 0; level++ {
		var next []Location
		for _, at := range frontier {
			for _, ref := range users[at] {
				if len(result.Steps) == maxImpactSteps {
					result.Truncated = true
					return result
				}
				caller := from(ref)
				result.Steps = append(result.Steps, ImpactStep{Depth: level, Site: ref.Location, From: caller, Target: ref.Target})
				if caller != nil && !seen[caller.Location] {
					seen[caller.Location] = true
					next = append(next, caller.Location)
				}
			}
		}
		frontier = next
	}
	return result
}

// Explore picks the declarations a query names and reports their neighbors and
// the proven call paths among them.
func (i *Index) Explore(query string) Exploration {
	result := Exploration{Declarations: []ExploreEntry{}, Paths: [][]Symbol{}}
	selected, truncated := i.selectDeclarations(query, maxExploreResults)
	result.Truncated = truncated
	from := i.enclosing()
	uses := i.uses()
	calls := map[Location][]Symbol{}
	linked := map[[2]Location]bool{}
	for _, ref := range uses {
		if caller := from(ref); caller != nil && ref.Target != nil && !linked[[2]Location{caller.Location, ref.Target.Location}] {
			linked[[2]Location{caller.Location, ref.Target.Location}] = true
			calls[caller.Location] = append(calls[caller.Location], *ref.Target)
		}
	}
	for _, symbol := range selected {
		entry := ExploreEntry{Symbol: symbol, Callers: []Caller{}, Calls: []Symbol{}}
		for _, ref := range uses {
			// A use proven to reach another declaration is not a caller.
			if ref.Target != nil && ref.Target.Location != symbol.Location ||
				ref.Target == nil && !mayName(ref.Name, symbol.Name) {
				continue
			}
			if len(entry.Callers) == maxExploreNeighbor {
				result.Truncated = true
				break
			}
			entry.Callers = append(entry.Callers, Caller{Reference: ref, From: from(ref)})
		}
		out := calls[symbol.Location]
		result.Truncated = result.Truncated || len(out) > maxExploreNeighbor
		entry.Calls = append(entry.Calls, out[:min(len(out), maxExploreNeighbor)]...)
		result.Declarations = append(result.Declarations, entry)
	}
	for _, start := range selected {
		for _, goal := range selected {
			if path := callPath(calls, start, goal); path != nil {
				result.Paths = append(result.Paths, path)
			}
		}
	}
	return result
}

// selectDeclarations matches each word exactly, and by substring only when no
// declaration has that exact name.
func (i *Index) selectDeclarations(query string, limit int) ([]Symbol, bool) {
	words := strings.FieldsFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-.$#", r)
	})
	truncated := len(words) > maxExploreWords
	words = words[:min(len(words), maxExploreWords)]
	var exact, partial []Symbol
	taken := map[Location]bool{}
	add := func(list *[]Symbol, symbol Symbol) {
		if !taken[symbol.Location] {
			taken[symbol.Location] = true
			*list = append(*list, symbol)
		}
	}
	var unmatched []string
	for _, word := range words {
		word = strings.Trim(word, ".-")
		if word == "" {
			continue
		}
		found := false
		for _, symbol := range i.symbols {
			if symbol.Name == word {
				found = true
				add(&exact, symbol)
			}
		}
		if !found && len(word) >= 3 {
			unmatched = append(unmatched, strings.ToLower(word))
		}
	}
	// Words of a question would drown the named declarations in substrings.
	if len(exact) == 0 {
		for _, word := range unmatched {
			for _, symbol := range i.symbols {
				if strings.Contains(strings.ToLower(symbol.Name), word) {
					add(&partial, symbol)
				}
			}
		}
		exact = partial
	}
	return exact[:min(len(exact), limit)], truncated || len(exact) > limit
}

// callPath is the shortest proven chain of calls between two declarations. It
// reports only chains through at least one other declaration.
func callPath(calls map[Location][]Symbol, start, goal Symbol) []Symbol {
	queue := [][]Symbol{{start}}
	seen := map[Location]bool{start.Location: true}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if len(current) > MaxImpactDepth {
			continue
		}
		for _, next := range calls[current[len(current)-1].Location] {
			if seen[next.Location] {
				continue
			}
			seen[next.Location] = true
			path := append(slices.Clip(current), next)
			if next.Location == goal.Location {
				if len(path) < 3 {
					return nil
				}
				return path
			}
			queue = append(queue, path)
		}
	}
	return nil
}
