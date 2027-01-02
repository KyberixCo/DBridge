//go:build gotreesitter_no_copyleft

package codeintel

import (
	"bytes"
	"path"

	ts "github.com/odvcencio/gotreesitter"
)

// jsTopLevelBindingCounts counts top-level bindings before admitting const
// and default function targets. An indirect export, complex exported name, or an escaped
// identifier can hide a competing name that this resolver does not model.
func (t treeSource) jsTopLevelBindingCounts(root *ts.Node, forDefault, provenExportSlots bool) map[string]int {
	if path.Ext(t.path) == ".cjs" || bytes.Contains(t.source, []byte(`\u`)) {
		return nil
	}
	counts := make(map[string]int)
	add := func(id *ts.Node) {
		if name := t.identifier(id); name != "" {
			counts[name]++
		}
	}
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		if t.kind(n) == "export_statement" {
			decl := t.field(n, "declaration")
			if decl == nil {
				if t.direct(n, "default") != nil || (forDefault && t.jsExportExcludesDefault(n)) ||
					(provenExportSlots && (t.direct(n, "export_clause") != nil ||
						t.direct(n, "*") != nil || t.direct(n, "namespace_export") != nil)) {
					continue
				}
				return nil
			}
			n = decl
		}
		switch t.kind(n) {
		case "lexical_declaration", "variable_declaration", "using_declaration":
			for j := 0; j < n.ChildCount(); j++ {
				item := n.Child(j)
				if t.kind(item) != "variable_declarator" {
					continue
				}
				id := t.field(item, "name")
				if t.kind(id) != "identifier" {
					return nil
				}
				add(id)
			}
		case "class_declaration", "abstract_class_declaration", "function_declaration", "generator_function_declaration":
			add(t.field(n, "name"))
		case "import_statement":
			clause := t.direct(n, "import_clause")
			add(t.direct(clause, "identifier"))
			add(t.direct(t.direct(clause, "namespace_import"), "identifier"))
			list := t.direct(clause, "named_imports")
			for j := 0; list != nil && j < list.ChildCount(); j++ {
				item := list.Child(j)
				if t.kind(item) != "import_specifier" {
					continue
				}
				id := t.field(item, "alias")
				if id == nil {
					id = t.field(item, "name")
				}
				add(id)
			}
		}
	}
	return counts
}
