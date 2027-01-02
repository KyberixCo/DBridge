//go:build gotreesitter_no_copyleft

package codeintel

import (
	"path"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// jsExportAliases admits explicit relative forwarding and local export
// specifiers, namespace exports and bare relative wildcards alongside direct declarations when
// all explicit outward names are known.
func (t treeSource) jsExportAliases(root *ts.Node) (map[uint32]Reference, bool, *jsStarReservation) {
	if path.Ext(t.path) == ".cjs" {
		return nil, false, nil
	}
	var refs map[uint32]Reference
	var directStatements []*ts.Node
	provenAliases := false
	var stars map[uint32]Reference
	var namespaces map[string]int
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		if t.kind(statement) != "export_statement" {
			continue
		}
		clause := t.direct(statement, "export_clause")
		typeOnly := t.typeOnly(statement)
		if clause == nil {
			// A type wildcard is not modeled, so the module forwards nothing.
			if typeOnly {
				return nil, false, nil
			}
			if t.direct(statement, "namespace_export") != nil || t.direct(statement, "*") != nil {
				ref, ok := t.jsModuleForward(statement)
				if !ok {
					return nil, false, nil
				}
				offset := statement.StartByte()
				if ref.key.domain == jsNamespaceExport {
					if refs == nil {
						refs = make(map[uint32]Reference)
					}
					if namespaces == nil {
						namespaces = make(map[string]int)
					}
					namespaces[ref.Name]++
					refs[offset] = ref
					provenAliases = true
				} else {
					if stars == nil {
						stars = make(map[uint32]Reference)
					}
					stars[offset] = ref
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
				return nil, false, nil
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
				return nil, false, nil
			}
			if refs == nil {
				refs = make(map[uint32]Reference)
			}
			refs[item.StartByte()] = Reference{
				Location: t.location(out), Name: name, Kind: jsReexportKind,
				key: declarationKey{domain, module, from},
			}
			if typeOnly || t.typeOnly(item) {
				// Keep the outward slot reserved without a destination.
				ref := refs[item.StartByte()]
				ref.key = declarationKey{}
				refs[item.StartByte()] = ref
			}
		}
	}
	if !provenAliases && len(stars) == 0 {
		return nil, false, nil
	}
	directNames := make(map[string]bool)
	for _, statement := range directStatements {
		if !t.jsReserveDirectExportNames(statement, directNames) {
			return nil, false, nil
		}
	}
	for _, ref := range refs {
		if ref.key.domain != jsNamespaceExport && namespaces[ref.Name] != 0 {
			namespaces[ref.Name]++
		}
	}
	for offset, ref := range refs {
		if directNames[ref.Name] || namespaces[ref.Name] > 1 {
			// Keep the occurrence, but reserve this outward slot as ambiguous.
			ref.key = declarationKey{}
			refs[offset] = ref
		}
	}
	for _, ref := range refs {
		directNames[ref.Name] = true
	}
	if len(stars) != 0 {
		var reserved *jsStarReservation
		if len(directNames) != 0 {
			reserved = &jsStarReservation{names: directNames}
		}
		if refs == nil {
			refs = make(map[uint32]Reference)
		}
		for offset, star := range stars {
			star.jsStarReserved = reserved
			refs[offset] = star
		}
		return refs, len(stars) == 1 || len(directNames) != 0, nil
	}
	if len(refs) == 0 {
		return refs, true, nil
	}
	return refs, true, &jsStarReservation{names: directNames, indirect: true}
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
	if (symbol.Kind != "function" && symbol.Kind != "class") || !r.jsLocalExportNames[symbol.Name] ||
		r.identifier(r.field(n, "name")) != symbol.Name {
		return false
	}
	parent := n.Parent()
	switch r.kind(n) {
	case "function_declaration", "generator_function_declaration", "class_declaration":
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
	case "function_declaration", "generator_function_declaration", "class_declaration",
		"abstract_class_declaration", "function_signature", "interface_declaration",
		"type_alias_declaration", "enum_declaration":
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
	// TypeScript names classes and types with type identifiers.
	if kind := t.kind(n); kind == "identifier" || kind == "type_identifier" {
		name := t.identifier(n)
		if !strings.ContainsRune(name, '\\') {
			return name
		}
	}
	return ""
}
