//go:build gotreesitter_no_copyleft

package codeintel

import (
	"path"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// jsExportAliases admits explicit relative forwarding and local export
// specifiers alongside direct declarations when all outward names are known.
// One bare wildcard can coexist with those slots. Multiple wildcards are
// admitted only in a forwarding-only module.
func (t treeSource) jsExportAliases(root *ts.Node) (map[uint32]Reference, bool) {
	if path.Ext(t.path) == ".cjs" {
		return nil, false
	}
	var refs map[uint32]Reference
	var directStatements []*ts.Node
	provenAliases := false
	var starStatement *ts.Node
	var star Reference
	var extraStars map[uint32]Reference
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		if t.kind(statement) != "export_statement" {
			continue
		}
		clause := t.direct(statement, "export_clause")
		if clause == nil {
			if t.direct(statement, "*") != nil {
				ref, ok := t.jsModuleForward(statement)
				if !ok || ref.key.domain != jsStarExportBinding {
					return nil, false
				}
				if starStatement == nil {
					starStatement, star = statement, ref
				} else {
					if extraStars == nil {
						extraStars = make(map[uint32]Reference)
					}
					extraStars[statement.StartByte()] = ref
				}
				continue
			}
			directStatements = append(directStatements, statement)
			continue
		}
		domain, module := jsLocalExportBinding, t.path
		if t.field(statement, "source") != nil {
			domain, module = "js-export", t.jsImportModule(statement)
			if module == "" || t.direct(statement, "import_attribute") != nil {
				return nil, false
			}
		}
		provenAliases = true
		for j := 0; j < clause.ChildCount(); j++ {
			item := clause.Child(j)
			if t.kind(item) != "export_specifier" {
				continue
			}
			source := t.field(item, "name")
			out := t.field(item, "alias")
			if out == nil {
				out = source
			}
			from, name := t.jsModuleExportName(source), t.jsModuleExportName(out)
			if from == "" || name == "" {
				return nil, false
			}
			if refs == nil {
				refs = make(map[uint32]Reference)
			}
			refs[item.StartByte()] = Reference{
				Location: t.location(out), Name: name, Kind: jsReexportKind,
				key: declarationKey{domain, module, from},
			}
		}
	}
	if len(extraStars) != 0 {
		if provenAliases || len(directStatements) != 0 {
			return nil, false
		}
		extraStars[starStatement.StartByte()] = star
		return extraStars, false
	}
	if !provenAliases && starStatement == nil {
		if len(directStatements) == 1 {
			statement := directStatements[0]
			if ref, ok := t.jsModuleForward(statement); ok {
				return map[uint32]Reference{statement.StartByte(): ref}, false
			}
		}
		return nil, false
	}
	if len(directStatements) == 0 && starStatement == nil {
		return refs, true
	}
	directNames := make(map[string]bool)
	for _, statement := range directStatements {
		if !t.jsReserveDirectExportNames(statement, directNames) {
			return nil, false
		}
	}
	for offset, ref := range refs {
		if directNames[ref.Name] {
			// Keep the occurrence, but reserve this outward slot as ambiguous.
			ref.key = declarationKey{}
			refs[offset] = ref
		}
	}
	if starStatement != nil {
		for _, ref := range refs {
			directNames[ref.Name] = true
		}
		if len(directNames) != 0 {
			star.jsStarReserved = &jsStarReservation{names: directNames}
		}
		if refs == nil {
			refs = make(map[uint32]Reference)
		}
		refs[starStatement.StartByte()] = star
	}
	return refs, true
}

// A closed direct catalog proves absence as well as presence. It is not
// available for alias lists, wildcards, or unmodeled outward declarations.
func (t treeSource) jsDirectExportCatalog(root *ts.Node) *jsStarReservation {
	names := make(map[string]bool)
	exported := false
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		if t.kind(statement) != "export_statement" {
			continue
		}
		exported = true
		if clause := t.direct(statement, "export_clause"); clause != nil &&
			t.field(statement, "source") == nil && t.direct(clause, "export_specifier") == nil {
			continue // An empty local export clause declares no outward slot.
		}
		if !t.jsReserveDirectExportNames(statement, names) {
			return nil
		}
	}
	// A .js/.jsx file without export syntax need not be ESM.
	if !exported && path.Ext(t.path) != ".mjs" {
		return nil
	}
	return &jsStarReservation{names: names}
}

func (t treeSource) jsModuleForward(statement *ts.Node) (Reference, bool) {
	origin := t.jsImportModule(statement)
	if origin == "" || t.direct(statement, "import_attribute") != nil {
		return Reference{}, false
	}
	if namespace := t.direct(statement, "namespace_export"); namespace != nil {
		id := t.direct(namespace, "identifier")
		if name := t.jsModuleExportName(id); name != "" && name != "default" {
			return Reference{Location: t.location(id), Name: name, Kind: jsReexportKind,
				key: declarationKey{jsNamespaceExport, origin, ""}}, true
		}
		return Reference{}, false
	}
	if star := t.direct(statement, "*"); star != nil {
		return Reference{Location: t.location(star), Name: "*", Kind: jsReexportKind,
			key: declarationKey{jsStarExportBinding, origin, ""}}, true
	}
	return Reference{}, false
}

func (r *treeResolver) bindJSLocalExports() {
	for offset, ref := range r.jsReexports {
		name := ref.key.name
		if ref.key.domain != jsLocalExportBinding || r.jsExportBindingCounts[name] != 1 {
			continue
		}
		if imported := r.imports[name]; imported.domain == "js-export" {
			ref.key = imported
			r.jsReexports[offset] = ref
			continue
		}
		if r.jsLocalExportNames == nil {
			r.jsLocalExportNames = make(map[string]bool)
		}
		r.jsLocalExportNames[name] = true
	}
}

func (r *treeResolver) jsIsLocalExport(n *ts.Node, symbol Symbol) bool {
	if symbol.Kind != "function" || !r.jsLocalExportNames[symbol.Name] ||
		r.identifier(r.field(n, "name")) != symbol.Name {
		return false
	}
	parent := n.Parent()
	switch r.kind(n) {
	case "function_declaration", "generator_function_declaration":
	case "variable_declarator":
		if r.kind(parent) != "lexical_declaration" || r.direct(parent, "const") == nil {
			return false
		}
		parent = parent.Parent()
	default:
		return false
	}
	if r.kind(parent) == "export_statement" {
		parent = parent.Parent()
	}
	return r.kind(parent) == "program"
}

func (t treeSource) jsReserveDirectExportNames(statement *ts.Node, names map[string]bool) bool {
	if t.direct(statement, "default") != nil {
		names["default"] = true
		return true
	}
	decl := t.field(statement, "declaration")
	switch t.kind(decl) {
	case "function_declaration", "generator_function_declaration", "class_declaration":
		name := t.jsModuleExportName(t.field(decl, "name"))
		if name == "" {
			return false
		}
		names[name] = true
		return true
	case "lexical_declaration", "variable_declaration":
		for i := 0; i < decl.ChildCount(); i++ {
			item := decl.Child(i)
			if t.kind(item) != "variable_declarator" {
				continue
			}
			name := t.jsModuleExportName(t.field(item, "name"))
			if name == "" {
				return false
			}
			names[name] = true
		}
		return true
	}
	return false
}

func (t treeSource) jsModuleExportName(n *ts.Node) string {
	if t.kind(n) == "default" {
		return "default"
	}
	if t.kind(n) == "identifier" {
		name := t.identifier(n)
		if !strings.ContainsRune(name, '\\') {
			return name
		}
	}
	return ""
}
