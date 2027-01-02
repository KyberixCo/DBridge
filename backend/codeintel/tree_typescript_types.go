//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// Type uses (annotations and heritage) and typed receivers. Nothing here
// changes what the JavaScript rules prove about values.

type tsTypeFacts struct {
	module *tsModule
	names  map[uint32]bool    // Name offsets of destination declarations.
	uses   map[*ts.Node]tsUse // Type occurrences.
	calls  map[uint32]tsUse   // Typed receivers, by call start.
	parent map[*ts.Node]*ts.Node

	bindings     map[string][]*ts.Node // Occurrences that may bind or assign.
	memberWrites map[string]bool
	fieldWrites  map[string]bool

	root     *ts.Node
	narrowed map[tsNarrowing]bool
	fields   map[*ts.Node]map[string]tsField // By class, built on first use.
}

// tsNarrowing is a receiver whose type a runtime test may refine in a region.
type tsNarrowing struct {
	region   *ts.Node
	receiver string // "x", "this" or "this.field".
}

type tsField struct {
	members int
	name    string // Stated type name.
}

// tsTypedBinding is a variable whose static type the source states.
type tsTypedBinding struct {
	scope *ts.Node
	name  string // Type name.
	value bool   // Taken from `new`, so the name is a value read.
}

func (r *treeResolver) tsCollectTypes(root *ts.Node) *tsTypeFacts {
	f := &tsTypeFacts{
		module: &tsModule{
			declarations: map[string]int{}, types: map[string]bool{}, shadowed: map[string]bool{},
			imports: map[string]tsBinding{}, exports: map[string]tsBinding{},
		},
		names: map[uint32]bool{}, uses: map[*ts.Node]tsUse{}, calls: map[uint32]tsUse{},
		parent: map[*ts.Node]*ts.Node{}, bindings: map[string][]*ts.Node{},
		memberWrites: map[string]bool{}, fieldWrites: map[string]bool{},
		root: root, narrowed: map[tsNarrowing]bool{}, fields: map[*ts.Node]map[string]tsField{},
	}
	top := map[*ts.Node]bool{}
	for i := 0; i < root.ChildCount(); i++ {
		r.tsTopLevel(root.Child(i), f, top)
	}

	var nodes []*ts.Node
	stack := []*ts.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		nodes = append(nodes, n)
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				f.parent[child] = n
				stack = append(stack, child)
			}
		}
	}
	for _, n := range nodes {
		r.tsShadow(n, f, top)
		r.tsBindingOccurrence(n, f)
		r.tsWrite(n, f)
		r.tsNarrow(n, f)
	}
	typed := map[string][]tsTypedBinding{}
	for _, n := range nodes {
		if name, binding, ok := r.tsTypedBinding(n, f); ok {
			typed[name] = append(typed[name], binding)
		}
	}
	for _, n := range nodes {
		r.tsTypeOccurrence(n, f)
		if r.kind(n) == "call_expression" {
			r.tsReceiverCall(n, f, typed)
		}
	}
	return f
}

