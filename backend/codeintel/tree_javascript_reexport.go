//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// jsNamedReexports admits explicit relative forwarding alongside direct
// declarations when all outward names are known. A local export list or
// wildcard needs a different binding proof.
func (t treeSource) jsNamedReexports(root *ts.Node) (map[uint32]Reference, bool) {
	var refs map[uint32]Reference
	var directStatements []*ts.Node
	provenForwarding := false
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		if t.kind(statement) != "export_statement" {
			continue
		}
		clause := t.direct(statement, "export_clause")
		if clause == nil {
			directStatements = append(directStatements, statement)
			continue
		}
		module := t.jsImportModule(statement)
		if module == "" || t.direct(statement, "import_attribute") != nil {
			return nil, false
		}
		provenForwarding = true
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
			from, name := t.jsReexportName(source), t.jsReexportName(out)
			if from == "" || name == "" {
				return nil, false
			}
			if refs == nil {
				refs = make(map[uint32]Reference)
			}
			refs[item.StartByte()] = Reference{
				Location: t.location(out), Name: name, Kind: jsReexportKind,
				key: declarationKey{"js-export", module, from},
			}
		}
	}
	if !provenForwarding || len(directStatements) == 0 {
		return refs, provenForwarding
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
	return refs, true
}

func (t treeSource) jsReserveDirectExportNames(statement *ts.Node, names map[string]bool) bool {
	if t.direct(statement, "default") != nil {
		names["default"] = true
		return true
	}
	decl := t.field(statement, "declaration")
	switch t.kind(decl) {
	case "function_declaration", "generator_function_declaration", "class_declaration":
		name := t.jsReexportName(t.field(decl, "name"))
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
			name := t.jsReexportName(t.field(item, "name"))
			if name == "" {
				return false
			}
			names[name] = true
		}
		return true
	}
	return false
}

func (t treeSource) jsReexportName(n *ts.Node) string {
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
