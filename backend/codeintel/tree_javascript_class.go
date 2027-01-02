//go:build gotreesitter_no_copyleft

package codeintel

import (
	"path"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// jsMembers maps a binding (or class scope) to the member names that may have
// been replaced. "*" stands for any member.
type jsMembers[K comparable] map[K]map[string]bool

func (m jsMembers[K]) add(owner K, name string) {
	if m[owner] == nil {
		m[owner] = make(map[string]bool)
	}
	m[owner][name] = true
}

func (m jsMembers[K]) has(owner K, name string) bool {
	return m[owner][name] || m[owner]["*"]
}

// jsClassFacts holds the per-file evidence behind class destinations.
type jsClassFacts struct {
	locals     map[string]declarationKey // Unshadowed top-level classes.
	reassigned map[string]bool
	writes     jsMembers[string] // By receiver binding name.
	thisWrites jsMembers[uint32] // By enclosing class body owner.
	members    map[uint32]jsClassMembers
	// parents follows the child links. The embedded parser's Parent can
	// report a discarded parse alternative, which would hide a write.
	parents map[*ts.Node]*ts.Node
	// Context found on the way down, so no node needs a walk to the root.
	literalValues map[*ts.Node]bool     // Literals used as values.
	reflected     map[*ts.Node]bool     // First arguments of mutating helpers.
	thisMethods   map[*ts.Node]*ts.Node // Method whose this a call observes.
	staticMethods map[*ts.Node]bool     // static on the line before the name.
}

// jsContext is what a node inherits from its ancestors.
type jsContext struct {
	node               *ts.Node
	written, reflected bool
	owner, method      *ts.Node // Class of this, and its observing method.
}

type jsClassMembers struct {
	opaque bool
	shared map[string]bool // Names also used by a field or accessor.
}

// jsCollectClassFacts returns nil when the file cannot prove any class
// destination, including CommonJS files.
func (t treeSource) jsCollectClassFacts(root *ts.Node) *jsClassFacts {
	if path.Ext(t.path) == ".cjs" {
		return nil
	}
	facts := &jsClassFacts{
		locals: make(map[string]declarationKey), reassigned: make(map[string]bool),
		writes: make(jsMembers[string]), thisWrites: make(jsMembers[uint32]),
		members: make(map[uint32]jsClassMembers), parents: make(map[*ts.Node]*ts.Node),
		literalValues: make(map[*ts.Node]bool), reflected: make(map[*ts.Node]bool),
		thisMethods: make(map[*ts.Node]*ts.Node), staticMethods: make(map[*ts.Node]bool),
	}
	names := make(map[uint32]bool) // Declaration name offsets.
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		domain := "js-local"
		if t.kind(n) == "export_statement" {
			if t.direct(n, "default") == nil {
				domain = "js-export"
			}
			n = t.direct(n, "class_declaration")
		}
		if t.kind(n) != "class_declaration" {
			continue
		}
		id := t.field(n, "name")
		name := t.identifier(id)
		if name == "" {
			continue
		}
		names[id.StartByte()] = true
		if _, duplicate := facts.locals[name]; duplicate {
			facts.locals[name] = declarationKey{}
		} else {
			facts.locals[name] = declarationKey{domain, t.path, name}
		}
	}

	stack := []jsContext{{node: root}}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := at.node
		switch t.jsBindingKind(n, facts.parents[n]) {
		case "with_statement":
			return nil
		case "identifier", "shorthand_property_identifier_pattern", "shorthand_property_identifier":
			name := n.Text(t.source)
			if name == "eval" || strings.ContainsRune(name, '\\') {
				return nil
			}
			if at.written {
				facts.reassigned[name] = true
			}
			if at.reflected {
				facts.writes.add(name, "*")
			}
			if _, ok := facts.locals[name]; ok && !names[n.StartByte()] && (at.written || !t.jsClassUse(n, facts)) {
				facts.locals[name] = declarationKey{}
			}
		case "this":
			if at.reflected {
				t.jsTaint(at, n, "*", facts)
			}
		case "property_identifier":
			if strings.ContainsRune(n.Text(t.source), '\\') {
				return nil
			}
		case "member_expression", "subscript_expression":
			t.jsRecordMemberWrite(at, facts)
		case "call_expression":
			if at.method != nil {
				facts.thisMethods[n] = at.method
			}
			if arg := t.jsReflectiveTarget(n); arg != nil {
				facts.reflected[arg] = true
			}
		case "class_body":
			t.jsRecordStaticNewlines(n, facts)
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				facts.parents[child] = n
				stack = append(stack, t.jsChildContext(at, child, facts))
			}
		}
	}
	return facts
}

