//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type javaOwnerUse uint8

const (
	javaStaticUse javaOwnerUse = 1 << iota
	javaConstructorUse
	javaTypeUse
)

type javaOwnerCandidate struct {
	qualified string
	uses      javaOwnerUse
}

func (c javaOwnerCandidate) forUse(use javaOwnerUse) string {
	if c.uses&use == 0 {
		return ""
	}
	return c.qualified
}

// javaReceiverOwners maps simple names to candidate types. Explicit imports
// take precedence over the current package. Each occurrence may rule out a
// target for one or more uses; an arbitrary occurrence might be shadowing.
func (t treeSource) javaReceiverOwners(root *ts.Node, packageName string) map[string]javaOwnerCandidate {
	imports := make(map[string]string)
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		if t.kind(n) != "import_declaration" {
			continue
		}
		if t.direct(n, "static") != nil || t.direct(n, "asterisk") != nil {
			return nil
		}
		qualified := t.javaPath(n)
		if split := strings.LastIndexByte(qualified, '.'); split >= 0 {
			name := qualified[split+1:]
			if _, exists := imports[name]; exists {
				imports[name] = ""
			} else {
				imports[name] = qualified
			}
		}
	}
	if len(imports) == 0 && packageName == "" {
		return nil
	}

	seen := make(map[string]javaOwnerUse)
	stack := []*ts.Node{root}
	for len(stack) > 0 {
		last := len(stack) - 1
		n := stack[last]
		stack = stack[:last]
		switch t.kind(n) {
		case "import_declaration":
			continue
		case "identifier", "type_identifier":
			name := t.identifier(n)
			if name == "" {
				continue
			}
			parent := n.Parent()
			var uses javaOwnerUse
			if t.kind(parent) == "method_invocation" && sameSpan(t.field(parent, "object"), n) {
				uses = javaStaticUse | javaConstructorUse | javaTypeUse
			} else if t.kind(parent) == "object_creation_expression" && sameSpan(t.javaCreationType(parent), n) {
				// This is safe for constructor binding, but does not relax
				// the existing static-call restriction on other occurrences.
				uses = javaConstructorUse | javaTypeUse
			} else if t.javaDirectTypeUse(n) {
				uses = javaTypeUse
			}
			if previous, exists := seen[name]; exists {
				uses &= previous
			}
			seen[name] = uses
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	owners := make(map[string]javaOwnerCandidate)
	for name, uses := range seen {
		if uses == 0 {
			continue
		}
		if qualified, explicit := imports[name]; explicit {
			if qualified != "" {
				owners[name] = javaOwnerCandidate{qualified, uses}
			}
		} else if packageName != "" {
			owners[name] = javaOwnerCandidate{packageName + "." + name, uses}
		}
	}
	return owners
}

// Comments are AST extras, not arguments or formal parameters.
func (t treeSource) javaEmptyList(n *ts.Node) bool {
	return t.javaListEmptyExcept(n, "")
}

func (t treeSource) javaListEmptyExcept(n *ts.Node, ignored string) bool {
	if n == nil {
		return false
	}
	for i := 0; i < n.ChildCount(); i++ {
		child := n.Child(i)
		if child == nil || !child.IsNamed() {
			continue
		}
		kind := t.kind(child)
		if kind != ignored && kind != "line_comment" && kind != "block_comment" {
			return false
		}
	}
	return true
}

// Only plain `new Identifier(...)` expressions have a simple type here.
// Qualified inner allocation and generic types use different forms.
func (t treeSource) javaCreationType(n *ts.Node) *ts.Node {
	if t.kind(n.Child(0)) != "new" {
		return nil
	}
	id := t.field(n, "type")
	if t.kind(id) != "type_identifier" {
		return nil
	}
	return id
}

// Only direct simple type names in these declaration positions count.
// Compound types and type declarations themselves are not such uses.
func (t treeSource) javaDirectTypeUse(n *ts.Node) bool {
	if t.kind(n) != "type_identifier" {
		return false
	}
	parent := n.Parent()
	switch t.kind(parent) {
	case "field_declaration", "constant_declaration", "local_variable_declaration", "formal_parameter", "method_declaration":
		return sameSpan(t.field(parent, "type"), n) && t.identifier(n) != "var"
	default:
		return false
	}
}
