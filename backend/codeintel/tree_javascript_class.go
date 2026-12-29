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

	stack := []*ts.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch t.kind(n) {
		case "with_statement":
			return nil
		case "identifier", "shorthand_property_identifier_pattern", "shorthand_property_identifier":
			name := n.Text(t.source)
			if name == "eval" || strings.ContainsRune(name, '\\') {
				return nil
			}
			written := t.jsWritten(n, facts)
			if written {
				facts.reassigned[name] = true
			}
			if _, ok := facts.locals[name]; ok && !names[n.StartByte()] && (written || !t.jsClassUse(n, facts.parents[n])) {
				facts.locals[name] = declarationKey{}
			}
		case "property_identifier":
			if strings.ContainsRune(n.Text(t.source), '\\') {
				return nil
			}
		case "member_expression", "subscript_expression":
			t.jsRecordMemberWrite(n, facts)
		case "call_expression":
			t.jsRecordReflectiveWrite(n, facts)
		}
		for i := n.ChildCount() - 1; i >= 0; i-- {
			if child := n.Child(i); child != nil && child.IsNamed() {
				facts.parents[child] = n
				stack = append(stack, child)
			}
		}
	}
	return facts
}

// jsClassUse lists the occurrences that cannot declare or assign a binding.
func (t treeSource) jsClassUse(n, parent *ts.Node) bool {
	if t.kind(n) == "shorthand_property_identifier" {
		r := &treeResolver{treeSource: t}
		return t.kind(parent) == "object" && r.jsLiteralIsValue(parent)
	}
	if t.kind(n) != "identifier" {
		return false
	}
	switch t.kind(parent) {
	case "new_expression":
		return sameSpan(t.field(parent, "constructor"), n)
	case "export_specifier", "export_statement", "class_heritage":
		return true
	}
	return (&treeResolver{treeSource: t}).jsValueRead(n)
}

// jsWritten reports an assignment, update, delete or destructuring target.
// Destructuring can parse as literals, so wrappers are followed outward.
func (t treeSource) jsWritten(n *ts.Node, facts *jsClassFacts) bool {
	for {
		parent := facts.parents[n]
		switch t.kind(parent) {
		case "assignment_expression", "augmented_assignment_expression", "for_in_statement":
			return sameSpan(t.field(parent, "left"), n)
		case "update_expression":
			return true
		case "unary_expression":
			return t.direct(parent, "delete") != nil
		case "assignment_pattern", "object_assignment_pattern":
			if !sameSpan(t.field(parent, "left"), n) {
				return false
			}
		case "pair", "pair_pattern":
			if sameSpan(t.field(parent, "key"), n) {
				return false
			}
		case "object", "array", "object_pattern", "array_pattern", "rest_pattern",
			"spread_element", "parenthesized_expression":
		default:
			return false
		}
		n = parent
	}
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
// the traversed node holding the access.
func (t treeSource) jsTaint(at, root *ts.Node, member string, facts *jsClassFacts) {
	if t.kind(root) != "this" {
		if name := t.identifier(root); name != "" {
			facts.writes.add(name, member)
		}
		return
	}
	for p := facts.parents[at]; p != nil; p = facts.parents[p] {
		if t.kind(p) == "class_body" && facts.parents[p] != nil {
			facts.thisWrites.add(facts.parents[p].StartByte(), member)
		}
	}
}

func (t treeSource) jsRecordMemberWrite(n *ts.Node, facts *jsClassFacts) {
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
			!sameSpan(t.field(parent, "object"), n) || t.jsWritten(n, facts) {
			t.jsTaint(n, root, "*", facts)
		}
		return
	}
	if !t.jsWritten(n, facts) {
		return
	}
	for len(chain) > 1 && (chain[0] == "prototype" || chain[0] == "constructor") {
		chain = chain[1:]
	}
	switch {
	case chain[0] == "__proto__":
		t.jsTaint(n, root, "*", facts)
	case len(chain) == 1:
		t.jsTaint(n, root, chain[0], facts)
	}
}

// Object and Reflect helpers can assign members without an assignment.
func (t treeSource) jsRecordReflectiveWrite(n *ts.Node, facts *jsClassFacts) {
	callee := t.field(n, "function")
	if t.kind(callee) != "member_expression" {
		return
	}
	switch t.identifier(t.field(callee, "object")) {
	case "Object", "Reflect":
	default:
		return
	}
	switch t.identifier(t.field(callee, "property")) {
	case "assign", "defineProperty", "defineProperties", "setPrototypeOf", "set":
	default:
		return
	}
	args := t.field(n, "arguments")
	for i := 0; args != nil && i < args.ChildCount(); i++ {
		if arg := args.Child(i); arg != nil && arg.IsNamed() && t.kind(arg) != "comment" {
			if kind := t.kind(arg); kind == "identifier" || kind == "this" {
				t.jsTaint(n, arg, "*", facts)
			}
			return
		}
	}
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
		case "field_definition":
			id = t.field(item, "property")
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
		if t.kind(item) == "field_definition" || t.direct(item, "get") != nil || t.direct(item, "set") != nil {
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
		members := r.jsClassMemberFacts(class, facts)
		name := symbol.Name
		if name == "constructor" || members.opaque || members.shared[name] ||
			facts.thisWrites.has(class.StartByte(), name) || facts.writes.has(r.jsClassName(class, facts), name) {
			return
		}
		symbol.key = declarationKey{r.jsMethodDomain(n), r.javaClassScope(class), name}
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

func (t treeSource) jsMethodDomain(method *ts.Node) string {
	if t.direct(method, "static") != nil {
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
		if method := r.jsThisMethod(n); method != nil {
			class := r.jsClasses.parents[r.jsClasses.parents[method]]
			ref.key = declarationKey{r.jsMethodDomain(method), r.javaClassScope(class), name}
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

// jsThisMethod returns the class method whose this a call observes: arrow
// functions keep it, every other function or initializer does not.
func (r *treeResolver) jsThisMethod(n *ts.Node) *ts.Node {
	parents := r.jsClasses.parents
	for p := parents[n]; p != nil; p = parents[p] {
		switch r.kind(p) {
		case "method_definition":
			name := r.field(p, "name")
			if r.kind(parents[p]) != "class_body" || name == nil || n.StartByte() < name.EndByte() {
				return nil
			}
			return p
		case "function_declaration", "function_expression", "function", "generator_function",
			"generator_function_declaration", "class_body", "field_definition", "class_static_block":
			return nil
		}
	}
	return nil
}