// tsTopLevel records what one top-level statement declares and exports.
func (r *treeResolver) tsTopLevel(n *ts.Node, f *tsTypeFacts, top map[*ts.Node]bool) {
	m := f.module
	declare := func(item *ts.Node, ambient bool) (name string) {
		id := r.field(item, "name")
		switch r.kind(item) {
		case "class_declaration", "abstract_class_declaration", "interface_declaration",
			"enum_declaration", "type_alias_declaration":
			name = r.identifier(id)
			m.declarations[name]++
			top[item] = true
			// Abstract classes have no symbol, so they only occupy the name.
			if !ambient && r.kind(item) != "abstract_class_declaration" {
				m.types[name] = true
				f.names[id.StartByte()] = true
			}
		case "internal_module", "module":
			for r.kind(id) == "nested_identifier" || r.kind(id) == "member_expression" {
				id = id.NamedChild(0)
			}
			name = r.identifier(id)
			m.declarations[name]++
			top[item] = true
		case "function_declaration", "generator_function_declaration", "function_signature":
			name = r.identifier(id)
		}
		return name
	}
	export := func(outward string, slot tsBinding) {
		if old, exists := m.exports[outward]; exists && old != slot {
			slot.duplicate = true
		}
		m.exports[outward] = slot
	}
	switch r.kind(n) {
	case "expression_statement":
		if child := n.NamedChild(0); r.kind(child) == "internal_module" {
			declare(child, false)
		}
	case "ambient_declaration":
		for i := 0; i < n.ChildCount(); i++ {
			declare(n.Child(i), true)
		}
	case "import_statement":
		r.tsImports(n, f)
	case "import_alias":
		top[n] = true
		m.declarations[r.identifier(r.direct(n, "identifier"))] += 2
	case "export_statement":
		if r.direct(n, "=") != nil {
			m.uncertain = true
			return
		}
		typeOnly := r.typeOnly(n)
		if source := r.field(n, "source"); source != nil {
			module := r.jsRelativeModulePath(source, false)
			clause := r.direct(n, "export_clause")
			switch {
			case r.direct(n, "import_attribute") != nil:
				m.uncertain = true
			case clause != nil:
				for i := 0; i < clause.ChildCount(); i++ {
					if spec := clause.Child(i); r.kind(spec) == "export_specifier" {
						outward, remote := r.tsSpecifierNames(spec)
						export(outward, tsBinding{module: module, name: remote, typeOnly: typeOnly || r.typeOnly(spec)})
					}
				}
			case r.direct(n, "namespace_export") != nil:
				id := r.direct(n, "namespace_export").NamedChild(0)
				export(r.jsModuleExportName(id), tsBinding{module: module, name: "*"})
			case r.direct(n, "*") != nil:
				m.stars = append(m.stars, tsBinding{module: module, typeOnly: typeOnly})
			default:
				m.uncertain = true
			}
			return
		}
		if clause := r.direct(n, "export_clause"); clause != nil {
			for i := 0; i < clause.ChildCount(); i++ {
				if spec := clause.Child(i); r.kind(spec) == "export_specifier" {
					outward, local := r.tsSpecifierNames(spec)
					export(outward, tsBinding{name: local, typeOnly: typeOnly || r.typeOnly(spec)})
				}
			}
			return
		}
		isDefault := r.direct(n, "default") != nil
		outward := func(name string) {
			switch {
			case isDefault:
				export("default", tsBinding{name: name})
			case name != "":
				export(name, tsBinding{name: name})
			}
		}
		declaration := r.field(n, "declaration")
		switch r.kind(declaration) {
		case "":
			if value := r.field(n, "value"); value != nil {
				export("default", tsBinding{name: r.identifier(value)})
			}
		case "lexical_declaration", "variable_declaration":
			for i := 0; i < declaration.ChildCount(); i++ {
				if item := declaration.Child(i); r.kind(item) == "variable_declarator" {
					if name := r.identifier(r.field(item, "name")); name != "" {
						outward(name)
					} else {
						m.uncertain = true
					}
				}
			}
		case "ambient_declaration":
			for i := 0; i < declaration.ChildCount(); i++ {
				if name := declare(declaration.Child(i), true); name != "" {
					outward(name)
				} else if declaration.Child(i).IsNamed() {
					m.uncertain = true
				}
			}
		default:
			if name := declare(declaration, false); name != "" {
				outward(name)
			} else {
				m.uncertain = true
			}
		}
	default:
		declare(n, false)
	}
}

func (r *treeResolver) tsSpecifierNames(spec *ts.Node) (outward, local string) {
	name := r.field(spec, "name")
	id := r.field(spec, "alias")
	if id == nil {
		id = name
	}
	return r.jsModuleExportName(id), r.jsModuleExportName(name)
}

