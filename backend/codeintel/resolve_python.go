package codeintel

import (
	"context"
	"path"
	"strings"
)

// pyModuleKind carries the binding facts of a file through the parse cache.
const pyModuleKind = "python-module"

type pyBindingKind uint8

const (
	pyOther pyBindingKind = iota
	pyDefinition
	pyModuleName // `import a.b` and `import a.b as c`.
	pyFromName   // `from a import b`.
	pyClassDef   // A module-level class.
	pyReceiver   // The first parameter of a method.
	pyTyped      // A name whose class the source states.
)

type pyBinding struct {
	kind   pyBindingKind
	ok     bool // Bound once, unconditionally and without decorators.
	end    uint32
	level  int               // Leading dots of a relative import.
	path   string            // Imported module, or the first name of an import chain.
	name   string            // Imported name.
	chains map[string]uint32 // Prefixes of plain imports and where each is bound.
	loc    Location          // Name of a definition.

	class       *pyClass // Of a class definition or a method receiver.
	wrapper     string   // Transparent decorator of a method.
	resolvable  bool     // Calls on this receiver reach its class.
	narrowed    bool     // A runtime test may refine the type.
	typed       *pyCall  // Written type or constructor of a variable.
	constructed bool     // The type comes from calling it.
}

type pyScopeKind uint8

const (
	pyModuleScope pyScopeKind = iota
	pyFunctionScope
	pyClassScope
	pyExpressionScope // Lambdas and comprehensions.
)

type pyScope struct {
	kind              pyScopeKind
	lambda            bool // A walrus stays in a lambda but leaves a comprehension.
	parent            *pyScope
	depth             int
	inClass           bool
	bindings          map[string]*pyBinding
	globals, nonlocal map[string]bool
	class             *pyClass // Set only for the body of a module-level class.
}

// pyCall is a name read at a position of a scope.
type pyCall struct {
	scope *pyScope
	chain []string
	start uint32
	at    Location // Set only for a reported call.
	depth int      // Times the use of a variable's type has been followed.
}

// pyUse is a call waiting for the whole snapshot.
type pyUse struct {
	b      pyBinding
	head   string
	rest   []string
	global bool   // The binding belongs to the module.
	limit  uint32 // Imports ending after this offset have not run yet.

	member      string // Method read from the class that the rest names.
	receiver    bool   // The class is the one enclosing the call.
	constructed bool   // The variable holds the result of calling the class.
	variable    string // Module variable through which the member is read.
	typeUse     bool
}

// pyModule is what a file binds and patches. It is shared with the parse cache
// and never mutated.
type pyModule struct {
	bindings       map[string]pyBinding
	uncertain      bool // Its names may be rebound in ways not followed.
	redirects      bool // Its submodules may live elsewhere.
	patched        []string
	patchedImports []pyUse
}

func (m *pyModule) patch(name string) { m.patched = append(m.patched, name) }

// pyRef is a module or package of the repository.
type pyRef struct {
	file string // Module or __init__.py; "" for a namespace package.
	dir  string // Set only for packages.
}

func (r pyRef) key() string { return r.file + "\x00" + r.dir }

type pyValue struct {
	function *Symbol
	module   *pyRef
	class    *pyClass
}

type pyAttribute struct {
	module    string
	name      string
	submodule bool
}

type pySnapshot struct {
	modules        map[string]*pyModule
	files          map[string]bool // Walked entry to whether it is regular.
	dirs           map[string]bool // Directories holding Python sources.
	patched        map[string]bool
	patchedModules map[string]bool
	memo           map[pyAttribute]pyValue
	traits         map[*pyClass]*pyTraits
	patchedClasses map[*pyClass]bool
}

// resolvePython gives calls their destinations.
func (i *Index) resolvePython(ctx context.Context, files map[string]bool) error {
	if len(i.pyModules) == 0 {
		return nil
	}
	s := &pySnapshot{modules: i.pyModules, files: files, dirs: map[string]bool{},
		patched: map[string]bool{}, patchedModules: map[string]bool{}, memo: map[pyAttribute]pyValue{},
		traits: map[*pyClass]*pyTraits{}, patchedClasses: map[*pyClass]bool{}}
	for name := range files {
		if ext := path.Ext(name); ext == ".py" || ext == ".pyi" {
			for dir := path.Dir(name); dir != "." && !s.dirs[dir]; dir = path.Dir(dir) {
				s.dirs[dir] = true
			}
		}
	}
	for _, m := range s.modules {
		for _, name := range m.patched {
			s.patched[name] = true
		}
	}
	var patched []string
	var classes []*pyClass
	for file, m := range s.modules {
		for _, use := range m.patchedImports {
			switch value := s.evaluate(file, &use); {
			case value.module != nil:
				patched = append(patched, value.module.key())
			case value.class != nil:
				classes = append(classes, value.class)
			}
		}
	}
	for _, key := range patched {
		s.patchedModules[key] = true
	}
	for _, class := range classes {
		s.patchedClasses[class] = true
	}
	clear(s.memo)
	clear(s.traits)
	for pos := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := &i.references[pos]
		if ref.py != nil {
			ref.pyTarget = s.destination(ref.Path, ref.py)
		}
	}
	return nil
}

