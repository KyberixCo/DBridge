//go:build gotreesitter_no_copyleft

package codeintel

import (
	"path"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type jsLocalFunction struct {
	key        declarationKey
	nameOffset uint32
}

// jsUngroupExpression removes only transparent parentheses, not operators
// such as a comma or conditional that may appear inside them.
func (t treeSource) jsUngroupExpression(n *ts.Node) *ts.Node {
	for {
		if inner := t.tsWrapped(n); inner != n {
			n = inner
			continue
		}
		if t.kind(n) != "parenthesized_expression" {
			return n
		}
		if n.HasError() {
			return nil
		}
		var inner *ts.Node
		for i := 0; i < n.ChildCount(); i++ {
			child := n.Child(i)
			if child == nil || !child.IsNamed() {
				continue
			}
			switch t.kind(child) {
			case "comment", "html_comment":
				continue
			}
			if inner != nil {
				return nil
			}
			inner = child
		}
		n = inner
	}
}

// jsLocalFunctions proves a narrow case without attempting a full scope
// analysis. An additional use that could be a binding suppresses that name
// throughout the file rather than guessing which calls are shadowed.
func (t treeSource) jsLocalFunctions(root *ts.Node) map[string]jsLocalFunction {
	if path.Ext(t.path) == ".cjs" {
		return nil
	}
	locals := make(map[string]jsLocalFunction)
	add := func(id *ts.Node, domain string) {
		name := t.identifier(id)
		if name == "" {
			return
		}
		if _, duplicate := locals[name]; duplicate {
			locals[name] = jsLocalFunction{}
		} else {
			locals[name] = jsLocalFunction{
				key: declarationKey{domain, t.path, name}, nameOffset: id.StartByte(),
			}
		}
	}
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		if t.kind(n) == "lexical_declaration" && t.direct(n, "const") != nil {
			for j := 0; j < n.ChildCount(); j++ {
				item := n.Child(j)
				if t.kind(item) != "variable_declarator" {
					continue
				}
				id := t.field(item, "name")
				if kind, _ := t.declaration(item, "javascript"); kind == "function" && t.kind(id) == "identifier" {
					add(id, "js-local")
				}
			}
			continue
		}
		domain := "js-local"
		if t.kind(n) == "export_statement" {
			if t.direct(n, "default") == nil {
				domain = "js-export"
			}
			n = t.direct(n, "function_declaration")
		}
		if t.kind(n) == "function_declaration" {
			add(t.field(n, "name"), domain)
		}
	}
	if len(locals) == 0 {
		return nil
	}

	stack := []*ts.Node{root}
	for len(stack) > 0 {
		last := len(stack) - 1
		n := stack[last]
		stack = stack[:last]
		switch t.jsBindingKind(n, n.Parent()) {
		case "with_statement":
			return nil
		case "identifier", "shorthand_property_identifier_pattern":
			name := n.Text(t.source)
			// An escaped spelling or eval can obscure which binding is used.
			if name == "eval" || strings.ContainsRune(name, '\\') {
				return nil
			}
			if binding, ok := locals[name]; ok && binding.key.domain != "" && n.StartByte() != binding.nameOffset {
				parent := n.Parent()
				if t.kind(parent) != "call_expression" || !sameSpan(t.field(parent, "function"), n) {
					locals[name] = jsLocalFunction{}
				}
			}
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	return locals
}