func (r *treeResolver) tsImports(n *ts.Node, f *tsTypeFacts) {
	m := f.module
	module := r.jsRelativeModulePath(r.field(n, "source"), false)
	if r.direct(n, "import_attribute") != nil {
		module = ""
	}
	typeOnly := r.typeOnly(n)
	bind := func(id *ts.Node, remote string, only bool) {
		if name := r.identifier(id); name != "" {
			m.declarations[name]++
			m.imports[name] = tsBinding{module: module, name: remote, typeOnly: only}
		}
	}
	if require := r.direct(n, "import_require_clause"); require != nil {
		m.declarations[r.identifier(r.direct(require, "identifier"))] += 2
		return
	}
	clause := r.direct(n, "import_clause")
	bind(r.direct(clause, "identifier"), "default", typeOnly)
	bind(r.direct(r.direct(clause, "namespace_import"), "identifier"), "*", typeOnly)
	list := r.direct(clause, "named_imports")
	for i := 0; list != nil && i < list.ChildCount(); i++ {
		if spec := list.Child(i); r.kind(spec) == "import_specifier" {
			id, remote := r.jsNamedImportBinding(spec)
			bind(id, remote, typeOnly || r.typeOnly(spec))
		}
	}
}

// tsShadow collects type names bound below the top level. Such a name gets no
// destination anywhere in the file, instead of tracking each scope.
func (r *treeResolver) tsShadow(n *ts.Node, f *tsTypeFacts, top map[*ts.Node]bool) {
	var id *ts.Node
	switch r.kind(n) {
	case "type_parameter":
		if id = r.field(n, "name"); id == nil {
			id = r.direct(n, "type_identifier")
		}
	case "infer_type":
		id = r.direct(n, "type_identifier")
	case "mapped_type_clause":
		id = r.field(n, "name")
	case "class", "internal_module", "module":
		if !top[n] {
			id = r.field(n, "name")
		}
	case "class_declaration", "abstract_class_declaration", "interface_declaration",
		"enum_declaration", "type_alias_declaration":
		if !top[n] {
			id = r.field(n, "name")
		}
	case "import_alias":
		if !top[n] {
			id = r.direct(n, "identifier")
		}
	}
	if name := r.identifier(id); name != "" {
		f.module.shadowed[name] = true
	}
}

// tsBindingOccurrence records every identifier that is not a plain read.
func (r *treeResolver) tsBindingOccurrence(n *ts.Node, f *tsTypeFacts) {
	parent := f.parent[n]
	switch r.jsBindingKind(n, parent) {
	case "identifier", "shorthand_property_identifier_pattern":
	case "shorthand_property_identifier":
		if r.jsClasses != nil && r.jsClasses.literalValues[r.jsClasses.parents[n]] {
			return
		}
	default:
		return
	}
	if r.kind(n) == "identifier" && r.tsRead(n, parent, f) {
		return
	}
	name := n.Text(r.source)
	f.bindings[name] = append(f.bindings[name], n)
}

func (r *treeResolver) tsRead(n, parent *ts.Node, f *tsTypeFacts) bool {
	literal := func(l *ts.Node) bool { return r.jsClasses != nil && r.jsClasses.literalValues[l] }
	if r.jsValueReadAt(n, parent, literal) {
		return true
	}
	switch r.kind(parent) {
	case "subscript_expression", "await_expression", "template_substitution", "type_query",
		"export_specifier", "export_statement", "extends_clause", "nested_type_identifier":
		return true
	case "call_expression":
		return sameSpan(r.field(parent, "function"), n)
	case "unary_expression":
		return r.direct(parent, "delete") == nil
	case "arrow_function":
		return sameSpan(r.field(parent, "body"), n)
	case "parenthesized_expression":
		switch r.kind(f.parent[parent]) {
		case "if_statement", "while_statement", "do_statement", "switch_statement":
			return true
		}
	case "as_expression", "satisfies_expression", "non_null_expression":
		switch r.kind(f.parent[parent]) {
		case "member_expression", "arguments":
			return true
		}
	}
	return false
}

