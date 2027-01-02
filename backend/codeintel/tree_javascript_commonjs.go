//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (t treeSource) jsCommonJSImports(root *ts.Node) map[string]jsNamespace {
	var candidates map[string]jsNamespace
	knownRequires := make(map[uint32]bool)
	var receivers []jsCommonJSReceiver
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		if t.kind(n) != "lexical_declaration" || t.direct(n, "const") == nil {
			continue
		}
		for j := 0; j < n.ChildCount(); j++ {
			item := n.Child(j)
			if t.kind(item) != "variable_declarator" {
				continue
			}
			id, value := t.field(item, "name"), t.field(item, "value")
			if t.kind(value) != "call_expression" ||
				t.direct(value, "optional_chain") != nil || t.identifier(t.field(value, "function")) != "require" {
				continue
			}
			module := t.jsCommonJSRequirePath(value)
			if module == "" {
				continue
			}
			if candidates == nil {
				candidates = make(map[string]jsNamespace)
			}
			if !t.jsAddCommonJSBindings(candidates, id, module) {
				continue
			}
			knownRequires[value.StartByte()] = true
			if t.kind(id) == "identifier" {
				name := t.identifier(id)
				receivers = append(receivers, jsCommonJSReceiver{name, candidates[name]})
			}
		}
	}
	candidates = t.jsUnshadowedNamespaces(root, candidates, true)
	t.jsGuardCommonJSDestructures(root, candidates, receivers, knownRequires)
	return candidates
}

type jsCommonJSReceiver struct {
	name    string
	binding jsNamespace
}