// jsChildContext derives what child inherits from its parent.
func (t treeSource) jsChildContext(at jsContext, child *ts.Node, facts *jsClassFacts) jsContext {
	parent := at.node
	next := jsContext{node: child, owner: at.owner, method: at.method}

	// Destructuring can parse as literals, so wrappers pass the target down.
	switch t.kind(parent) {
	case "assignment_expression", "augmented_assignment_expression", "for_in_statement":
		next.written = sameSpan(t.field(parent, "left"), child)
	case "update_expression":
		next.written = true
	case "unary_expression":
		next.written = t.direct(parent, "delete") != nil
	case "assignment_pattern", "object_assignment_pattern":
		next.written = at.written && sameSpan(t.field(parent, "left"), child)
	case "pair", "pair_pattern":
		next.written = at.written && !sameSpan(t.field(parent, "key"), child)
	case "object", "array", "object_pattern", "array_pattern", "rest_pattern",
		"spread_element", "parenthesized_expression", "as_expression", "satisfies_expression",
		"non_null_expression", "type_assertion", "instantiation_expression":
		next.written = at.written
	}

	// Follow a helper's target through anything that can still denote it.
	next.reflected = at.reflected || facts.reflected[child]
	if at.reflected {
		switch t.kind(parent) {
		case "member_expression":
			switch t.identifier(t.field(parent, "property")) {
			case "constructor", "prototype", "__proto__":
				next.reflected = sameSpan(t.field(parent, "object"), child)
			default:
				next.reflected = false
			}
		case "subscript_expression":
			next.reflected = sameSpan(t.field(parent, "object"), child)
		case "object", "arrow_function", "function_expression", "function":
			next.reflected = false
		case "array":
			next.reflected = t.kind(facts.parents[parent]) == "spread_element"
		}
	}

	switch t.kind(child) {
	case "object", "array", "pair":
		switch t.kind(parent) {
		case "object", "array", "pair":
			facts.literalValues[child] = facts.literalValues[parent]
		case "arguments", "return_statement":
			facts.literalValues[child] = true
		case "variable_declarator":
			facts.literalValues[child] = sameSpan(t.field(parent, "value"), child)
		case "assignment_expression":
			facts.literalValues[child] = sameSpan(t.field(parent, "right"), child)
		}
	}

	switch t.kind(parent) {
	case "method_definition":
		next.method = nil
		if body := facts.parents[parent]; t.kind(body) == "class_body" {
			if name := t.field(parent, "name"); name != nil && child.StartByte() >= name.EndByte() {
				next.owner, next.method = facts.parents[body], parent
			}
		}
	case "field_definition", "public_field_definition":
		next.method = nil
		if sameSpan(t.field(parent, "value"), child) {
			next.owner = facts.parents[facts.parents[parent]]
		}
	case "class_static_block":
		next.method, next.owner = nil, facts.parents[facts.parents[parent]]
	case "function_declaration", "function_expression", "function", "generator_function",
		"generator_function_declaration", "class_body":
		next.method = nil
	}
	return next
}

// The parser reads `static` followed by a newline as a field of its own, while
// JavaScript applies it to the method that follows.
func (t treeSource) jsRecordStaticNewlines(body *ts.Node, facts *jsClassFacts) {
	static := false
	for i := 0; i < body.ChildCount(); i++ {
		item := body.Child(i)
		switch t.kind(item) {
		case "comment":
			continue
		case "method_definition":
			if static {
				facts.staticMethods[item] = true
			}
		}
		static = (t.kind(item) == "field_definition" || t.kind(item) == "public_field_definition") &&
			item.ChildCount() == 1 && item.Text(t.source) == "static"
	}
}

