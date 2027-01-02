// Package codeintel builds local, read-only source indexes. It does not execute
// source files or resolve a caller-supplied path to a filesystem.
package codeintel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode"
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
	// First and last lines of the whole declaration, which may start above
	// Line with keywords, annotations or decorators.
	StartLine int `json:"startLine,omitempty"`
	EndLine   int `json:"endLine,omitempty"`

	key                declarationKey
	goDecl             *goDecl
	eligible           bool
	jsDefaultExport    bool
	jsLocalExport      bool
	jsReexportable     bool
	javaPublicType     bool
	javaStaticScope    string
	javaStaticMethod   bool
	javaInstanceMethod bool
	jsClassScope       string // Set only for a JavaScript class destination.
	tsType             bool   // Unique top-level TypeScript type declaration.
}

// Reference is a syntactic occurrence. Target is present only when the
// supported static rules identify a unique declaration.
type Reference struct {
	Location
	Name   string  `json:"name"`
	Kind   string  `json:"kind"`
	Caller string  `json:"caller,omitempty"`
	Target *Symbol `json:"target,omitempty"`

	key            declarationKey
	goUse          *goUse
	ts             *tsUse
	tsModule       *tsModule
	jsStarReserved *jsStarReservation
	jsUse          jsUse
	jsClass        declarationKey // Class reading of a static method call.
	jsMember       string
	py             *pyUse
	pyModule       *pyModule
	pyTarget       *Symbol
	sh             *shUse
	shModule       *shModule
	shTarget       *Symbol
	ps             *psUse
	psModule       *psModule
	psTarget       *Symbol
	sqlTarget      *Symbol
	pl             *plUse
	plTarget       *Symbol
	hidden         bool // Module fact that is not a reported occurrence.
}

// SkippedSource identifies a supported source omitted from this snapshot.
type SkippedSource struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

var (
	errParserLimit  = errors.New("parser resource limit")
	errParserSyntax = errors.New("parser syntax error")
)

type extract func(string, []byte) ([]Symbol, []Reference, error)

// Index is one immutable snapshot of source. It retains extracted metadata,
// not source contents.
type Index struct {
	symbols             []Symbol
	references          []Reference
	skipped             []SkippedSource
	partial             []string // Parsed with errors: facts may be missing.
	targets             map[declarationKey]declarationTarget
	jsStarOrigins       map[string]string
	jsMixedStarOrigins  map[declarationKey]string
	jsNamespaceOrigins  map[declarationKey]string
	javaStaticUncertain bool
	javaTypeUncertain   bool
	golang              goSnapshot
	tsModules           map[string]*tsModule
	pyModules           map[string]*pyModule
	shModules           map[string]*shModule
	psModules           map[string]*psModule
	sql                 sqlCatalog
	plModules           map[string]*plModule
	digests             map[string][sha256.Size]byte // Content of each parsed file.
	positions           map[Location]int             // Declaration to its symbol.
}

// Build indexes supported regular files from repository. The filesystem must
// already be confined by its owner; Build does not follow directory symlinks.
func Build(ctx context.Context, repository fs.FS) (*Index, error) {
	return build(ctx, repository, parserFor)
}

