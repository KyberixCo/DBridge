package codeintel

import (
	"context"
	"math"
	"path"
	"slices"
	"strings"
)

// psModuleKind carries the facts of a PowerShell file through the parse cache.
const psModuleKind = "powershell-module"

// maxPsWorld bounds the files that may share a session with one file, which
// keeps resolution linear. Larger source graphs get no destinations.
const maxPsWorld = 256

type psForm uint8

const (
	psDynamic  psForm = iota
	psRelative        // A literal path relative to the current location.
	psRooted          // Rooted at $PSScriptRoot.
)

// psUse is the position of a call.
type psUse struct {
	pos      uint32
	body     int64 // Start of the outermost enclosing body; -1 outside one.
	noTarget bool
}

type psDefinition struct {
	name, spelled string // name is lower-case.
	loc           Location
	start, end    uint32
	certain       bool
}

// psSource is a dot-source or an Import-Module statement.
type psSource struct {
	form       psForm
	path       string
	start, end uint32
	certain    bool
	module     bool
	loads      bool // Brings the functions in under their own names.
}

// psRun is a command outside every body.
type psRun struct {
	name    string
	pos     uint32
	dynamic bool
}

type psExports struct {
	called, unknown, all bool
	names                []string
}

type psModule struct {
	defs     []psDefinition
	globals  []string // Names that may mean something else in any file.
	commands []psRun
	sources  []psSource
	exports  psExports
	opaque   bool // Uses something that can redefine any function.
	moves    bool // Changes the current location.
	named    bool // Imports a module by name.
	returns  int64
}

type psFile struct {
	*psModule
	targets []string // Parallel to sources; "" when not followed.
	edges   []string
	parents []string // Files that dot-source this one.
	unknown bool     // Loads something that cannot be identified.
	counts  map[string]int
	byName  map[string]int // Position in defs of a definition.
	loaded  []psLoad       // Unconditional sources, first statement per target.
	runs    bool           // Something in its source closure may call a function.
	first   uint32
	world   []string
	walked  bool
	members map[string]bool // The files of world.
	outside bool            // A file of world imports a module by name.
	reached map[string]psReach
}

type psLoad struct {
	target   string
	end      uint32
	module   bool
	exported bool // Runs even when another file sources this one.
}

// psReach says how a file first loads another.
type psReach struct {
	end    uint32
	module string // The imported module it belongs to; "" when dot-sourced.
}

type psAnswer struct {
	target   Symbol
	provided uint32 // Offset in the file from which the definition exists.
	ok       bool
}

type psSnapshot struct {
	files    map[string]*psFile
	folded   map[string][]string // Walked paths by lower-case spelling.
	definers map[string][]string // Files that define each name.
	globals  map[string]bool
	shadow   map[string]bool // Names a file with an unknown source may redefine.
	answers  map[shName]psAnswer
	exported map[string]map[string]bool // Per module; "*" means every function.
}

func psIsModule(name string) bool { return strings.EqualFold(path.Ext(name), ".psm1") }