// jsClassUse lists the occurrences that cannot declare or assign a binding.
func (t treeSource) jsClassUse(n *ts.Node, facts *jsClassFacts) bool {
	parent := facts.parents[n]
	if t.kind(n) == "shorthand_property_identifier" {
		return t.kind(parent) == "object" && facts.literalValues[parent]
	}
	if t.jsBindingKind(n, parent) != "identifier" {
		return false
	}
	switch t.kind(parent) {
	case "export_specifier", "export_statement", "class_heritage", "extends_clause":
		return true
	}
	return t.jsValueReadAt(n, parent, func(literal *ts.Node) bool { return facts.literalValues[literal] })
}

// jsReceiverChain splits a member access into its identifier or this root and
// property names. Computed and unreadable segments are "*".
func (t treeSource) jsReceiverChain(n *ts.Node) (*ts.Node, []string) {
	var chain []string
	for depth := 0; depth < 16; depth++ {
		var name string
		switch t.kind(n) {
		case "member_expression":
			name = t.identifier(t.field(n, "property"))
		case "subscript_expression":
			name = t.jsLiteralName(t.field(n, "index"))
		case "identifier", "this":
			return n, chain
		default:
			return nil, nil
		}
		if name == "" {
			name = "*"
		}
		chain = append([]string{name}, chain...)
		n = t.jsUngroupExpression(t.field(n, "object"))
	}
	return nil, nil
}

// taint records that member of the object named by root may be replaced. at is
// the context holding the access.
func (t treeSource) jsTaint(at jsContext, root *ts.Node, member string, facts *jsClassFacts) {
	if t.kind(root) != "this" {
		if name := t.identifier(root); name != "" {
			facts.writes.add(name, member)
		}
		return
	}
	if at.owner != nil {
		facts.thisWrites.add(at.owner.StartByte(), member)
	}
}

func (t treeSource) jsRecordMemberWrite(at jsContext, facts *jsClassFacts) {
	n := at.node
	root, chain := t.jsReceiverChain(n)
	if root == nil || len(chain) == 0 {
		return
	}
	last := chain[len(chain)-1]
	// A prototype that escapes can be changed anywhere.
	if last == "prototype" || last == "__proto__" {
		parent := facts.parents[n]
		kind := t.kind(parent)
		if (kind != "member_expression" && kind != "subscript_expression") ||
			!sameSpan(t.field(parent, "object"), n) || at.written {
			t.jsTaint(at, root, "*", facts)
		}
		return
	}
	if !at.written {
		return
	}
	// A computed first step, "*", may also lead back to the class.
	for len(chain) > 1 && (chain[0] == "prototype" || chain[0] == "constructor" || chain[0] == "*") {
		chain = chain[1:]
	}
	switch {
	case chain[0] == "__proto__":
		t.jsTaint(at, root, "*", facts)
	case len(chain) == 1:
		t.jsTaint(at, root, chain[0], facts)
	}
}

// jsLiteralName reads an unescaped string index, or returns "".
func (t treeSource) jsLiteralName(index *ts.Node) string {
	if t.kind(index) != "string" {
		return ""
	}
	raw := index.Text(t.source)
	if len(raw) < 3 || strings.ContainsRune(raw, '\\') {
		return ""
	}
	return raw[1 : len(raw)-1]
}

// jsReflectiveTarget returns the argument an Object or Reflect helper may
// assign members on. A helper chosen by a computed name may be any of them.
func (t treeSource) jsReflectiveTarget(n *ts.Node) *ts.Node {
	callee := t.jsUngroupExpression(t.field(n, "function"))
	// helper.call(receiver, target) and helper.apply(receiver, [target]) move
	// the target one argument further.
	var via string
	if t.kind(callee) == "member_expression" {
		if property := t.identifier(t.field(callee, "property")); property == "call" || property == "apply" {
			inner := t.jsUngroupExpression(t.field(callee, "object"))
			if kind := t.kind(inner); kind == "member_expression" || kind == "subscript_expression" {
				via, callee = property, inner
			}
		}
	}
	var name string
	switch t.kind(callee) {
	case "member_expression":
		name = t.identifier(t.field(callee, "property"))
	case "subscript_expression":
		if name = t.jsLiteralName(t.field(callee, "index")); name == "" {
			name = "assign"
		}
	default:
		return nil
	}
	switch t.identifier(t.jsUngroupExpression(t.field(callee, "object"))) {
	case "Object", "Reflect":
	default:
		return nil
	}
	switch name {
	case "assign", "defineProperty", "defineProperties", "setPrototypeOf", "set":
	default:
		return nil
	}
	args := t.field(n, "arguments")
	switch via {
	case "call":
		return t.jsNthValue(args, 1)
	case "apply":
		list := t.jsNthValue(args, 1)
		if t.kind(list) == "array" {
			return t.jsNthValue(list, 0)
		}
		return list
	}
	return t.jsNthValue(args, 0)
}