func build(ctx context.Context, repository fs.FS, parserFor func(string) extract) (*Index, error) {
	index := &Index{}
	var entries, totalBytes int
	files := make(map[string]bool) // Walked entry to whether it is regular.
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
		files[name] = entry.Type().IsRegular()
		if entry.Name() == "go.mod" {
			// A go.mod that cannot be read still bounds its module.
			var content []byte
			if entry.Type().IsRegular() {
				if content, err = readSource(repository, name); err != nil {
					return fmt.Errorf("read %s: %w", name, err)
				}
				if totalBytes += len(content); totalBytes > maxIndexBytes {
					return fmt.Errorf("source index exceeds %d bytes", maxIndexBytes)
				}
				if len(content) > maxFileBytes {
					content = nil
				}
			}
			index.golang.addModule(path.Dir(name), content)
			return nil
		}
		if path.Ext(name) == ".go" && !entry.Type().IsRegular() && !strings.HasPrefix(entry.Name(), ".") {
			index.golang.skip(name)
		}
		// An unread SQL file may declare or remove any name.
		if isSQLSource(name) && !entry.Type().IsRegular() && !strings.HasPrefix(entry.Name(), ".") {
			index.sql.off = true
		}
		parse := parserFor(name)
		// An SQL file with no parser, such as one ending in .SQL, still
		// declares and removes names.
		unparsed := parse == nil && isSQLSource(name)
		if (parse == nil && !unparsed) || !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), ".") {
			return nil
		}
		content, err := readSource(repository, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		javaFile := path.Ext(name) == ".java"
		if javaFile && (path.Base(name) == "module-info.java" || bytes.Contains(content, []byte(`\u`)) || len(content) > maxFileBytes) {
			// A flat parsed Java namespace cannot establish visibility or
			// uniqueness when modules, lexical escapes, or omissions exist.
			index.javaStaticUncertain = true
		}
		if javaFile && !index.javaTypeUncertain {
			index.javaTypeUncertain = bytes.IndexFunc(content, javaIdentifierIgnorable) >= 0
		}
		totalBytes += len(content)
		if totalBytes > maxIndexBytes {
			return fmt.Errorf("source index exceeds %d bytes", maxIndexBytes)
		}
		if isSQLSource(name) {
			if len(content) > maxFileBytes {
				index.sql.off = true
			} else {
				index.sql.add(name, content)
			}
		}
		if unparsed {
			return nil
		}
		if len(content) > maxFileBytes {
			if path.Ext(name) == ".go" {
				index.golang.skip(name)
			}
			index.skipped = append(index.skipped, SkippedSource{Path: name, Reason: "file_size_limit"})
			return nil
		}
		symbols, refs, err := parse(name, content)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		switch {
		case errors.Is(err, errParserLimit):
			index.javaStaticUncertain = index.javaStaticUncertain || javaFile
			index.skipped = append(index.skipped, SkippedSource{Path: name, Reason: "parser_resource_limit"})
			return nil
		case errors.Is(err, errParserSyntax):
			index.javaStaticUncertain = index.javaStaticUncertain || javaFile
			index.skipped = append(index.skipped, SkippedSource{Path: name, Reason: "syntax_error"})
			return nil
		case err != nil:
			return fmt.Errorf("index %s: %w", name, err)
		}
		if index.digests == nil {
			index.digests = make(map[string][sha256.Size]byte)
			index.positions = make(map[Location]int)
		}
		index.digests[name] = sha256.Sum256(content)
		for n, symbol := range symbols {
			index.positions[symbol.Location] = len(index.symbols) + n
		}
		index.symbols = append(index.symbols, symbols...)
		for _, ref := range refs {
			if ref.Kind == partialKind {
				index.partial = append(index.partial, name)
				continue
			}
			if ref.Kind == goPackageKind {
				index.golang.addPackage(name, ref.goUse.file)
				continue
			}
			if ref.Kind == tsModuleKind {
				if index.tsModules == nil {
					index.tsModules = make(map[string]*tsModule)
				}
				index.tsModules[name] = ref.tsModule
				continue
			}
			if ref.Kind == pyModuleKind {
				if index.pyModules == nil {
					index.pyModules = make(map[string]*pyModule)
				}
				index.pyModules[name] = ref.pyModule
				continue
			}
			if ref.Kind == shModuleKind {
				if index.shModules == nil {
					index.shModules = make(map[string]*shModule)
				}
				index.shModules[name] = ref.shModule
				continue
			}
			if ref.Kind == plsqlModuleKind {
				if index.plModules == nil {
					index.plModules = make(map[string]*plModule)
				}
				index.plModules[name] = ref.pl.module
				continue
			}
			if ref.Kind == sqlPostgresKind {
				if index.sql.postgres == nil {
					index.sql.postgres = make(map[string]bool)
				}
				index.sql.postgres[name] = true
				continue
			}
			if ref.Kind == psModuleKind {
				if index.psModules == nil {
					index.psModules = make(map[string]*psModule)
				}
				index.psModules[name] = ref.psModule
				continue
			}
			index.references = append(index.references, ref)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := index.golang.resolveImports(ctx); err != nil {
		return nil, err
	}
	if err := index.resolveJSSpecifiers(ctx, files); err != nil {
		return nil, err
	}
	if err := index.collectTargets(ctx); err != nil {
		return nil, err
	}
	if err := index.resolveTypeScript(ctx, files); err != nil {
		return nil, err
	}
	if err := index.resolvePython(ctx, files); err != nil {
		return nil, err
	}
	if err := index.resolveBash(ctx, files); err != nil {
		return nil, err
	}
	if err := index.resolvePowerShell(ctx, files); err != nil {
		return nil, err
	}
	if err := index.resolveSQL(ctx); err != nil {
		return nil, err
	}
	if err := index.resolvePLSQL(ctx); err != nil {
		return nil, err
	}
	index.references = slices.DeleteFunc(index.references, func(ref Reference) bool {
		return ref.Kind == jsDirectExportCatalogKind || ref.hidden
	})
	return index, nil
}

func readSource(repository fs.FS, name string) ([]byte, error) {
	// Opening a named pipe blocks until a writer shows up, so look first.
	info, err := fs.Stat(repository, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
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
	return treeParserFor(path.Ext(name))
}

// SkippedSources returns a copy of the omissions reported by per-file parsing.
func (i *Index) SkippedSources() []SkippedSource {
	return slices.Clone(i.skipped)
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
			key := ref.key
			if ref.Kind == jsReexportKind {
				key = ref.jsReexportKey()
			}
			if target, ok := i.occurrenceTarget(ref, key); ok {
				// Resolvers may state only the position of a declaration.
				if declared, found := i.declarationAt(target.Location); found {
					target.StartLine, target.EndLine = declared.StartLine, declared.EndLine
				}
				// Do not expose a pointer into the snapshot.
				ref.Target = &target
			}
			out = append(out, ref)
		}
	}
	return out
}

// JLS 3.8 ignores these characters when comparing identifiers. Until the
// index normalizes Java names, a spelling anywhere can hide an indexed
// alternative or a shadowing declaration for a direct type reference.
func javaIdentifierIgnorable(r rune) bool {
	return r <= 0x08 || (r >= 0x0e && r <= 0x1b) ||
		(r >= 0x7f && r <= 0x9f) || (r > 0x9f && unicode.Is(unicode.Cf, r))
}
