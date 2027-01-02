package codeintel

import (
	"context"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
)

// shModuleKind carries the facts of a shell file through the parse cache.
const shModuleKind = "bash-module"

// maxShellWorld bounds the files that may share a shell with one file, which
// keeps resolution linear. Larger source graphs get no destinations.
const maxShellWorld = 256

type shForm uint8

const (
	shDynamic  shForm = iota
	shRelative        // A literal relative path.
	shFileDir         // Rooted at BASH_SOURCE's directory.
	shEntryDir        // Rooted at $0's directory.
)

// shUse is the position of a call.
type shUse struct {
	pos  uint32
	body int64 // Start of the outermost enclosing function; -1 outside one.
}

type shDefinition struct {
	name       string
	loc        Location
	start, end uint32
	certain    bool
}

type shSource struct {
	form       shForm
	path       string
	start, end uint32
	certain    bool
	inBody     bool
}

// shRun is a command outside every function body.
type shRun struct {
	name    string
	pos     uint32
	dynamic bool
}

type shModule struct {
	defs     []shDefinition
	unsets   []string
	commands []shRun
	sources  []shSource
	opaque   bool   // Uses something that can redefine any function.
	moves    bool   // Changes a working directory, possibly of a subshell.
	shifts   bool   // May change the directory of this shell.
	cdAt     uint32 // First such change outside every function.
	returns  int64
}

type shFile struct {
	*shModule
	targets []string // Parallel to sources; "" when not followed.
	edges   []string
	parents []string
	unknown bool // Sources something that cannot be identified.
	counts  map[string]int
	byName  map[string]int // Position in defs of a definition.
	loaded  []shLoad       // Unconditional sources, first statement per target.
	runs    bool           // Something in its source closure may call a function.
	first   uint32
	world   []string
	walked  bool
	members map[string]bool   // The files of world.
	reached map[string]uint32 // End of the statement that first loads each file.
}

type shLoad struct {
	target   string
	end      uint32
	exported bool // Runs even when another file sources this one.
}

type shName struct{ file, name string }

type shAnswer struct {
	target   Symbol
	provided uint32 // Offset in the file from which the definition exists.
	ok       bool
}

type shSnapshot struct {
	files    map[string]*shFile
	definers map[string][]string // Files that define or unset each name.
	shadow   map[string]bool     // Names a file with an unknown source may redefine.
	answers  map[shName]shAnswer
}

// resolveBash gives calls the destination of the function certain to run.
func (i *Index) resolveBash(ctx context.Context, walked map[string]bool) error {
	if len(i.shModules) == 0 {
		return nil
	}
	s := &shSnapshot{files: map[string]*shFile{}, shadow: map[string]bool{}, answers: map[shName]shAnswer{}, definers: map[string][]string{}}
	for name, m := range i.shModules {
		s.files[name] = &shFile{shModule: m, targets: make([]string, len(m.sources)), counts: map[string]int{}, byName: map[string]int{}}
	}
	sourced := map[string]bool{}
	defined := map[string]bool{}
	for name, f := range s.files {
		for pos, source := range f.sources {
			f.targets[pos] = s.path(name, source, walked)
			sourced[f.targets[pos]] = true
		}
		for _, def := range f.defs {
			defined[def.name] = true
		}
	}
	s.afterMoves(defined)
	for name, f := range s.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		for pos, source := range f.sources {
			// In a sourced file $0 names another script.
			if source.form == shEntryDir && sourced[name] {
				f.targets[pos] = ""
			}
			target := f.targets[pos]
			if target == "" {
				f.unknown = true
			} else if !slices.Contains(f.edges, target) {
				if len(f.edges) == maxShellWorld {
					f.unknown = true
					continue
				}
				f.edges = append(f.edges, target)
				s.files[target].parents = append(s.files[target].parents, name)
			}
		}
		loaded := map[string]int{}
		for pos, source := range f.sources {
			target := f.targets[pos]
			if !source.certain || target == "" {
				continue
			}
			exported := f.returns < 0 || int64(source.start) < f.returns
			if at, seen := loaded[target]; !seen {
				loaded[target] = len(f.loaded)
				f.loaded = append(f.loaded, shLoad{target, source.end, exported})
			} else if exported {
				f.loaded[at].exported = true
			}
		}
		for pos, def := range f.defs {
			f.counts[def.name]++
			f.byName[def.name] = pos
		}
		for _, unset := range f.unsets {
			f.counts[unset] += 2 // Never a unique definition.
		}
		for defines := range f.counts {
			s.definers[defines] = append(s.definers[defines], name)
		}
	}
	var running []string
	for name, f := range s.files {
		if f.unknown {
			for defines := range f.counts {
				s.shadow[defines] = true
			}
		}
		f.first = math.MaxUint32
		for _, command := range f.commands {
			if command.mayCall(defined) {
				f.first = min(f.first, command.pos)
				if !f.runs {
					f.runs = true
					running = append(running, name)
				}
			}
		}
	}
	for len(running) > 0 {
		name := running[len(running)-1]
		running = running[:len(running)-1]
		for _, parent := range s.files[name].parents {
			if f := s.files[parent]; !f.runs {
				f.runs = true
				running = append(running, parent)
			}
		}
	}
	for _, f := range s.files {
		for pos, source := range f.sources {
			if target := f.targets[pos]; target != "" && s.files[target].runs {
				f.first = min(f.first, source.start)
			}
		}
	}
	for pos := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := &i.references[pos]
		if ref.sh != nil {
			ref.shTarget = s.destination(ref.Path, ref.Name, ref.sh)
		}
	}
	return nil
}