// resolvePowerShell gives calls the destination of the function certain to run.
func (i *Index) resolvePowerShell(ctx context.Context, walked map[string]bool) error {
	if len(i.psModules) == 0 {
		return nil
	}
	s := &psSnapshot{
		files: map[string]*psFile{}, folded: map[string][]string{}, definers: map[string][]string{},
		globals: map[string]bool{}, shadow: map[string]bool{}, answers: map[shName]psAnswer{},
		exported: map[string]map[string]bool{},
	}
	for name := range walked {
		lower := strings.ToLower(name)
		s.folded[lower] = append(s.folded[lower], name)
	}
	defined := map[string]bool{}
	for name, m := range i.psModules {
		s.files[name] = &psFile{psModule: m, targets: make([]string, len(m.sources)), counts: map[string]int{}, byName: map[string]int{}}
		for _, def := range m.defs {
			defined[def.name] = true
		}
		for _, global := range m.globals {
			s.globals[global], defined[global] = true, true
		}
	}
	for name, f := range s.files {
		for pos, source := range f.sources {
			f.targets[pos] = s.path(name, source)
		}
	}
	s.afterMoves()
	for name, f := range s.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		loaded := map[psLoad]int{}
		for pos, source := range f.sources {
			target := f.targets[pos]
			if target == "" {
				f.unknown = true
				continue
			}
			if !slices.Contains(f.edges, target) {
				if len(f.edges) == maxPsWorld {
					f.unknown = true
					continue
				}
				f.edges = append(f.edges, target)
			}
			if !source.module {
				s.files[target].parents = append(s.files[target].parents, name)
			}
			if !source.certain || !source.loads {
				continue
			}
			key := psLoad{target: target, module: source.module}
			exported := f.returns < 0 || int64(source.start) < f.returns
			if at, seen := loaded[key]; !seen {
				loaded[key] = len(f.loaded)
				f.loaded = append(f.loaded, psLoad{target, source.end, source.module, exported})
			} else if exported {
				f.loaded[at].exported = true
			}
		}
		for pos, def := range f.defs {
			f.counts[def.name]++
			f.byName[def.name] = pos
		}
		for defines := range f.counts {
			s.definers[defines] = append(s.definers[defines], name)
		}
	}
	var running []string
	parents := map[string][]string{}
	for name, f := range s.files {
		for _, target := range f.edges {
			parents[target] = append(parents[target], name)
		}
		if f.unknown {
			for defines := range f.counts {
				s.shadow[defines] = true
			}
		}
		f.first = math.MaxUint32
		for _, command := range f.commands {
			if command.dynamic || defined[command.name] {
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
		for _, parent := range parents[name] {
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
		if ref.ps != nil {
			ref.psTarget = s.destination(ref.Path, strings.ToLower(ref.Name), ref.ps)
		}
	}
	return nil
}

// path finds the one indexed file a source statement can load. Another spelling
// of the same path may name it on some systems only, so it abstains.
func (s *psSnapshot) path(importer string, source psSource) string {
	if source.form == psDynamic {
		return ""
	}
	candidates := []string{path.Join(path.Dir(importer), source.path)}
	if source.form == psRelative {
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
			return strings.HasPrefix(part, ".") || strings.EqualFold(part, "vendor") || strings.EqualFold(part, "node_modules")
		}) {
			return ""
		}
		spellings := s.folded[strings.ToLower(candidate)]
		if len(spellings) == 0 || candidate == found {
			continue
		}
		if found != "" || len(spellings) > 1 || spellings[0] != candidate {
			return ""
		}
		found = candidate
	}
	if s.files[found] == nil {
		return ""
	}
	return found
}

// afterMoves drops literal relative sources among connected files when any of
// them changes the current location.
func (s *psSnapshot) afterMoves() {
	group := map[string]string{}
	var find func(string) string
	find = func(name string) string {
		for group[name] != "" {
			if above := group[group[name]]; above != "" {
				group[name] = above
			}
			name = group[name]
		}
		return name
	}
	for name, f := range s.files {
		for _, target := range f.targets {
			if target == "" {
				continue
			}
			if a, b := find(name), find(target); a != b {
				group[a] = b
			}
		}
	}
	moved := map[string]bool{}
	for name, f := range s.files {
		if f.moves {
			moved[find(name)] = true
		}
	}
	for name, f := range s.files {
		if !moved[find(name)] {
			continue
		}
		for pos, source := range f.sources {
			if source.form == psRelative {
				f.targets[pos] = ""
			}
		}
	}
}

// world lists the files whose definitions may be in effect while name runs: it,
// every script that dot-sources it, and all that those load. A module has its
// own scope, so its importers do not count. nil means unknowable.
func (s *psSnapshot) world(name string) []string {
	f := s.files[name]
	if f.walked {
		return f.world
	}
	f.walked = true
	seen := map[string]bool{name: true}
	world := []string{name}
	add := func(names []string) {
		for _, next := range names {
			if len(world) > maxPsWorld {
				return
			}
			if !seen[next] {
				seen[next] = true
				world = append(world, next)
			}
		}
	}
	for pos := 0; pos < len(world); pos++ {
		if !psIsModule(world[pos]) {
			add(s.files[world[pos]].parents)
		}
	}
	for pos := 0; pos < len(world); pos++ {
		member := s.files[world[pos]]
		if member.opaque || member.unknown || len(world) > maxPsWorld {
			return nil
		}
		f.outside = f.outside || member.named
		add(member.edges)
	}
	f.world, f.members = world, seen
	return world
}