// jsNthValue returns the nth named child of a list, ignoring comments.
func (t treeSource) jsNthValue(list *ts.Node, n int) *ts.Node {
	for i := 0; list != nil && i < list.ChildCount(); i++ {
		if child := list.Child(i); child != nil && child.IsNamed() && t.kind(child) != "comment" {
			if n == 0 {
				return child
			}
			n--
		}
	}
	return nil
}

// jsClassMemberFacts summarizes what prevents a method of class from being the
// only member with its name.
func (t treeSource) jsClassMemberFacts(class *ts.Node, facts *jsClassFacts) jsClassMembers {
	if known, ok := facts.members[class.StartByte()]; ok {
		return known
	}
	members := jsClassMembers{shared: make(map[string]bool), opaque: t.jsDecorated(class, facts)}
	body := t.field(class, "body")
	for i := 0; body != nil && i < body.ChildCount(); i++ {
		item := body.Child(i)
		var id *ts.Node
		switch t.kind(item) {
		case "decorator":
			members.opaque = true
			continue
		case "method_definition":
			id = t.field(item, "name")
			t.tsParameterProperties(item, members.shared)
		case "field_definition":
			id = t.field(item, "property")
		case "public_field_definition", "method_signature", "abstract_method_signature":
			// Fields, overloads and abstract members leave a name unproven.
			id = t.field(item, "name")
		default:
			continue
		}
		if t.direct(item, "decorator") != nil {
			members.opaque = true
		}
		switch t.kind(id) {
		case "property_identifier", "private_property_identifier":
		default: // Computed, string and numeric names can collide.
			members.opaque = true
			continue
		}
		if t.kind(item) != "method_definition" || t.direct(item, "get") != nil || t.direct(item, "set") != nil {
			members.shared[t.identifier(id)] = true
		}
	}
	facts.members[class.StartByte()] = members
	return members
}

func (t treeSource) jsDecorated(class *ts.Node, facts *jsClassFacts) bool {
	return t.direct(class, "decorator") != nil || t.direct(facts.parents[class], "decorator") != nil
}

func (r *treeResolver) jsClassDeclaration(n *ts.Node, symbol *Symbol) {
	facts := r.jsClasses
	if facts == nil {
		return
	}
	switch r.kind(n) {
	case "class_declaration":
		parent := facts.parents[n]
		exported := r.kind(parent) == "export_statement"
		defaulted := exported && r.direct(parent, "default") != nil
		if exported {
			parent = facts.parents[parent]
		}
		if r.kind(parent) != "program" || facts.reassigned[symbol.Name] || r.jsDecorated(n, facts) {
			return
		}
		scope := r.javaClassScope(n)
		id := r.field(n, "name")
		symbol.jsLocalExport = r.jsIsLocalExport(n, *symbol)
		switch {
		case exported && !defaulted:
			symbol.key = declarationKey{"js-export", r.path, symbol.Name}
			if r.jsExportBindingCounts[symbol.Name] != 1 {
				symbol.key = declarationKey{}
				return
			}
			symbol.jsReexportable = !r.jsHoisted.mayBind(symbol.Name)
		default:
			symbol.jsDefaultExport = r.jsDefaultFunction != 0 && id != nil && id.StartByte() == r.jsDefaultFunction
			local := facts.locals[symbol.Name]
			if local.domain == "" && !symbol.jsDefaultExport && !symbol.jsLocalExport {
				return
			}
			symbol.key = local
		}
		symbol.eligible = true
		symbol.jsClassScope = scope
	case "method_definition":
		body := facts.parents[n]
		if r.kind(body) != "class_body" || r.direct(n, "get") != nil || r.direct(n, "set") != nil {
			return
		}
		class := facts.parents[body]
		if r.typeScript != nil && r.typeScript.tainted[r.jsClassName(class, facts)] {
			return
		}
		members := r.jsClassMemberFacts(class, facts)
		name := symbol.Name
		if name == "constructor" || members.opaque || members.shared[name] ||
			facts.thisWrites.has(class.StartByte(), name) || facts.writes.has(r.jsClassName(class, facts), name) {
			return
		}
		symbol.key = declarationKey{r.jsMethodDomain(n, facts), r.javaClassScope(class), name}
		symbol.eligible = true
	}
}

