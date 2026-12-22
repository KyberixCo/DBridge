//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// jsNamedReexports admits modules whose export statements all use explicit,
// relative named forwarding. Mixed and wildcard exports need a broader
// uniqueness proof that is not supplied by this rule.
func (t treeSource) jsNamedReexports(root *ts.Node) map[uint32]Reference {
	var refs map[uint32]Reference
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		if t.kind(statement) != "export_statement" {
			continue
		}
		clause := t.direct(statement, "export_clause")
		module := t.jsImportModule(statement)
		if clause == nil || module == "" || t.direct(statement, "import_attribute") != nil {
			return nil
		}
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
				return nil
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
	return refs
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
