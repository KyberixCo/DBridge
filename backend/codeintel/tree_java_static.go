//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// javaStaticReceivers maps unshadowed simple receivers to candidate type
// names. An explicit type import takes precedence over the current package.
// Any other occurrence of the simple name may be a shadowing declaration.
func (t treeSource) javaStaticReceivers(root *ts.Node, packageName string) map[string]string {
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

	seen := make(map[string]bool) // false means at least one non-receiver occurrence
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
			if eligible, exists := seen[name]; !exists || eligible {
				parent := n.Parent()
				seen[name] = t.kind(parent) == "method_invocation" && sameSpan(t.field(parent, "object"), n)
			}
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	owners := make(map[string]string)
	for name, eligible := range seen {
		if !eligible {
			continue
		}
		if qualified, explicit := imports[name]; explicit {
			if qualified != "" {
				owners[name] = qualified
			}
		} else if packageName != "" {
			owners[name] = packageName + "." + name
		}
	}
	return owners
}

// Comments are AST extras, not arguments or formal parameters.
func (t treeSource) javaEmptyList(n *ts.Node) bool {
	if n == nil {
		return false
	}
	for i := 0; i < n.ChildCount(); i++ {
		child := n.Child(i)
		if child != nil && child.IsNamed() && t.kind(child) != "line_comment" && t.kind(child) != "block_comment" {
			return false
		}
	}
	return true
}