func (c shRun) mayCall(defined map[string]bool) bool {
	switch c.name {
	case "trap", "mapfile", "readarray", "time", "coproc":
		return true
	}
	return c.dynamic || defined[c.name]
}

// afterMoves drops the sources whose path a directory change may redirect: a
// relative one when any file sharing its shell may change directory, one rooted
// at a script's directory when the change can come before it.
func (s *shSnapshot) afterMoves(defined map[string]bool) {
	parents := map[string][]string{}
	var moves, shifts []string
	for name, f := range s.files {
		for _, target := range f.targets {
			if target != "" {
				parents[target] = append(parents[target], name)
			}
		}
		if f.moves {
			moves = append(moves, name)
		}
		if f.shifts {
			shifts = append(shifts, name)
		}
	}
	up := func(name string) []string { return parents[name] }
	down := func(name string) []string { return s.files[name].targets }
	moving := shReach(slices.Collect(maps.Keys(shReach(moves, up))), down)
	shifting := shReach(shifts, up)
	var below []string
	for name := range shifting {
		below = append(below, down(name)...)
	}
	shifted := shReach(below, down) // Some sourcer may have changed directory.
	movedAt := map[string]uint32{}
	for name, f := range s.files {
		at := f.cdAt
		if shifting[name] {
			for _, command := range f.commands {
				if command.mayCall(defined) {
					at = min(at, command.pos)
				}
			}
			for pos, source := range f.sources {
				if shifting[f.targets[pos]] {
					at = min(at, source.start)
				}
			}
		}
		movedAt[name] = at
	}
	for name, f := range s.files {
		for pos, source := range f.sources {
			switch {
			case source.form == shRelative && moving[name],
				source.form != shRelative && (shifted[name] ||
					shifting[name] && (source.inBody || movedAt[name] < source.start)):
				f.targets[pos] = ""
			}
		}
	}
}

// shReach is the seeds and every file reachable from them.
func shReach(seeds []string, next func(string) []string) map[string]bool {
	reached := map[string]bool{}
	queue := slices.Clone(seeds)
	for len(queue) > 0 {
		name := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if name != "" && !reached[name] {
			reached[name] = true
			queue = append(queue, next(name)...)
		}
	}
	return reached
}

// path finds the one indexed file a source statement can load.
func (s *shSnapshot) path(importer string, source shSource, walked map[string]bool) string {
	if source.form == shDynamic || source.path == "" || path.IsAbs(source.path) {
		return ""
	}
	candidates := []string{path.Join(path.Dir(importer), source.path)}
	if source.form == shRelative {
		candidates = append(candidates, path.Clean(source.path))
	}
	found := ""
	for _, candidate := range candidates {
		if candidate == ".." || strings.HasPrefix(candidate, "../") {
			continue
		}
		// An unwalked directory may hold a different file.
		parts := strings.Split(candidate, "/")
		if slices.ContainsFunc(parts[:len(parts)-1], func(part string) bool {
			return strings.HasPrefix(part, ".") || part == "vendor" || part == "node_modules"
		}) {
			return ""
		}
		if _, exists := walked[candidate]; !exists || candidate == found {
			continue
		}
		if found != "" {
			return ""
		}
		found = candidate
	}
	if s.files[found] == nil {
		return ""
	}
	return found
}

