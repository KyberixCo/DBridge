//go:build gotreesitter_no_copyleft

package codeintel

import (
	"path"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// TypeScript files reuse the JavaScript resolver. This file holds only what
// the added syntax needs so that it cannot yield a destination JavaScript
// rules would not have proven.

// tsDeclarationFile reports whether a file only describes types and values
// implemented elsewhere, such as lib.d.ts or styles.d.css.ts.
func tsDeclarationFile(name string) bool {
	base := path.Base(name)
	switch path.Ext(base) {
	case ".ts":
		return strings.HasSuffix(base, ".d.ts") || strings.Contains(base, ".d.")
	case ".mts", ".cts":
		return strings.HasSuffix(strings.TrimSuffix(base, path.Ext(base)), ".d")
	}
	return false
}

func tsSourceFile(name string) bool {
	switch path.Ext(name) {
	case ".ts", ".tsx", ".mts", ".cts":
		return true
	}
	return false
}

type tsFacts struct {
	// tainted names are declared in a way that can merge with, overload or
	// stand in for a runtime value, so none of them is a destination.
	tainted map[string]bool
	// scopes are namespaces and ambient declarations. Names inside them may
	// refer to members declared elsewhere.
	scopes [][2]uint32
}

func (f *tsFacts) scoped(n *ts.Node) bool {
	for _, scope := range f.scopes {
		if n.StartByte() >= scope[0] && n.EndByte() <= scope[1] {
			return true
		}
	}
	return false
}

func (t treeSource) tsCollectFacts(root *ts.Node) *tsFacts {
	facts := &tsFacts{tainted: make(map[string]bool)}
	classes, interfaces := make(map[string]bool), make(map[string]bool)
	type item struct {
		node    *ts.Node
		ambient bool
	}
	stack := []item{{node: root}}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := at.node
		id := t.field(n, "name")
		switch t.kind(n) {
		case "ambient_declaration":
			at.ambient = true
			facts.scopes = append(facts.scopes, [2]uint32{n.StartByte(), n.EndByte()})
		case "internal_module", "module":
			// A namespace named A.B introduces A.
			for t.kind(id) == "nested_identifier" || t.kind(id) == "member_expression" {
				id = id.NamedChild(0)
			}
			facts.tainted[t.identifier(id)] = true
			facts.scopes = append(facts.scopes, [2]uint32{n.StartByte(), n.EndByte()})
		case "function_signature", "enum_declaration":
			facts.tainted[t.identifier(id)] = true
		case "class_declaration", "abstract_class_declaration":
			classes[t.identifier(id)] = true
		case "interface_declaration":
			interfaces[t.identifier(id)] = true
		}
		if at.ambient && id != nil {
			facts.tainted[t.identifier(id)] = true
		}
		for i := 0; i < n.ChildCount(); i++ {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, item{child, at.ambient})
			}
		}
	}
	for name := range classes {
		if interfaces[name] {
			facts.tainted[name] = true
		}
	}
	return facts
}

// typeOnly reports an import or export that introduces no runtime value.
func (t treeSource) typeOnly(n *ts.Node) bool {
	return t.direct(n, "type") != nil || t.direct(n, "typeof") != nil
}

// tsWrapped returns the expression inside a type-only wrapper, or n itself.
func (t treeSource) tsWrapped(n *ts.Node) *ts.Node {
	kind := t.kind(n)
	switch kind {
	case "as_expression", "satisfies_expression", "non_null_expression", "type_assertion", "instantiation_expression":
	default:
		return n
	}
	var inner *ts.Node
	for i := 0; i < n.ChildCount(); i++ {
		child := n.Child(i)
		if child == nil || !child.IsNamed() || t.kind(child) == "comment" {
			continue
		}
		inner = child
		// <T>x puts the expression last; every other wrapper puts it first.
		if kind != "type_assertion" {
			break
		}
	}
	return inner
}

// tsHeritageRead reports that n qualifies a type or a class base. Neither
// declares nor assigns a value binding.
func (t treeSource) tsHeritageRead(n *ts.Node) bool {
	if t.kind(n.Parent()) == "nested_type_identifier" {
		return true
	}
	for depth := 0; depth < 16; depth++ {
		parent := n.Parent()
		switch t.kind(parent) {
		case "member_expression":
			if !sameSpan(t.field(parent, "object"), n) {
				return false
			}
			n = parent
		case "extends_clause":
			return true
		default:
			return false
		}
	}
	return false
}

// jsBindingKind treats a TypeScript class name, which parses as a type
// identifier, like the identifier that binds the value in JavaScript.
func (t treeSource) jsBindingKind(n, parent *ts.Node) string {
	kind := t.kind(n)
	if kind == "type_identifier" && sameSpan(t.field(parent, "name"), n) {
		switch t.kind(parent) {
		case "class_declaration", "abstract_class_declaration", "class":
			return "identifier"
		}
	}
	return kind
}

// tsParameterProperty returns the field a constructor parameter declares.
func (t treeSource) tsParameterProperty(parameter *ts.Node) string {
	if t.direct(parameter, "accessibility_modifier") == nil && t.direct(parameter, "readonly") == nil &&
		t.direct(parameter, "override_modifier") == nil {
		return ""
	}
	return t.identifier(t.field(parameter, "pattern"))
}
