//go:build gotreesitter_no_copyleft

package codeintel

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type jsNamespace struct {
	module     string
	exported   string // ESM namespace slot or destructured CommonJS member.
	nameOffset uint32
}

func (t treeSource) jsNamespaceImports(root *ts.Node) map[string]jsNamespace {
	candidates := make(map[string]jsNamespace)
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		if t.kind(n) != "import_statement" || t.direct(n, "import_attribute") != nil || t.typeOnly(n) {
			continue
		}
		clause := t.direct(n, "import_clause")
		module := t.jsImportModule(n)
		if clause == nil || module == "" {
			continue
		}
		if id := t.direct(t.direct(clause, "namespace_import"), "identifier"); t.identifier(id) != "" {
			candidates[t.identifier(id)] = jsNamespace{module: module, nameOffset: id.StartByte()}
		}
		list := t.direct(clause, "named_imports")
		for j := 0; list != nil && j < list.ChildCount(); j++ {
			if spec := list.Child(j); t.kind(spec) == "import_specifier" && !t.typeOnly(spec) {
				id, remote := t.jsNamedImportBinding(spec)
				if name := t.identifier(id); name != "" && remote != "" && remote != "default" {
					candidates[name] = jsNamespace{module, remote, id.StartByte()}
				}
			}
		}
	}
	return t.jsUnshadowedNamespaces(root, candidates, false)
}

func (t treeSource) jsUnshadowedNamespaces(root *ts.Node, candidates map[string]jsNamespace, commonJS bool) map[string]jsNamespace {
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
		kind := t.jsBindingKind(n, n.Parent())
		switch kind {
		case "with_statement":
			return nil
		case "identifier", "shorthand_property_identifier_pattern", "shorthand_property_identifier":
			// A CommonJS receiver can be exposed without an explicit value
			// node in an object-literal shorthand, e.g. {api}.
			if kind == "shorthand_property_identifier" && !commonJS {
				break
			}
			name := n.Text(t.source)
			if strings.ContainsRune(name, '\\') || name == "eval" {
				return nil
			}
			if commonJS && (name == "arguments" || (name == "require" && !t.jsDirectCallee(n))) {
				return nil
			}
			if binding, ok := candidates[name]; ok && n.StartByte() != binding.nameOffset {
				allowed := t.jsNamespaceReceiverRead(n, !commonJS) || (binding.exported != "" && t.jsNamedImportSource(n)) ||
					(tsSourceFile(t.path) && t.tsHeritageRead(n))
				if commonJS && binding.exported != "" {
					allowed = t.jsDirectCallee(n)
				}
				if !allowed {
					delete(candidates, name)
				}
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

func (t treeSource) jsNamedImportSource(n *ts.Node) bool {
	parent := n.Parent()
	return t.kind(parent) == "import_specifier" && t.field(parent, "alias") != nil &&
		sameSpan(t.field(parent, "name"), n)
}

// A computed or optional call does not support a destination, but merely
// using the namespace as its receiver does not create another binding.
func (t treeSource) jsNamespaceReceiverRead(n *ts.Node, nested bool) bool {
	for depth := 0; depth < 16; depth++ {
		access := n.Parent()
		switch t.kind(access) {
		case "member_expression", "subscript_expression":
			if !sameSpan(t.field(access, "object"), n) {
				return false
			}
		default:
			return false
		}
		switch call := access.Parent(); t.kind(call) {
		case "call_expression":
			return sameSpan(t.field(call, "function"), access)
		case "new_expression":
			// CommonJS classes are not resolved.
			if nested {
				return sameSpan(t.field(call, "constructor"), access)
			}
		}
		if !nested {
			return false
		}
		n = access
	}
	return false
}

func (t treeSource) jsNamespaceCallee(n *ts.Node, nested bool) (*ts.Node, string) {
	if t.kind(n) != "call_expression" || t.direct(n, "optional_chain") != nil {
		return nil, ""
	}
	return t.jsMemberPath(t.field(n, "function"), nested)
}

// jsMemberPath splits a plain member chain rooted at an identifier.
func (t treeSource) jsMemberPath(callee *ts.Node, nested bool) (*ts.Node, string) {
	var members []string
	for t.kind(callee) == "member_expression" {
		if len(members) >= 15 || (!nested && len(members) != 0) || t.direct(callee, "optional_chain") != nil {
			return nil, ""
		}
		property := t.field(callee, "property")
		if t.kind(property) != "property_identifier" {
			return nil, ""
		}
		name := t.identifier(property)
		if name == "" || strings.ContainsRune(name, '\\') {
			return nil, ""
		}
		members = append(members, name)
		callee = t.field(callee, "object")
	}
	if t.kind(callee) != "identifier" || len(members) == 0 {
		return nil, ""
	}
	slices.Reverse(members)
	return callee, strings.Join(members, ".")
}