// tsWrite records assignments that can replace a method or a typed field.
func (r *treeResolver) tsWrite(n *ts.Node, f *tsTypeFacts) {
	var target *ts.Node
	switch r.kind(n) {
	case "assignment_expression", "augmented_assignment_expression":
		target = r.field(n, "left")
	case "unary_expression":
		if r.direct(n, "delete") != nil {
			target = r.field(n, "argument")
		}
	case "call_expression":
		if arg := r.jsReflectiveTarget(n); arg != nil {
			arg = r.jsUngroupExpression(arg)
			if r.kind(arg) == "member_expression" {
				f.fieldWrites[r.identifier(r.field(arg, "property"))] = true
			}
		}
		return
	}
	target = r.jsUngroupExpression(target)
	var name string
	switch r.kind(target) {
	case "member_expression":
		name = r.identifier(r.field(target, "property"))
	case "subscript_expression":
		name = r.jsLiteralName(r.field(target, "index"))
	}
	if name == "" {
		return
	}
	f.memberWrites[name] = true
	if r.kind(r.jsUngroupExpression(r.field(target, "object"))) != "this" {
		return
	}
	for p := f.parent[n]; p != nil; p = f.parent[p] {
		if r.kind(p) == "method_definition" {
			if r.identifier(r.field(p, "name")) == "constructor" {
				return
			}
			break
		}
	}
	f.fieldWrites[name] = true
}

// tsTypeName reads an annotation that is exactly one named type.
func (r *treeResolver) tsTypeName(annotation *ts.Node) string {
	if r.kind(annotation) != "type_annotation" {
		return ""
	}
	n := r.jsNthValue(annotation, 0)
	switch r.kind(n) {
	case "type_identifier":
		return r.identifier(n)
	case "nested_type_identifier":
		return r.tsQualified(n)
	}
	return ""
}

func (r *treeResolver) tsQualified(n *ts.Node) string {
	module, name := r.field(n, "module"), r.identifier(r.field(n, "name"))
	if r.kind(module) != "identifier" || name == "" {
		return ""
	}
	return r.identifier(module) + "." + name
}

func (r *treeResolver) tsTypedBinding(n *ts.Node, f *tsTypeFacts) (string, tsTypedBinding, bool) {
	var id *ts.Node
	var binding tsTypedBinding
	switch r.kind(n) {
	case "required_parameter":
		list := f.parent[n]
		function := f.parent[list]
		switch r.kind(function) {
		case "arrow_function", "function_expression", "function", "function_declaration",
			"generator_function", "generator_function_declaration", "method_definition":
		default:
			return "", binding, false
		}
		id = r.field(n, "pattern")
		binding = tsTypedBinding{scope: function, name: r.tsTypeName(r.field(n, "type"))}
	case "variable_declarator":
		declaration := f.parent[n]
		if r.kind(declaration) != "lexical_declaration" || r.typeScript.scoped(n) {
			return "", binding, false
		}
		id = r.field(n, "name")
		if annotation := r.field(n, "type"); annotation != nil {
			binding.name = r.tsTypeName(annotation)
		} else if value := r.field(n, "value"); r.direct(declaration, "const") != nil && r.kind(value) == "new_expression" {
			binding.value = true
			constructor := r.field(value, "constructor")
			switch r.kind(constructor) {
			case "identifier":
				binding.name = r.identifier(constructor)
			case "member_expression":
				if object, member := r.jsMemberPath(constructor, false); object != nil {
					binding.name = r.identifier(object) + "." + member
				}
			}
			if r.direct(value, "type_arguments") != nil {
				binding.name = ""
			}
		}
		for p := f.parent[declaration]; p != nil; p = f.parent[p] {
			switch r.kind(p) {
			case "statement_block", "program", "for_statement", "switch_body":
				binding.scope = p
			}
			if binding.scope != nil {
				break
			}
		}
	}
	if r.kind(id) != "identifier" || binding.name == "" || binding.scope == nil {
		return "", binding, false
	}
	return r.identifier(id), binding, true
}

// tsUnbound reports that name is bound once in the file: by its declaration.
func (f *tsTypeFacts) tsUnbound(name string) bool { return len(f.bindings[name]) == 1 }