func (t treeSource) jsClassName(class *ts.Node, facts *jsClassFacts) string {
	if name := t.identifier(t.field(class, "name")); name != "" {
		return name
	}
	if parent := facts.parents[class]; t.kind(parent) == "variable_declarator" {
		return t.identifier(t.field(parent, "name"))
	}
	return ""
}

func (t treeSource) jsMethodDomain(method *ts.Node, facts *jsClassFacts) string {
	if t.direct(method, "static") != nil || facts.staticMethods[method] {
		return jsStaticMethod
	}
	return jsInstanceMethod
}

// jsSlotKey identifies a member path read through a namespace binding.
func jsSlotKey(binding jsNamespace, member string) declarationKey {
	if binding.module == "" {
		return declarationKey{}
	}
	if binding.exported != "" {
		member = binding.exported + "." + member
	}
	domain := "js-export"
	if strings.ContainsRune(member, '.') {
		domain = jsNamespaceMember
	}
	return declarationKey{domain, binding.module, member}
}

// jsClassKey finds where a class named by a plain binding is declared.
func (r *treeResolver) jsClassKey(name string) declarationKey {
	if key, imported := r.imports[name]; imported {
		return key
	}
	if r.jsClasses != nil {
		return r.jsClasses.locals[name]
	}
	return declarationKey{}
}

// jsConstruct handles `new X()` and `new api.X()`.
func (r *treeResolver) jsConstruct(n *ts.Node, ref *Reference) {
	ref.jsUse = jsConstructUse
	if r.jsCommonJS || r.jsClasses == nil {
		return
	}
	callee := r.field(n, "constructor")
	if r.kind(callee) == "identifier" {
		ref.key = r.jsClassKey(r.identifier(callee))
	} else if object, member := r.jsMemberPath(callee, true); object != nil {
		ref.key = jsSlotKey(r.jsNamespaces[r.identifier(object)], member)
	}
}

// jsMethodCall handles `this.method()` and the class reading of
// `X.method()`, which is tried only if no function export matched.
func (r *treeResolver) jsMethodCall(n *ts.Node, ref *Reference) {
	callee := r.field(n, "function")
	if r.jsClasses == nil || r.kind(callee) != "member_expression" ||
		r.direct(n, "optional_chain") != nil || r.direct(callee, "optional_chain") != nil {
		return
	}
	property := r.field(callee, "property")
	name := r.identifier(property)
	if name == "" {
		return
	}
	object := r.field(callee, "object")
	if r.kind(object) == "this" {
		if method := r.jsClasses.thisMethods[n]; method != nil {
			class := r.jsClasses.parents[r.jsClasses.parents[method]]
			ref.key = declarationKey{r.jsMethodDomain(method, r.jsClasses), r.javaClassScope(class), name}
		}
		return
	}
	var root string
	if r.kind(object) == "identifier" {
		root = r.identifier(object)
		ref.jsClass = r.jsClassKey(root)
	} else if base, member := r.jsMemberPath(object, true); base != nil {
		root = r.identifier(base)
		ref.jsClass = jsSlotKey(r.jsNamespaces[root], member)
	}
	if ref.jsClass.domain == "" || r.jsClasses.writes.has(root, name) {
		ref.jsClass = declarationKey{}
		return
	}
	ref.jsMember = name
}

// tsParameterProperties marks the fields a constructor declares through its
// parameters.
func (t treeSource) tsParameterProperties(method *ts.Node, shared map[string]bool) {
	if t.identifier(t.field(method, "name")) != "constructor" {
		return
	}
	list := t.field(method, "parameters")
	for i := 0; list != nil && i < list.ChildCount(); i++ {
		if name := t.tsParameterProperty(list.Child(i)); name != "" {
			shared[name] = true
		}
	}
}
