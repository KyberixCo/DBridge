package codeintel

import (
	"context"
	"path"
	"strings"
)

// jsPendingSpecifier marks a module scope whose file is only known once the
// whole snapshot has been walked. NUL cannot occur in a file name.
const jsPendingSpecifier = "\x00"

// tsPendingSpecifier also starts with NUL, and marks a TypeScript importer.
const tsPendingSpecifier = "\x00\x00"

// Extensions this index can attach a specifier to, and the other ones a
// loader or bundler could pick instead, which make the specifier ambiguous.
var (
	jsSpecifierExtensions = []string{".js", ".mjs", ".jsx"}
	jsRivalExtensions     = []string{".cjs", ".json", ".ts", ".tsx", ".mts", ".cts", ".node"}
)

// resolveJSSpecifiers replaces extensionless and directory specifiers with the
// only file they can name. Files maps every walked entry to whether it is
// regular. An unresolved scope keeps its marker and therefore matches nothing.
func (i *Index) resolveJSSpecifiers(ctx context.Context, files map[string]bool) error {
	resolved := make(map[string]string)
	for pos := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := &i.references[pos]
		for _, key := range []*declarationKey{&ref.key, &ref.jsClass} {
			pending, marked := strings.CutPrefix(key.scope, jsPendingSpecifier)
			if !marked {
				continue
			}
			module, known := resolved[pending]
			if !known {
				if specifier, typeScript := strings.CutPrefix(pending, jsPendingSpecifier); typeScript {
					module = tsSpecifierFile(specifier, files)
				} else {
					module = jsSpecifierFile(pending, files)
				}
				resolved[pending] = module
			}
			if module != "" {
				key.scope = module
			}
		}
	}
	return nil
}

// jsSpecifierFile returns the single file named by stem, or "". A trailing
// slash restricts the specifier to a directory.
func jsSpecifierFile(specifier string, files map[string]bool) string {
	stem, directory := strings.CutSuffix(specifier, "/")
	index := path.Join(stem, "index")
	bases := []string{stem, index}
	if directory {
		bases = []string{index}
	} else if _, exact := files[stem]; exact {
		return ""
	}
	if _, manifest := files[path.Join(stem, "package.json")]; manifest {
		return ""
	}
	var found string
	for _, base := range bases {
		for _, extension := range jsRivalExtensions {
			if _, exists := files[base+extension]; exists {
				return ""
			}
		}
		for _, extension := range jsSpecifierExtensions {
			regular, exists := files[base+extension]
			if !exists {
				continue
			}
			if !regular || found != "" {
				return ""
			}
			found = base + extension
		}
	}
	return found
}

// TypeScript sources a specifier can name, and the extensions that compete
// with them. JavaScript and TypeScript are never mixed.
var (
	tsSpecifierExtensions = []string{".ts", ".tsx"}
	tsRivalExtensions     = []string{".d.ts", ".js", ".jsx", ".mjs", ".cjs", ".json", ".mts", ".cts", ".node"}
	// A JavaScript extension names the TypeScript source that emits it.
	tsEmittedSources = map[string][]string{
		".js": {".ts", ".tsx"}, ".jsx": {".tsx"}, ".mjs": {".mts"}, ".cjs": {".cts"},
	}
)

// tsSpecifierFile is jsSpecifierFile for a TypeScript importer.
func tsSpecifierFile(specifier string, files map[string]bool) string {
	stem, directory := strings.CutSuffix(specifier, "/")
	extension := path.Ext(stem)
	bases, extensions, rivals := []string{stem, path.Join(stem, "index")}, tsSpecifierExtensions, tsRivalExtensions
	if emitted := tsEmittedSources[extension]; emitted != nil && !directory {
		base := strings.TrimSuffix(stem, extension)
		bases, extensions = []string{base}, emitted
		rivals = []string{".js", ".jsx", ".d.ts"}
		switch extension {
		case ".mjs":
			rivals = []string{".mjs", ".d.mts"}
		case ".cjs":
			rivals = []string{".cjs", ".d.cts"}
		}
	} else {
		if directory {
			bases = bases[1:]
		} else if _, exact := files[stem]; exact {
			return ""
		}
		if _, manifest := files[path.Join(stem, "package.json")]; manifest {
			return ""
		}
	}
	var found string
	for _, base := range bases {
		for _, rival := range rivals {
			if _, exists := files[base+rival]; exists {
				return ""
			}
		}
		for _, candidate := range extensions {
			regular, exists := files[base+candidate]
			if !exists {
				continue
			}
			if !regular || found != "" {
				return ""
			}
			found = base + candidate
		}
	}
	return found
}