func (r *treeResolver) tsReceiverCall(n *ts.Node, f *tsTypeFacts, typed map[string][]tsTypedBinding) {
	callee := r.field(n, "function")
	if r.jsClasses == nil || r.kind(callee) != "member_expression" ||
		r.direct(n, "optional_chain") != nil || r.direct(callee, "optional_chain") != nil {
		return
	}
	method := r.identifier(r.field(callee, "property"))
	object := r.field(callee, "object")
	use := tsUse{kind: tsReceiverUse, method: method}
	switch r.kind(object) {
	case "this":
		// The JavaScript rules read the enclosing class; only refuse here.
		if f.tsIsNarrowed(r, n, "this") || r.tsDeclaresThis(r.jsClasses.thisMethods[n]) {
			f.calls[n.StartByte()] = tsUse{kind: tsReceiverUse}
		}
		return
	case "identifier":
		name := r.identifier(object)
		var found *tsTypedBinding
		for i, binding := range typed[name] {
			if n.StartByte() >= binding.scope.StartByte() && n.EndByte() <= binding.scope.EndByte() &&
				(found == nil || binding.scope.EndByte()-binding.scope.StartByte() < found.scope.EndByte()-found.scope.StartByte()) {
				found = &typed[name][i]
			}
		}
		if found == nil {
			return
		}
		var occurrences int
		for _, at := range f.bindings[name] {
			if at.StartByte() >= found.scope.StartByte() && at.EndByte() <= found.scope.EndByte() {
				occurrences++
			}
		}
		if occurrences == 1 && !r.jsClasses.writes.has(name, method) && !f.tsIsNarrowed(r, n, name) {
			use.name, use.value = found.name, found.value
		}
		if use.value {
			if head, _, _ := strings.Cut(use.name, "."); !f.tsUnbound(head) {
				use.name = ""
			}
		}
	case "member_expression":
		if r.kind(r.field(object, "object")) != "this" || r.direct(object, "optional_chain") != nil {
			return
		}
		field := r.identifier(r.field(object, "property"))
		enclosing := r.jsClasses.thisMethods[n]
		if enclosing == nil || r.jsMethodDomain(enclosing, r.jsClasses) != jsInstanceMethod {
			return
		}
		if !f.fieldWrites[field] && !r.tsDeclaresThis(enclosing) &&
			!f.tsIsNarrowed(r, n, "this") && !f.tsIsNarrowed(r, n, "this."+field) {
			use.name = r.tsFieldType(f, r.jsClasses.parents[r.jsClasses.parents[enclosing]], field)
		}
	default:
		return
	}
	if method == "" || f.memberWrites[method] || r.typeScript.scoped(n) {
		use.name = ""
	}
	f.calls[n.StartByte()] = use
}

// tsFieldType returns the stated type of the only member named field.
func (r *treeResolver) tsFieldType(f *tsTypeFacts, class *ts.Node, field string) string {
	fields, indexed := f.fields[class]
	if !indexed {
		fields = r.tsClassFields(class)
		f.fields[class] = fields
	}
	if found := fields[field]; found.members == 1 {
		return found.name
	}
	return ""
}

// tsClassFields reads the members of a class once.
func (r *treeResolver) tsClassFields(class *ts.Node) map[string]tsField {
	fields := map[string]tsField{}
	add := func(name, typeName string) {
		field := fields[name]
		field.members++
		if typeName != "" {
			field.name = typeName
		}
		fields[name] = field
	}
	body := r.field(class, "body")
	for i := 0; body != nil && i < body.ChildCount(); i++ {
		item := body.Child(i)
		switch r.kind(item) {
		case "public_field_definition":
			var typeName string
			if r.direct(item, "static") == nil && r.direct(item, "declare") == nil && r.direct(item, "?") == nil {
				typeName = r.tsTypeName(r.field(item, "type"))
			}
			add(r.identifier(r.field(item, "name")), typeName)
		case "method_definition", "method_signature", "abstract_method_signature":
			name := r.identifier(r.field(item, "name"))
			add(name, "")
			if name != "constructor" {
				continue
			}
			list := r.field(item, "parameters")
			for j := 0; list != nil && j < list.ChildCount(); j++ {
				parameter := list.Child(j)
				if property := r.tsParameterProperty(parameter); property != "" {
					var typeName string
					if r.kind(parameter) == "required_parameter" {
						typeName = r.tsTypeName(r.field(parameter, "type"))
					}
					add(property, typeName)
				}
			}
		}
	}
	return fields
}

