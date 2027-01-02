package codeintel

import (
	"context"
	"go/token"
	"path"
	"strings"
)

// goPackageKind marks the internal record that registers a file's package.
const goPackageKind = "go-package"

type goImport struct{ name, path string }

// goAliasLimit bounds the names one method receiver can stand for.
const goAliasLimit = 16

// goFile is what resolution needs to know about one source file.
type goFile struct {
	dir, pkg string
	imports  []goImport
	dot      bool
	broken   bool // Parse errors: nothing in the file has or is a destination.
	// constraint is when the file is built; "" means always.
	constraint string
}

type goDecl struct {
	file     *goFile
	concrete bool                // A named type, neither alias nor interface literal.
	receiver string              // Receiver type name of a method, as written.
	alias    string              // Aliased type name of an alias declaration.
	fields   map[string]*goNamed // Field types of a struct, as written in file.
	results  []*goNamed          // Result types of a function or method, as written.
}

// goSnapshot is the cross-file state of one index.
type goSnapshot struct {
	modules   map[string]string          // go.mod directory to module path, "" if unreadable.
	packages  map[string]map[string]bool // Directory to importable package names.
	uncertain map[string]bool            // Directory with a Go file left unread.
	files     []*goFile
	imports   map[*goFile]map[string]goImported
}

// goImported is what one import name of a file stands for.
type goImported struct {
	matches  int
	dir, pkg string // Empty outside the module or without a single package.
}

// resolveImports names every file's imports once, after all packages are known.
func (s *goSnapshot) resolveImports(ctx context.Context) error {
	s.imports = make(map[*goFile]map[string]goImported, len(s.files))
	for _, file := range s.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		names := make(map[string]goImported, len(file.imports))
		for _, candidate := range file.imports {
			dir, pkg, _ := s.directory(file.dir, candidate.path)
			name := candidate.name
			if name == "" {
				name = pkg
			}
			entry := names[name]
			entry.matches, entry.dir, entry.pkg = entry.matches+1, dir, pkg
			names[name] = entry
		}
		s.imports[file] = names
	}
	return nil
}

// collectGoAliases also files each method under the types its receiver aliases.
func (i *Index) collectGoAliases(ctx context.Context) error {
	aliases := make(map[declarationKey][]*goDecl)
	for _, symbol := range i.symbols {
		if symbol.goDecl != nil && symbol.goDecl.alias != "" {
			aliases[symbol.key] = append(aliases[symbol.key], symbol.goDecl)
		}
	}
	if len(aliases) == 0 {
		return nil
	}
	for _, symbol := range i.symbols {
		if err := ctx.Err(); err != nil {
			return err
		}
		if symbol.goDecl == nil || symbol.goDecl.receiver == "" {
			continue
		}
		method := symbol.goDecl
		scope := goScope(method.file.dir, method.file.pkg)
		type reached struct {
			name   string
			unsure bool // Through an alias this method's build may not have.
		}
		queue := []reached{{name: method.receiver}}
		seen := map[string]bool{method.receiver: true}
		for next := 0; next < len(queue); next++ {
			for _, alias := range aliases[declarationKey{"go", scope, queue[next].name}] {
				if seen[alias.alias] {
					continue
				}
				if len(queue) > goAliasLimit {
					i.golang.skip(symbol.Path)
					break
				}
				seen[alias.alias] = true
				unsure := queue[next].unsure || alias.file.constraint != "" && alias.file.constraint != method.file.constraint
				queue = append(queue, reached{alias.alias, unsure})
				key := declarationKey{"go", scope, alias.alias + "." + symbol.Name}
				i.addTarget(key, symbol)
				if unsure {
					i.addTarget(key, symbol) // Leave the name without destination.
				}
			}
		}
	}
	return nil
}

func isGoTestFile(name string) bool { return strings.HasSuffix(name, "_test.go") }

func (s *goSnapshot) addModule(dir string, source []byte) {
	if s.modules == nil {
		s.modules = make(map[string]string)
	}
	s.modules[dir] = goModulePath(source)
}

func (s *goSnapshot) skip(name string) {
	if s.uncertain == nil {
		s.uncertain = make(map[string]bool)
	}
	s.uncertain[path.Dir(name)] = true
}

func (s *goSnapshot) addPackage(name string, file *goFile) {
	s.files = append(s.files, file)
	// A main package cannot be imported, so it never competes for a directory.
	if isGoTestFile(name) || file.pkg == "main" || file.pkg == "" {
		return
	}
	if s.packages == nil {
		s.packages = make(map[string]map[string]bool)
	}
	if s.packages[file.dir] == nil {
		s.packages[file.dir] = make(map[string]bool)
	}
	s.packages[file.dir][file.pkg] = true
}

// goModulePath reads the module directive, in line or block form.
func goModulePath(source []byte) string {
	block := false
	for line := range strings.Lines(string(source)) {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0:
			continue
		case block:
			return strings.Trim(fields[0], "\"`")
		case fields[0] == "module" && len(fields) == 2:
			if fields[1] == "(" {
				block = true
				continue
			}
			return strings.Trim(fields[1], "\"`")
		case fields[0] == "module(":
			block = true
		}
	}
	return ""
}

func (s *goSnapshot) module(dir string) (string, string, bool) {
	for {
		if module, ok := s.modules[dir]; ok {
			return dir, module, module != ""
		}
		if dir == "." {
			return "", "", false
		}
		dir = path.Dir(dir)
	}
}

