//go:build gotreesitter_no_copyleft

package codeintel

import ts "github.com/odvcencio/gotreesitter"

// jsDefaultFunctionOffset returns the name location of a unique, directly
// exported default function declaration. Zero means no provable target.
func (t treeSource) jsDefaultFunctionOffset(root *ts.Node, hoisted jsHoistedBindings) uint32 {
	var id *ts.Node
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		if t.kind(statement) != "export_statement" || t.direct(statement, "default") == nil {
			continue
		}
		fn := t.direct(statement, "function_declaration")
		if fn == nil {
			fn = t.direct(statement, "class_declaration")
		}
		if id != nil || fn == nil {
			return 0
		}
		id = t.field(fn, "name")
		if t.identifier(id) == "" {
			return 0
		}
	}
	name := t.identifier(id)
	if name == "" || t.jsTopLevelBindingCounts(root, true, false)[name] != 1 || hoisted.mayBind(name) {
		return 0
	}
	return id.StartByte()
}

// A bare star forwards only named exports. Explicit forwarding can be ignored
// for default uniqueness only when each outward name is known and not default.
func (t treeSource) jsExportExcludesDefault(n *ts.Node) bool {
	if clause := t.direct(n, "export_clause"); clause != nil {
		for i := 0; i < clause.ChildCount(); i++ {
			item := clause.Child(i)
			if t.kind(item) != "export_specifier" {
				continue
			}
			id := t.field(item, "alias")
			if id == nil {
				id = t.field(item, "name")
			}
			if t.kind(id) != "identifier" || t.identifier(id) == "default" {
				return false
			}
		}
		return true
	}
	if t.direct(n, "namespace_export") != nil {
		ref, ok := t.jsModuleForward(n)
		return ok && ref.key.domain == jsNamespaceExport
	}
	return t.direct(n, "*") != nil
}

type jsHoistedBindings struct {
	names  map[string]bool
	opaque bool
}

func (b jsHoistedBindings) mayBind(name string) bool {
	return b.opaque || b.names[name]
}

// var declarations hoist through module-level blocks but not out of a
// function or class. An unmodeled destructuring var may also bind the name.
func (t treeSource) jsHoistedVarBindings(root *ts.Node) jsHoistedBindings {
	var bindings jsHoistedBindings
	add := func(id *ts.Node) {
		if t.kind(id) != "identifier" {
			bindings.opaque = true
			return
		}
		if bindings.names == nil {
			bindings.names = make(map[string]bool)
		}
		bindings.names[t.identifier(id)] = true
	}
	stack := []*ts.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch t.kind(n) {
		case "function_declaration", "function_expression", "generator_function_declaration",
			"generator_function", "arrow_function", "method_definition", "class", "class_declaration":
			continue
		case "variable_declaration":
			for i := 0; i < n.ChildCount(); i++ {
				item := n.Child(i)
				if t.kind(item) == "variable_declarator" {
					add(t.field(item, "name"))
				}
			}
		case "for_in_statement":
			// for-in and for-of put the var binding directly in the header.
			if t.kind(t.field(n, "kind")) == "var" {
				add(t.field(n, "left"))
			}
		}
		if bindings.opaque {
			return bindings
		}
		for i := 0; i < n.ChildCount(); i++ {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	return bindings
}