// lookup finds the only definition of a name in the file's world, and from
// where in the file it certainly exists.
func (s *psSnapshot) lookup(file, name string) psAnswer {
	key := shName{file, name}
	if answer, seen := s.answers[key]; seen {
		return answer
	}
	var answer psAnswer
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
			answer.target = Symbol{Location: def.loc, Name: def.spelled, Kind: "function", Language: "powershell"}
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

// loads returns the end of the first statement of file that certainly brings in
// the definition in home.
func (s *psSnapshot) loads(file, home string, def psDefinition) (uint32, bool) {
	f := s.files[file]
	if f.reached == nil {
		f.reached = map[string]psReach{}
		// Dot-sourced files first: they need no export.
		for _, imports := range []bool{false, true} {
			seen := map[string]bool{file: true}
			var visit func(string, psReach)
			follow := func(load psLoad, from psReach) {
				if load.module {
					if !imports || from.module != "" {
						return // A nested module is not passed on.
					}
					from.module = load.target
				}
				visit(load.target, from)
			}
			visit = func(name string, how psReach) {
				if seen[name] {
					return
				}
				seen[name] = true
				if _, known := f.reached[name]; !known {
					f.reached[name] = how
				}
				for _, load := range s.files[name].loaded {
					if load.exported {
						follow(load, how)
					}
				}
			}
			for _, load := range f.loaded {
				follow(load, psReach{end: load.end})
			}
		}
	}
	reach, found := f.reached[home]
	if !found {
		return 0, false
	}
	if reach.module != "" {
		names := s.exports(reach.module)
		// Imports are global, where any script's own function would win.
		if f.outside || len(s.definers[def.name]) > 1 || !names["*"] && !names[def.name] {
			return 0, false
		}
	}
	returns := s.files[home].returns
	return reach.end, returns < 0 || int64(def.start) < returns
}

// exports lists the functions a module hands to its importers.
func (s *psSnapshot) exports(module string) map[string]bool {
	if names, seen := s.exported[module]; seen {
		return names
	}
	names := map[string]bool{}
	seen := map[string]bool{module: true}
	queue := []string{module}
	called, unknown := false, false
	for pos := 0; pos < len(queue) && pos <= maxPsWorld; pos++ {
		f := s.files[queue[pos]]
		called = called || f.exports.called
		unknown = unknown || f.exports.unknown
		names["*"] = names["*"] || f.exports.all
		for _, name := range f.exports.names {
			names[name] = true
		}
		for at, source := range f.sources {
			if target := f.targets[at]; !source.module && target != "" && !seen[target] {
				seen[target] = true
				queue = append(queue, target)
			}
		}
	}
	switch {
	case unknown:
		names = nil
	case !called:
		names = map[string]bool{"*": true}
	}
	s.exported[module] = names
	return names
}

func (s *psSnapshot) destination(file, name string, use *psUse) *Symbol {
	if use.noTarget || psReserved[name] || s.globals[name] {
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

// psReserved are keywords and the built-in aliases, which win over functions.
var psReserved = func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(`begin break catch class clean configuration continue data do dynamicparam else
		elseif end enum exit filter finally for foreach from function if in inlinescript parallel param process return
		sequence switch throw trap try until using while workflow
		? % ac asnp cat cd chdir clc clear clhy cli clp cls clv cnsn compare copy cp cpi cpp curl cvpa dbp del diff dir
		dnsn ebp echo epal epcsv epsn erase etsn exsn fc fhx fl ft fw gal gbp gc gcb gci gcm gcs gdr gerr ghy gi gin gjb gl
		gm gmo gp gps gpv group gsn gsnp gsv gtz gu gv gwmi h history icm iex ihy ii ipal ipcsv ipmo ipsn irm ise iwmi
		iwr kill lp ls man md measure mi mount move mp mv nal ndr ni nmo npssc nsn nv ogv oh popd ps pushd pwd r rbp rcjb
		rcsn rd rdr ren ri rjb rm rmdir rmo rni rnp rp rsn rsnp rujb rv rvpa rwmi sajb sal saps sasv sbp sc scb select
		set shcm si sl sleep sls sort sp spjb spps spsv start stz sujb sv swmi tee trcm type wget where wjb write`) {
		names[name] = true
	}
	return names
}()
