//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type jsNamespace struct {
	module     string
	nameOffset uint32
}

func (t treeSource) jsNamespaceImports(root *ts.Node) map[string]jsNamespace {
	candidates := make(map[string]jsNamespace)
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		if t.kind(n) != "import_statement" || t.direct(n, "import_attribute") != nil {
			continue
		}
		clause := t.direct(t.direct(n, "import_clause"), "namespace_import")
		id := t.direct(clause, "identifier")
		if name := t.identifier(id); name != "" {
			if module := t.jsImportModule(n); module != "" {
				candidates[name] = jsNamespace{module, id.StartByte()}
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}

	// Apart from its own declaration and direct uses as call receivers,
	// every occurrence of the binding is potentially another declaration.
	stack := []*ts.Node{root}
	for len(stack) > 0 && len(candidates) > 0 {
		last := len(stack) - 1
		n := stack[last]
		stack = stack[:last]
		switch t.kind(n) {
		case "with_statement":
			return nil
		case "identifier", "shorthand_property_identifier_pattern":
			name := n.Text(t.source)
			if strings.ContainsRune(name, '\\') || name == "eval" {
				return nil
			}
			if binding, ok := candidates[name]; ok && n.StartByte() != binding.nameOffset && !t.jsNamespaceReceiverRead(n) {
				delete(candidates, name)
			}
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	return candidates
}

// A computed or optional call does not support a destination, but merely
// using the namespace as its receiver does not create another binding.
func (t treeSource) jsNamespaceReceiverRead(n *ts.Node) bool {
	access := n.Parent()
	switch t.kind(access) {
	case "member_expression", "subscript_expression":
		call := access.Parent()
		return t.kind(call) == "call_expression" &&
			sameSpan(t.field(access, "object"), n) &&
			sameSpan(t.field(call, "function"), access)
	default:
		return false
	}
}

func (t treeSource) jsNamespaceCallee(n *ts.Node) (*ts.Node, string) {
	if t.kind(n) != "call_expression" || t.direct(n, "optional_chain") != nil {
		return nil, ""
	}
	callee := t.field(n, "function")
	if t.kind(callee) != "member_expression" || t.direct(callee, "optional_chain") != nil {
		return nil, ""
	}
	object, property := t.field(callee, "object"), t.field(callee, "property")
	if t.kind(object) != "identifier" || t.kind(property) != "property_identifier" {
		return nil, ""
	}
	name := t.identifier(property)
	if name == "" || strings.ContainsRune(name, '\\') {
		return nil, ""
	}
	return object, name
}