// world lists the files whose definitions may be in effect while name runs: it,
// every file that sources it, and all that those source. nil means unknowable.
func (s *shSnapshot) world(name string) []string {
	f := s.files[name]
	if f.walked {
		return f.world
	}
	f.walked = true
	seen := map[string]bool{name: true}
	world := []string{name}
	add := func(names []string) {
		for _, next := range names {
			if len(world) > maxShellWorld {
				return
			}
			if !seen[next] {
				seen[next] = true
				world = append(world, next)
			}
		}
	}
	for pos := 0; pos < len(world); pos++ {
		add(s.files[world[pos]].parents)
	}
	for pos := 0; pos < len(world); pos++ {
		member := s.files[world[pos]]
		if member.opaque || member.unknown || len(world) > maxShellWorld {
			return nil
		}
		add(member.edges)
	}
	f.world, f.members = world, seen
	return world
}

// lookup finds the only definition of a name in the file's world, and from
// where in the file it certainly exists.
func (s *shSnapshot) lookup(file, name string) shAnswer {
	key := shName{file, name}
	if answer, seen := s.answers[key]; seen {
		return answer
	}
	var answer shAnswer
	world := s.world(file)
	total, home := 0, ""
	// Scan the shorter list, and stop once the name is ambiguous.
	candidates := s.definers[name]
	if len(world) < len(candidates) {
		candidates = world
	}
	members := s.files[file].members
	for _, member := range candidates {
		if count := s.files[member].counts[name]; count > 0 && members[member] {
			total, home = total+count, member
			if total > 1 {
				break
			}
		}
	}
	if total == 1 {
		owner := s.files[home]
		def := owner.defs[owner.byName[name]]
		if def.certain {
			answer.target = Symbol{Location: def.loc, Name: name, Kind: "function", Language: "bash"}
			if home == file {
				answer.provided, answer.ok = def.end, true
			} else {
				answer.provided, answer.ok = s.loads(file, home, def)
			}
		}
	}
	s.answers[key] = answer
	return answer
}

// loads returns the end of the first statement of file that certainly runs the
// definition in home through unconditional sources.
func (s *shSnapshot) loads(file, home string, def shDefinition) (uint32, bool) {
	f := s.files[file]
	if f.reached == nil {
		f.reached = map[string]uint32{}
		seen := map[string]bool{file: true}
		var visit func(string, uint32)
		visit = func(name string, end uint32) {
			if seen[name] {
				return
			}
			seen[name], f.reached[name] = true, end
			for _, load := range s.files[name].loaded {
				if load.exported {
					visit(load.target, end)
				}
			}
		}
		for _, load := range f.loaded {
			visit(load.target, load.end)
		}
	}
	end, found := f.reached[home]
	returns := s.files[home].returns
	return end, found && (returns < 0 || int64(def.start) < returns)
}

func (s *shSnapshot) destination(file, name string, use *shUse) *Symbol {
	if shReserved[name] || strings.Contains(name, "/") {
		return nil
	}
	f := s.files[file]
	answer := s.lookup(file, name)
	switch {
	case !answer.ok:
		return nil
	case use.body < 0:
		if answer.provided > use.pos {
			return nil
		}
	case s.shadow[name]:
		return nil
	case int64(answer.provided) > use.body:
		// The body must not run, nor the file return, before the definition.
		if answer.provided > f.first || (f.returns > use.body && f.returns < int64(answer.provided)) {
			return nil
		}
	}
	return &answer.target
}

// shReserved are Bash builtins and keywords.
var shReserved = func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(`. : [ [[ ]] { } ! alias bg bind break builtin caller cd command compgen
		complete compopt continue declare dirs disown echo enable eval exec exit export false fc fg getopts hash help
		history jobs kill let local logout mapfile popd printf pushd pwd read readarray readonly return set shift shopt
		source suspend test times trap true type typeset ulimit umask unalias unset wait case coproc do done elif else
		esac fi for function if in select then time until while`) {
		names[name] = true
	}
	return names
}()