// evaluate follows a use from its binding to a function or a module.
func (s *pySnapshot) evaluate(file string, use *pyUse) pyValue {
	b := use.b
	if use.global && path.Base(file) == "__init__.py" && s.exists(path.Join(path.Dir(file), use.head)) {
		// Importing the submodule would replace the package's global.
		if target, ok := s.resolve(file, b.level, b.path); b.kind != pyFromName || !ok || target.file != file || b.name != use.head {
			return pyValue{}
		}
	}
	var value pyValue
	rest := use.rest
	if use.receiver {
		return pyValue{class: b.class}
	}
	switch b.kind {
	case pyClassDef:
		if s.patched[use.head] || s.patchedModules[pyRef{file: file}.key()] ||
			(path.Base(file) == "__init__.py" && s.patchedModules[pyRef{file, path.Dir(file)}.key()]) {
			return pyValue{}
		}
		value = pyValue{class: b.class}
	case pyDefinition:
		if len(rest) != 0 || s.patched[use.head] || s.patchedModules[pyRef{file: file}.key()] ||
			(path.Base(file) == "__init__.py" && s.patchedModules[pyRef{file, path.Dir(file)}.key()]) {
			return pyValue{}
		}
		return pyValue{function: &Symbol{Location: b.loc, Name: use.head, Kind: "function", Language: "python"}}
	case pyFromName:
		if s.patched[use.head] {
			return pyValue{}
		}
		value = s.from(file, b, 0)
	case pyModuleName:
		head, tail, _ := strings.Cut(b.path, ".")
		module, ok := s.resolve(file, 0, head)
		if !ok || s.patched[use.head] {
			return pyValue{}
		}
		value = pyValue{module: &module}
		// `import a.b as c` reads b as an attribute of a.
		if b.chains == nil && tail != "" {
			for name := range strings.SplitSeq(tail, ".") {
				if value.module == nil {
					return pyValue{}
				}
				value = s.attribute(*value.module, name, true, 0)
			}
		}
	}
	prefix := use.head
	for pos, name := range rest {
		if value.class != nil && pos == len(rest)-1 {
			return pyValue{function: s.method(value.class, name)}
		}
		if value.module == nil || len(prefix) > 1024 {
			return pyValue{}
		}
		prefix += "." + name
		end, imported := b.chains[prefix]
		value = s.attribute(*value.module, name, imported && end <= use.limit, 0)
	}
	return value
}

func (s *pySnapshot) from(file string, b pyBinding, depth int) pyValue {
	module, ok := s.resolve(file, b.level, b.path)
	if !ok {
		return pyValue{}
	}
	return s.attribute(module, b.name, true, depth+1)
}

// attribute reads a name of a module. A submodule is visible only when an
// import of it is known to have run.
func (s *pySnapshot) attribute(module pyRef, name string, submodule bool, depth int) pyValue {
	key := pyAttribute{module.key(), name, submodule}
	if value, seen := s.memo[key]; seen {
		return value
	}
	if depth > 64 {
		return pyValue{}
	}
	s.memo[key] = pyValue{} // A cycle has no destination.
	value := s.lookup(module, name, submodule, depth)
	s.memo[key] = value
	return value
}

func (s *pySnapshot) lookup(module pyRef, name string, submodule bool, depth int) pyValue {
	if s.patched[name] || s.patchedModules[module.key()] {
		return pyValue{}
	}
	var b pyBinding
	bound := false
	if module.file != "" {
		m := s.modules[module.file]
		if m == nil || m.uncertain {
			return pyValue{}
		}
		if _, dynamic := m.bindings["__getattr__"]; dynamic {
			return pyValue{}
		}
		b, bound = m.bindings[name]
	}
	child := path.Join(module.dir, name)
	hasChild := module.dir != "" && s.exists(child)
	if bound {
		if !b.ok {
			return pyValue{}
		}
		if hasChild {
			// `from . import sub` in the package itself names the submodule.
			target, ok := s.resolve(module.file, b.level, b.path)
			if b.kind != pyFromName || !ok || target != module || b.name != name {
				return pyValue{}
			}
		} else {
			switch {
			case b.kind == pyClassDef:
				return pyValue{class: b.class}
			case b.kind == pyDefinition:
				return pyValue{function: &Symbol{Location: b.loc, Name: name, Kind: "function", Language: "python"}}
			case b.kind == pyFromName && path.Base(module.file) == "__init__.py":
				return s.from(module.file, b, depth)
			}
			return pyValue{}
		}
	}
	if hasChild && (submodule || bound) {
		if target, ok := s.walk(module.dir, []string{name}); ok {
			return pyValue{module: &target}
		}
	}
	return pyValue{}
}