// tsDeclaresThis reports a method whose `this:` parameter replaces the
// enclosing class as the type of this.
func (r *treeResolver) tsDeclaresThis(method *ts.Node) bool {
	list := r.field(method, "parameters")
	for i := 0; method != nil && list != nil && i < list.ChildCount(); i++ {
		if r.kind(r.field(list.Child(i), "pattern")) == "this" {
			return true
		}
	}
	return false
}

// tsRegion is the outermost function around n, or the whole file.
func (r *treeResolver) tsRegion(f *tsTypeFacts, n *ts.Node) *ts.Node {
	region := f.root
	for p := f.parent[n]; p != nil; p = f.parent[p] {
		switch r.kind(p) {
		case "arrow_function", "function_expression", "function", "function_declaration",
			"generator_function", "generator_function_declaration", "method_definition", "class_static_block":
			region = p
		}
	}
	return region
}

// tsNarrow records `x instanceof B` and `x.constructor`. Flow is not followed,
// so either one covers its whole region.
func (r *treeResolver) tsNarrow(n *ts.Node, f *tsTypeFacts) {
	var subject *ts.Node
	switch r.kind(n) {
	case "binary_expression":
		if r.direct(n, "instanceof") != nil {
			subject = r.field(n, "left")
		}
	case "member_expression":
		if r.identifier(r.field(n, "property")) == "constructor" {
			subject = r.field(n, "object")
		}
	case "subscript_expression":
		if r.jsLiteralName(r.field(n, "index")) == "constructor" {
			subject = r.field(n, "object")
		}
	}
	subject = r.jsUngroupExpression(subject)
	var receiver string
	switch r.kind(subject) {
	case "identifier", "this":
		receiver = r.identifier(subject)
	case "member_expression":
		if r.kind(r.jsUngroupExpression(r.field(subject, "object"))) == "this" {
			receiver = "this." + r.identifier(r.field(subject, "property"))
		}
	}
	if receiver != "" {
		f.narrowed[tsNarrowing{r.tsRegion(f, n), receiver}] = true
	}
}

func (f *tsTypeFacts) tsIsNarrowed(r *treeResolver, call *ts.Node, receiver string) bool {
	return f.narrowed[tsNarrowing{f.root, receiver}] || f.narrowed[tsNarrowing{r.tsRegion(f, call), receiver}]
}

// tsTypeOccurrence lists named type uses and class bases.
func (r *treeResolver) tsTypeOccurrence(n *ts.Node, f *tsTypeFacts) {
	parent := f.parent[n]
	use := tsUse{kind: tsTypeUse}
	switch r.kind(n) {
	case "type_identifier":
		switch r.kind(parent) {
		case "nested_type_identifier", "type_parameter", "infer_type":
			return
		case "class_declaration", "abstract_class_declaration", "class", "interface_declaration",
			"type_alias_declaration", "enum_declaration", "mapped_type_clause":
			if sameSpan(r.field(parent, "name"), n) {
				return
			}
		}
		use.name = r.identifier(n)
	case "nested_type_identifier":
		use.name = r.tsQualified(n)
	case "identifier", "member_expression":
		if r.kind(parent) != "extends_clause" {
			return
		}
		use = tsUse{kind: tsBaseUse, value: true, name: r.identifier(n)}
		if r.kind(n) == "member_expression" {
			if object, member := r.jsMemberPath(n, false); object != nil {
				use.name = r.identifier(object) + "." + member
			}
		}
		if head, _, _ := strings.Cut(use.name, "."); r.jsClasses == nil || !f.tsUnbound(head) {
			use.name = ""
		}
	default:
		return
	}
	if r.typeScript.scoped(n) {
		use.name = ""
	}
	f.uses[n] = use
}