// A second require can return the same mutable export object. A whole-module
// receiver use, including a method call, is not proven read-only.
func (t treeSource) jsGuardCommonJSDestructures(root *ts.Node, candidates map[string]jsNamespace, receivers []jsCommonJSReceiver, knownRequires map[uint32]bool) {
	stable := make(map[string]bool)
	for _, binding := range candidates {
		if binding.exported != "" {
			stable[binding.module] = true
		}
	}
	if len(stable) == 0 {
		return
	}
	wholeModule := make(map[string]jsNamespace)
	for _, receiver := range receivers {
		if candidates[receiver.name] != receiver.binding {
			delete(stable, receiver.binding.module)
		} else {
			wholeModule[receiver.name] = receiver.binding
		}
	}
	stack := []*ts.Node{root}
	for len(stack) != 0 && len(stable) != 0 {
		last := len(stack) - 1
		n := stack[last]
		stack = stack[:last]
		switch t.kind(n) {
		case "identifier", "shorthand_property_identifier", "shorthand_property_identifier_pattern":
			if receiver, ok := wholeModule[n.Text(t.source)]; ok && receiver.nameOffset != n.StartByte() {
				delete(stable, receiver.module)
			}
		case "call_expression":
			if !knownRequires[n.StartByte()] && t.identifier(t.field(n, "function")) == "require" {
				if module := t.jsCommonJSRequirePath(n); module != "" {
					delete(stable, module)
				} else {
					// An unknown path might load any of the candidate modules.
					clear(stable)
				}
			}
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	for name, binding := range candidates {
		if binding.exported != "" && !stable[binding.module] {
			delete(candidates, name)
		}
	}
}

func (t treeSource) jsAddCommonJSBindings(dst map[string]jsNamespace, pattern *ts.Node, module string) bool {
	if t.kind(pattern) == "identifier" {
		if name := t.jsCommonJSBindingName(pattern); name != "" {
			dst[name] = jsNamespace{module: module, nameOffset: pattern.StartByte()}
			return true
		}
		return false
	}
	if t.kind(pattern) != "object_pattern" {
		return false
	}
	// Publish bindings only after the entire pattern is proven simple.
	staged := make(map[string]jsNamespace)
	for i := 0; i < pattern.ChildCount(); i++ {
		item := pattern.Child(i)
		if item == nil || !item.IsNamed() || t.kind(item) == "comment" {
			continue
		}
		var local *ts.Node
		var exported string
		switch t.kind(item) {
		case "shorthand_property_identifier_pattern":
			local, exported = item, t.jsCommonJSBindingName(item)
		case "pair_pattern":
			key, value := t.field(item, "key"), t.field(item, "value")
			if t.kind(key) != "property_identifier" || t.kind(value) != "identifier" {
				return false
			}
			local, exported = value, t.identifier(key)
		default:
			return false
		}
		name := t.jsCommonJSBindingName(local)
		if name == "" || exported == "" || strings.ContainsRune(exported, '\\') {
			return false
		}
		staged[name] = jsNamespace{module: module, exported: exported, nameOffset: local.StartByte()}
	}
	for name, binding := range staged {
		dst[name] = binding
	}
	return true
}

func (t treeSource) jsCommonJSBindingName(n *ts.Node) string {
	name := t.identifier(n)
	if t.kind(n) == "shorthand_property_identifier_pattern" && !n.IsMissing() &&
		n.EndByte()-n.StartByte() <= 256 {
		name = n.Text(t.source)
	}
	if jsCommonJSWrapperName(name) || strings.ContainsRune(name, '\\') {
		return ""
	}
	return name
}

func jsCommonJSWrapperName(name string) bool {
	switch name {
	case "exports", "require", "module", "__filename", "__dirname":
		return true
	}
	return false
}

func (t treeSource) jsCommonJSRequirePath(call *ts.Node) string {
	args := t.field(call, "arguments")
	var literal *ts.Node
	for i := 0; args != nil && i < args.ChildCount(); i++ {
		child := args.Child(i)
		if child == nil || !child.IsNamed() || t.kind(child) == "comment" {
			continue
		}
		if literal != nil || t.kind(child) != "string" {
			return ""
		}
		literal = child
	}
	return t.jsRelativeModulePath(literal, true)
}

func (t treeSource) jsDirectCallee(n *ts.Node) bool {
	parent := n.Parent()
	return t.kind(parent) == "call_expression" && sameSpan(t.field(parent, "function"), n)
}

// Only recognized top-level writes may touch the wrapper's export object.
// Other uses can replace or expose the object, so omit their inferred targets.
func (t treeSource) jsCommonJSExports(root *ts.Node) (map[uint32]Reference, map[string]uint32) {
	var refs map[uint32]Reference
	var functions map[string]uint32
	objectExported := false
	wrapperWrites := make(map[uint32]bool)
	exportValues := make(map[uint32]bool)
	for i := 0; i < root.ChildCount(); i++ {
		statement := root.Child(i)
		switch t.kind(statement) {
		case "function_declaration", "generator_function_declaration":
			id := t.field(statement, "name")
			if name := t.identifier(id); name != "" {
				if functions == nil {
					functions = make(map[string]uint32)
				}
				functions[name] = id.StartByte()
			}
		case "expression_statement":
			assignment := t.direct(statement, "assignment_expression")
			if assignment == nil {
				continue
			}
			value := t.field(assignment, "right")
			if owner := t.jsCommonJSModuleExports(t.field(assignment, "left")); owner != nil {
				if objectExported || len(refs) != 0 {
					return nil, nil
				}
				refs = make(map[uint32]Reference)
				if !t.jsRecordCommonJSObject(value, refs, exportValues) {
					return nil, nil
				}
				objectExported = true
				wrapperWrites[owner.StartByte()] = true
				continue
			}
			owner, member := t.jsCommonJSExportMember(assignment)
			if owner == nil {
				continue
			}
			if objectExported {
				return nil, nil
			}
			wrapperWrites[owner.StartByte()] = true
			if refs == nil {
				refs = make(map[uint32]Reference)
			}
			refs[assignment.StartByte()] = t.jsCommonJSExportRef(member, value, t.identifier(member), exportValues)
		}
	}
	if len(refs) == 0 {
		return nil, nil
	}
	stack := []*ts.Node{root}
	for len(stack) != 0 {
		last := len(stack) - 1
		n := stack[last]
		stack = stack[:last]
		switch t.kind(n) {
		case "with_statement", "this":
			return nil, nil
		case "identifier", "shorthand_property_identifier_pattern", "shorthand_property_identifier":
			name := n.Text(t.source)
			if name == "eval" || name == "arguments" || name == "require" || strings.ContainsRune(name, '\\') {
				return nil, nil
			}
			if (name == "exports" || name == "module") && !wrapperWrites[n.StartByte()] {
				return nil, nil
			}
			if offset, exists := functions[name]; exists && offset != n.StartByte() &&
				!exportValues[n.StartByte()] && !t.jsDirectCallee(n) {
				delete(functions, name)
			}
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				stack = append(stack, child)
			}
		}
	}
	return refs, functions
}

func (t treeSource) jsRecordCommonJSObject(object *ts.Node, refs map[uint32]Reference, values map[uint32]bool) bool {
	if t.kind(object) != "object" {
		return false
	}
	for i := 0; i < object.ChildCount(); i++ {
		item := object.Child(i)
		if item == nil || !item.IsNamed() || t.kind(item) == "comment" {
			continue
		}
		var key, value *ts.Node
		var name string
		switch t.kind(item) {
		case "shorthand_property_identifier":
			key, value = item, item
			name = item.Text(t.source)
		case "pair":
			key, value = t.field(item, "key"), t.field(item, "value")
			if t.kind(key) != "property_identifier" {
				return false
			}
			name = t.identifier(key)
			switch t.kind(value) {
			case "identifier", "number", "string", "true", "false", "null":
			default:
				return false
			}
		default:
			return false
		}
		if name == "" || len(name) > 256 || name == "__proto__" || strings.ContainsRune(name, '\\') {
			return false
		}
		refs[item.StartByte()] = t.jsCommonJSExportRef(key, value, name, values)
	}
	return true
}

func (t treeSource) jsCommonJSExportRef(member, value *ts.Node, name string, values map[uint32]bool) Reference {
	var local string
	switch t.kind(value) {
	case "identifier":
		local = t.identifier(value)
	case "shorthand_property_identifier":
		local = name
	}
	if local != "" {
		values[value.StartByte()] = true
	}
	return Reference{Location: t.location(member), Name: name, Kind: jsReexportKind,
		key: declarationKey{jsCommonJSLocal, t.path, local}}
}

func (t treeSource) jsCommonJSModuleExports(access *ts.Node) *ts.Node {
	if t.kind(access) == "member_expression" && t.identifier(t.field(access, "property")) == "exports" {
		if module := t.field(access, "object"); t.kind(module) == "identifier" && t.identifier(module) == "module" {
			return module
		}
	}
	return nil
}

func (t treeSource) jsCommonJSExportMember(assignment *ts.Node) (*ts.Node, *ts.Node) {
	left := t.field(assignment, "left")
	if t.kind(left) != "member_expression" {
		return nil, nil
	}
	object, member := t.field(left, "object"), t.field(left, "property")
	name := t.identifier(member)
	if t.kind(member) != "property_identifier" || name == "" || name == "__proto__" || strings.ContainsRune(name, '\\') {
		return nil, nil
	}
	if t.kind(object) == "identifier" && t.identifier(object) == "exports" {
		return object, member
	}
	if module := t.jsCommonJSModuleExports(object); module != nil {
		return module, member
	}
	return nil, nil
}