// directory maps an import path to a package of the importer's own module.
func (s *goSnapshot) directory(from, imported string) (string, string, bool) {
	root, module, ok := s.module(from)
	if !ok {
		return "", "", false
	}
	rest, ok := strings.CutPrefix(imported, module)
	if !ok || rest != "" && rest[0] != '/' {
		return "", "", false
	}
	for segment := range strings.SplitSeq(rest, "/") {
		if segment == "vendor" || segment == "testdata" {
			return "", "", false
		}
	}
	dir := path.Join(root, strings.TrimPrefix(rest, "/"))
	if owner, _, found := s.module(dir); !found || owner != root {
		return "", "", false
	}
	if len(s.packages[dir]) != 1 {
		return "", "", false
	}
	for pkg := range s.packages[dir] {
		return dir, pkg, true
	}
	return "", "", false
}

func goScope(dir, pkg string) string { return dir + "\x00" + pkg }

// goTarget looks up what an occurrence names under the package and import rules.
func (i *Index) goTarget(use *goUse) (Symbol, bool) {
	file := use.file
	if file.broken {
		return Symbol{}, false
	}
	switch use.kind {
	case goFuncUse:
		found, _, ok := i.goLookup(use, file, use.qualifier, use.name)
		return found, ok && found.Kind == "function"
	case goTypeUse:
		found, _, ok := i.goLookup(use, file, use.qualifier, use.name)
		return found, ok && found.Kind == "type"
	}
	owner, pkg, ok := i.goTypeOf(use, use.receiver)
	if use.fields != "" {
		for field := range strings.SplitSeq(use.fields, ".") {
			if !ok || owner.Kind != "type" {
				return Symbol{}, false
			}
			// Another package sees only exported fields.
			if goScope(pkg.dir, pkg.pkg) != goScope(file.dir, file.pkg) && !token.IsExported(field) {
				return Symbol{}, false
			}
			named := owner.goDecl.fields[field]
			if named == nil {
				return Symbol{}, false
			}
			// The field type is written in the file that declares its struct.
			owner, pkg, ok = i.goLookup(use, owner.goDecl.file, named.qualifier, named.name)
		}
	}
	if !ok || owner.Kind != "type" || !owner.goDecl.concrete ||
		goScope(pkg.dir, pkg.pkg) != goScope(file.dir, file.pkg) && !token.IsExported(use.name) {
		return Symbol{}, false
	}
	method, ok := i.goDeclared(use, pkg, owner.Name+"."+use.name)
	return method, ok
}

// goTypeOf finds the declared type of a binding.
func (i *Index) goTypeOf(use *goUse, named *goNamed) (Symbol, goPackage, bool) {
	if named.result == 0 {
		return i.goLookup(use, use.file, named.qualifier, named.name)
	}
	var function Symbol
	var ok bool
	if named.via == nil {
		function, _, ok = i.goLookup(use, use.file, named.qualifier, named.name)
		ok = ok && function.Kind == "function"
	} else {
		owner, pkg, found := i.goTypeOf(use, named.via)
		// Another package calls only exported methods.
		if !found || owner.Kind != "type" || !owner.goDecl.concrete ||
			goScope(pkg.dir, pkg.pkg) != goScope(use.file.dir, use.file.pkg) && !token.IsExported(named.name) {
			return Symbol{}, goPackage{}, false
		}
		function, ok = i.goDeclared(use, pkg, owner.Name+"."+named.name)
	}
	if !ok || named.result > len(function.goDecl.results) {
		return Symbol{}, goPackage{}, false
	}
	result := function.goDecl.results[named.result-1]
	if result == nil {
		return Symbol{}, goPackage{}, false
	}
	// The result type is written in the file that declares the function.
	return i.goLookup(use, function.goDecl.file, result.qualifier, result.name)
}

type goPackage struct{ dir, pkg string }

// goLookup finds the declaration that name, qualified or not, stands for where
// written is the file that says it.
func (i *Index) goLookup(use *goUse, written *goFile, qualifier, name string) (Symbol, goPackage, bool) {
	at := goPackage{written.dir, written.pkg}
	if written.broken {
		return Symbol{}, at, false
	}
	if qualifier != "" {
		if _, conflict := i.targets[declarationKey{"go", goScope(at.dir, at.pkg), qualifier}]; conflict {
			return Symbol{}, at, false
		}
		found := i.golang.imports[written][qualifier]
		if found.matches != 1 || found.dir == "" || !token.IsExported(name) {
			return Symbol{}, at, false
		}
		at = goPackage{found.dir, found.pkg}
	}
	symbol, ok := i.goDeclared(use, at, name)
	return symbol, at, ok
}

// goDeclared looks up one declaration of a package as visible from the use.
func (i *Index) goDeclared(use *goUse, at goPackage, name string) (Symbol, bool) {
	if i.golang.uncertain[at.dir] {
		return Symbol{}, false
	}
	hit, ok := i.targets[declarationKey{"go", goScope(at.dir, at.pkg), name}]
	if !ok || hit.duplicate {
		return Symbol{}, false
	}
	// Test files are visible only to tests of their own directory.
	own := goScope(at.dir, at.pkg) == goScope(use.file.dir, use.file.pkg)
	visible := !isGoTestFile(hit.symbol.Path) || at.dir == use.file.dir && own && isGoTestFile(use.from)
	// A constrained declaration is only known to exist for its own build.
	built := hit.symbol.goDecl.file.constraint
	visible = visible && (built == "" || built == use.file.constraint)
	return hit.symbol, visible && !hit.symbol.goDecl.file.broken &&
		!strings.HasPrefix(path.Base(hit.symbol.Path), "_")
}