// exists reports whether name may be a module or package.
func (s *pySnapshot) exists(name string) bool {
	_, file := s.files[name+".py"]
	_, entry := s.files[name] // A symlinked directory.
	return file || entry || s.dirs[name]
}

// resolve finds the one repository module an import can mean.
func (s *pySnapshot) resolve(importer string, level int, dotted string) (pyRef, bool) {
	var parts []string
	if dotted != "" {
		parts = strings.Split(dotted, ".")
	}
	if len(parts) > 32 {
		return pyRef{}, false
	}
	dir := path.Dir(importer)
	if level > 0 {
		depth := 0
		if dir != "." {
			depth = strings.Count(dir, "/") + 1
			if dir == "src" || strings.HasPrefix(dir, "src/") {
				depth--
			}
		}
		if level > depth {
			return pyRef{}, false
		}
		for range level - 1 {
			dir = path.Dir(dir)
		}
		return s.walk(dir, parts)
	}
	if len(parts) == 0 || pyStandardModules[parts[0]] {
		return pyRef{}, false
	}
	root, found := "", 0
	for _, candidate := range []string{".", "src"} {
		if s.exists(path.Join(candidate, parts[0])) {
			root, found = candidate, found+1
		}
	}
	if found != 1 {
		return pyRef{}, false
	}
	// A script outside a package imports its siblings first.
	if _, packaged := s.files[path.Join(dir, "__init__.py")]; !packaged && dir != "." && dir != root &&
		s.exists(path.Join(dir, parts[0])) {
		return pyRef{}, false
	}
	return s.walk(root, parts)
}

func (s *pySnapshot) walk(dir string, parts []string) (pyRef, bool) {
	// enter accepts a directory as a package.
	enter := func(dir string) (pyRef, bool) {
		ref := pyRef{dir: dir}
		init := path.Join(dir, "__init__.py")
		if regular, present := s.files[init]; present {
			if m := s.modules[init]; !regular || m == nil || m.redirects {
				return pyRef{}, false
			}
			ref.file = init
		}
		return ref, true
	}
	if len(parts) == 0 {
		return enter(dir)
	}
	var ref pyRef
	for pos, part := range parts {
		next := path.Join(dir, part)
		file := next + ".py"
		regular, isFile := s.files[file]
		if _, entry := s.files[next]; entry || (isFile && s.dirs[next]) {
			return pyRef{}, false
		}
		switch {
		case isFile:
			return pyRef{file: file}, regular && pos == len(parts)-1 && s.modules[file] != nil
		case s.dirs[next]:
			var ok bool
			if ref, ok = enter(next); !ok {
				return pyRef{}, false
			}
			dir = next
		default:
			return pyRef{}, false
		}
	}
	return ref, true
}

// pyStandardModules are top-level standard library names of any Python 3
// release. A repository file with one of these names may not be what runs.
var pyStandardModules = func() map[string]bool {
	names := map[string]bool{}
	for _, name := range strings.Fields(`__future__ __main__ _thread abc aifc annotationlib antigravity argparse array ast
		asynchat asyncio asyncore atexit audioop base64 bdb binascii binhex bisect builtins bz2 cProfile calendar cgi
		cgitb chunk cmath cmd code codecs codeop collections colorsys compileall compression concurrent configparser
		contextlib contextvars copy copyreg crypt csv ctypes curses dataclasses datetime dbm decimal difflib dis
		distutils doctest email encodings ensurepip enum errno faulthandler fcntl filecmp fileinput fnmatch formatter
		fractions ftplib functools gc genericpath getopt getpass gettext glob graphlib grp gzip hashlib heapq hmac
		html http idlelib imaplib imghdr imp importlib inspect io ipaddress itertools json keyword lib2to3 linecache
		locale logging lzma mailbox mailcap marshal math mimetypes mmap modulefinder msilib msvcrt multiprocessing
		netrc nis nntplib nt ntpath nturl2path numbers opcode operator optparse os ossaudiodev parser pathlib pdb
		pickle pickletools pipes pkgutil platform plistlib poplib posix posixpath pprint profile pstats pty pwd
		py_compile pyclbr pydoc pydoc_data pyexpat queue quopri random re readline reprlib resource rlcompleter runpy
		sched secrets select selectors shelve shlex shutil signal site smtpd smtplib sndhdr socket socketserver spwd
		sqlite3 sre_compile sre_constants sre_parse ssl stat statistics string stringprep struct subprocess sunau
		symbol symtable sys sysconfig syslog tabnanny tarfile telnetlib tempfile termios test textwrap this
		threading time timeit tkinter token tokenize tomllib trace traceback tracemalloc tty turtle turtledemo types
		typing unicodedata unittest urllib uu uuid venv warnings wave weakref webbrowser winreg winsound wsgiref
		xdrlib xml xmlrpc zipapp zipfile zipimport zlib zoneinfo`) {
		names[name] = true
	}
	return names
}()
