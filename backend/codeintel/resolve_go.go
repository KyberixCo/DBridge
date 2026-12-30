package codeintel

import (
	"go/token"
	"path"
	"strings"
)

// goPackageKind marks the internal record that registers a file's package.
const goPackageKind = "go-package"

type goImport struct{ name, path string }

// goFile is what resolution needs to know about one source file.
type goFile struct {
	dir, pkg string
	imports  []goImport
	dot      bool
	broken   bool // Parse errors: nothing in the file has or is a destination.
}

type goDecl struct {
	file     *goFile
	concrete bool // A named type, neither alias nor interface literal.
}

// goSnapshot is the cross-file state of one index.
type goSnapshot struct {
	modules   map[string]string          // go.mod directory to module path, "" if unreadable.
	packages  map[string]map[string]bool // Directory to importable package names.
	uncertain map[string]bool            // Directory with a Go file left unread.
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
	dir, pkg, imported := file.dir, file.pkg, use.qualifier != ""
	if imported {
		if _, conflict := i.targets[declarationKey{"go", goScope(dir, pkg), use.qualifier}]; conflict {
			return Symbol{}, false
		}
		matches := 0
		var targetDir, targetPkg string
		for _, candidate := range file.imports {
			d, p, ok := i.golang.directory(file.dir, candidate.path)
			name := candidate.name
			if name == "" {
				name = p
			}
			if name != use.qualifier {
				continue
			}
			matches++
			if ok {
				targetDir, targetPkg = d, p
			}
		}
		if matches != 1 || targetDir == "" || !token.IsExported(use.name) ||
			use.owner != "" && !token.IsExported(use.owner) {
			return Symbol{}, false
		}
		dir, pkg = targetDir, targetPkg
	}
	if i.golang.uncertain[dir] {
		return Symbol{}, false
	}
	lookup := func(name string) (Symbol, bool) {
		hit, ok := i.targets[declarationKey{"go", goScope(dir, pkg), name}]
		if !ok || hit.duplicate {
			return Symbol{}, false
		}
		// Test files are visible only to tests of their own directory.
		visible := !isGoTestFile(hit.symbol.Path) || !imported && isGoTestFile(use.from)
		return hit.symbol, visible && !hit.symbol.goDecl.file.broken &&
			!strings.HasPrefix(path.Base(hit.symbol.Path), "_")
	}
	switch use.kind {
	case goFuncUse:
		target, ok := lookup(use.name)
		return target, ok && target.Kind == "function"
	case goTypeUse:
		target, ok := lookup(use.name)
		return target, ok && target.Kind == "type"
	default:
		owner, ok := lookup(use.owner)
		if !ok || owner.Kind != "type" || !owner.goDecl.concrete {
			return Symbol{}, false
		}
		return lookup(use.owner + "." + use.name)
	}
}
