//go:build gotreesitter_no_copyleft

package codeintel

import (
	"math"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type pyScopeKind uint8

const (
	pyModuleScope pyScopeKind = iota
	pyFunctionScope
	pyClassScope
	pyExpressionScope // Lambdas and comprehensions.
)

type pyScope struct {
	kind              pyScopeKind
	parent            *pyScope
	depth             int
	inClass           bool
	bindings          map[string]*pyBinding
	globals, nonlocal map[string]bool
}

func pyChild(parent *pyScope, kind pyScopeKind) *pyScope {
	return &pyScope{kind: kind, parent: parent, depth: parent.depth + 1,
		inClass: parent.inClass || kind == pyClassScope}
}

func (s *pyScope) bind(name string, b pyBinding) {
	if s.bindings == nil {
		s.bindings = make(map[string]*pyBinding)
	}
	old := s.bindings[name]
	switch {
	case old == nil:
		s.bindings[name] = &b
	case old.chains != nil && b.chains != nil: // `import a.b` and `import a.c`.
		old.ok = old.ok && b.ok
		old.end = min(old.end, b.end)
		for prefix, end := range b.chains {
			if previous, seen := old.chains[prefix]; !seen || end < previous {
				old.chains[prefix] = end
			}
		}
	default:
		old.ok = false
	}
}

type pyFrame struct {
	node        *ts.Node
	scope       *pyScope
	conditional bool // Not a direct statement of its module or function.
	decorated   bool
}

type pyCall struct {
	scope *pyScope
	chain []string
	start uint32
	at    Location // Set only for a reported call.
}

type pyWalk struct {
	treeSource
	module   *pyScope
	facts    *pyModule
	globaled map[string]bool
	stack    []pyFrame
	calls    []pyCall
	patching []pyCall // Receivers of setattr with a computed name.
}

// pyAnalyze records the bindings of a module and what each call may denote,
// and appends the hidden reference that carries the module to the snapshot.
func (t treeSource) pyAnalyze(root *ts.Node, refs []Reference) []Reference {
	w := &pyWalk{treeSource: t, module: &pyScope{}, facts: &pyModule{}, globaled: make(map[string]bool)}
	w.stack = []pyFrame{{node: root, scope: w.module}}
	for len(w.stack) > 0 {
		f := w.stack[len(w.stack)-1]
		w.stack = w.stack[:len(w.stack)-1]
		w.visit(f)
	}
	w.facts.bindings = make(map[string]pyBinding, len(w.module.bindings))
	for name, b := range w.module.bindings {
		b.ok = b.ok && !w.globaled[name]
		w.facts.bindings[name] = *b
	}
	for _, call := range w.patching {
		if use := w.use(call); use != nil && use.b.kind != pyDefinition {
			w.facts.patchedImports = append(w.facts.patchedImports, *use)
		}
	}
	if !w.facts.uncertain {
		uses := make(map[Location]*pyUse, len(w.calls))
		for _, call := range w.calls {
			if use := w.use(call); use != nil {
				uses[call.at] = use
			}
		}
		for i := range refs {
			if refs[i].Kind == "call" {
				refs[i].py = uses[refs[i].Location]
			}
		}
	}
	return append(refs, Reference{Location: Location{Path: t.path}, Kind: pyModuleKind, pyModule: w.facts, hidden: true})
}

// use applies Python's scope rules to the first name of a chain. It returns nil
// unless one unconditional definition or import can be the value read.
func (w *pyWalk) use(call pyCall) *pyUse {
	head := call.chain[0]
	if call.scope.depth > 32 {
		return nil
	}
	for _, name := range call.chain {
		// Private names are mangled inside classes.
		if call.scope.inClass && strings.HasPrefix(name, "__") && !strings.HasSuffix(name, "__") {
			return nil
		}
	}
	limit := call.start
	var b *pyBinding
	s := call.scope
	for s != w.module {
		if s.globals[head] {
			// The declaring function runs after the module has started.
			if s.kind == pyFunctionScope {
				limit = math.MaxUint32
			}
			s = w.module
			break
		}
		if s.nonlocal[head] {
			return nil
		}
		// A class body is invisible to the scopes nested in it.
		if s.kind != pyClassScope || s == call.scope {
			if b = s.bindings[head]; b != nil {
				if s.kind == pyClassScope || b.kind == pyDefinition {
					return nil
				}
				break
			}
		}
		if s.kind == pyFunctionScope {
			limit = math.MaxUint32
		}
		s = s.parent
	}
	global := s == w.module
	if global {
		if b = w.module.bindings[head]; b == nil || w.globaled[head] {
			return nil
		}
	}
	if !b.ok || b.end > limit {
		return nil
	}
	return &pyUse{b: *b, head: head, rest: call.chain[1:], global: global, limit: limit}
}

func (w *pyWalk) push(n *ts.Node, f pyFrame) {
	if n != nil {
		f.node = n
		w.stack = append(w.stack, f)
	}
}

func (w *pyWalk) children(n *ts.Node, f pyFrame) {
	for i := n.ChildCount() - 1; i >= 0; i-- {
		if child := n.Child(i); child != nil && child.IsNamed() {
			w.push(child, f)
		}
	}
}

func (w *pyWalk) kind(n *ts.Node) string {
	if n == nil {
		return ""
	}
	return n.Type(w.lang)
}

func (w *pyWalk) visit(f pyFrame) {
	n, s := f.node, f.scope
	next := pyFrame{scope: s, conditional: f.conditional}
	other := pyBinding{kind: pyOther}
	switch w.kind(n) {
	case "function_definition", "class_definition":
		name := w.identifier(w.field(n, "name"))
		kind, inner := pyDefinition, pyFunctionScope
		if w.kind(n) == "class_definition" {
			kind, inner = pyOther, pyClassScope
		}
		s.bind(name, pyBinding{kind: kind, ok: !f.conditional && !f.decorated, end: n.EndByte(),
			loc: w.location(w.field(n, "name"))})
		scope := pyChild(s, inner)
		// Parameters bind inside; defaults, bases and annotations are read outside.
		if parameters := w.field(n, "parameters"); parameters != nil {
			w.parameters(parameters, scope)
		}
		body := w.field(n, "body")
		for i := 0; i < n.ChildCount(); i++ {
			child := n.Child(i)
			switch {
			case child == nil || !child.IsNamed():
			case body != nil && child.StartByte() == body.StartByte():
				w.push(child, pyFrame{scope: scope})
			default:
				w.push(child, next)
			}
		}
		return
	case "decorated_definition":
		next.decorated = true
	case "lambda":
		scope := pyChild(s, pyExpressionScope)
		parameters := w.field(n, "parameters")
		if parameters != nil {
			w.parameters(parameters, scope)
			w.push(parameters, next)
		}
		w.push(w.field(n, "body"), pyFrame{scope: scope})
		return
	case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
		scope := pyChild(s, pyExpressionScope)
		first := true
		for i := 0; i < n.ChildCount(); i++ {
			child := n.Child(i)
			switch {
			case child == nil || !child.IsNamed():
			case first && w.kind(child) == "for_in_clause":
				first = false
				left, right := w.field(child, "left"), w.field(child, "right")
				w.targets(left, scope, other)
				w.push(left, pyFrame{scope: scope})
				w.push(right, next) // The first iterable is read outside.
			default:
				w.push(child, pyFrame{scope: scope})
			}
		}
		return
	case "if_statement", "for_statement", "while_statement", "try_statement", "with_statement", "match_statement":
		next.conditional = true
		if w.kind(n) == "for_statement" {
			w.targets(w.field(n, "left"), s, other)
		}
	case "for_in_clause":
		w.targets(w.field(n, "left"), s, other)
	case "assignment", "augmented_assignment":
		w.targets(w.field(n, "left"), s, other)
	case "named_expression":
		scope := s
		for scope.kind == pyExpressionScope {
			scope = scope.parent
		}
		w.targets(w.field(n, "name"), scope, other)
	case "as_pattern":
		alias := w.field(n, "alias")
		if count := n.NamedChildCount(); alias == nil && count > 1 {
			alias = n.NamedChild(count - 1)
		}
		w.targets(alias, s, other)
	case "delete_statement", "type_alias_statement":
		// `type(x).name = v` parses as a type alias.
		for i := 0; i < n.NamedChildCount(); i++ {
			w.targets(n.NamedChild(i), s, other)
			if w.kind(n) == "type_alias_statement" {
				break
			}
		}
	case "case_pattern":
		w.captures(n, s)
		return
	case "global_statement", "nonlocal_statement":
		for i := 0; i < n.NamedChildCount(); i++ {
			name := w.identifier(n.NamedChild(i))
			if w.kind(n) == "nonlocal_statement" {
				if s.nonlocal == nil {
					s.nonlocal = make(map[string]bool)
				}
				s.nonlocal[name] = true
				continue
			}
			if s.globals == nil {
				s.globals = make(map[string]bool)
			}
			s.globals[name] = true
			w.globaled[name] = true
		}
		return
	case "import_statement", "import_from_statement":
		w.imports(n, f)
		return
	case "call":
		w.call(n, s)
	case "identifier":
		switch n.Text(w.source) {
		case "exec", "eval", "globals", "locals", "vars", "__dict__", "__globals__", "__builtins__", "__code__", "__import__":
			w.facts.uncertain = true
		case "__path__":
			w.facts.uncertain, w.facts.redirects = true, true
		}
	case "attribute":
		object, member := w.field(n, "object"), w.identifier(w.field(n, "attribute"))
		switch {
		case member == "__dict__" || member == "__globals__" || member == "__code__",
			member == "modules" && w.identifier(object) == "sys":
			w.facts.uncertain = true
		}
		w.push(object, next) // A member name is not a read of that name.
		return
	}
	w.children(n, next)
}

func (w *pyWalk) parameters(n *ts.Node, scope *pyScope) {
	for i := 0; i < n.NamedChildCount(); i++ {
		p := n.NamedChild(i)
		switch w.kind(p) {
		case "default_parameter", "typed_default_parameter":
			p = w.field(p, "name")
		case "typed_parameter":
			p = p.NamedChild(0)
		}
		w.targets(p, scope, pyBinding{kind: pyOther})
	}
}

// targets binds the names written by an assignment-like target and records the
// attributes it patches.
func (w *pyWalk) targets(n *ts.Node, s *pyScope, b pyBinding) {
	pending := []*ts.Node{n}
	for len(pending) > 0 {
		n, pending = pending[len(pending)-1], pending[:len(pending)-1]
		switch w.kind(n) {
		case "":
		case "identifier":
			s.bind(n.Text(w.source), b)
		case "attribute":
			if receiver := w.identifier(w.field(n, "object")); receiver != "self" && receiver != "cls" {
				w.facts.patch(w.identifier(w.field(n, "attribute")))
			}
		case "subscript":
		default:
			for i := 0; i < n.NamedChildCount(); i++ {
				pending = append(pending, n.NamedChild(i))
			}
		}
	}
}

// captures treats every name of a match pattern as bound.
func (w *pyWalk) captures(n *ts.Node, s *pyScope) {
	pending := []*ts.Node{n}
	for len(pending) > 0 {
		n, pending = pending[len(pending)-1], pending[:len(pending)-1]
		if w.kind(n) == "identifier" {
			s.bind(n.Text(w.source), pyBinding{kind: pyOther})
		}
		for i := 0; i < n.NamedChildCount(); i++ {
			pending = append(pending, n.NamedChild(i))
		}
	}
}

func (w *pyWalk) imports(n *ts.Node, f pyFrame) {
	b := pyBinding{kind: pyFromName, ok: !f.conditional, end: n.EndByte()}
	module := w.field(n, "module_name")
	if w.kind(n) == "import_statement" {
		b.kind = pyModuleName
	} else if w.kind(module) == "relative_import" {
		for i := 0; i < module.NamedChildCount(); i++ {
			switch part := module.NamedChild(i); w.kind(part) {
			case "import_prefix":
				b.level = strings.Count(part.Text(w.source), ".")
			case "dotted_name":
				b.path = w.qualified(part, 0)
			}
		}
		b.ok = b.ok && b.level > 0
	} else {
		b.path = w.qualified(module, 0)
		b.ok = b.ok && b.path != ""
	}
	for i := 0; i < n.NamedChildCount(); i++ {
		child := n.NamedChild(i)
		if module != nil && child.StartByte() == module.StartByte() {
			continue
		}
		item, name, alias := b, "", ""
		switch w.kind(child) {
		case "wildcard_import":
			w.facts.uncertain = true
			continue
		case "aliased_import":
			name, alias = w.qualified(w.field(child, "name"), 0), w.identifier(w.field(child, "alias"))
		case "dotted_name":
			name = w.qualified(child, 0)
		default:
			continue
		}
		local := alias
		switch {
		case b.kind == pyFromName:
			item.name = name
			if local == "" {
				local = name
			}
		case alias != "":
			item.path = name
		default:
			local, _, _ = strings.Cut(name, ".")
			item.path, item.chains = local, make(map[string]uint32)
			for prefix := name; prefix != ""; {
				item.chains[prefix] = item.end
				prefix = prefix[:max(strings.LastIndexByte(prefix, '.'), 0)]
			}
		}
		f.scope.bind(local, item)
	}
}

// call records a call and the patching done through setattr and patch.object.
func (w *pyWalk) call(n *ts.Node, s *pyScope) {
	function := w.field(n, "function")
	written := w.qualified(function, 0)
	member := written
	if w.kind(function) == "attribute" {
		member = w.identifier(w.field(function, "attribute"))
	}
	if written != "" {
		w.calls = append(w.calls, pyCall{s, strings.Split(written, "."), n.StartByte(), w.location(function)})
	}
	if member != "setattr" && member != "delattr" && written != "patch.object" && written != "mock.patch.object" {
		return
	}
	arguments := w.field(n, "arguments")
	if arguments == nil || arguments.NamedChildCount() == 0 {
		return
	}
	receiver := arguments.NamedChild(0)
	if target, ok := w.literal(receiver); ok {
		w.facts.patch(target[strings.LastIndexByte(target, '.')+1:])
		return
	}
	object := w.qualified(receiver, 0)
	if object == "self" || object == "cls" || arguments.NamedChildCount() < 2 {
		return
	}
	if name, ok := w.literal(arguments.NamedChild(1)); ok {
		w.facts.patch(name)
	} else if object != "" {
		w.patching = append(w.patching, pyCall{scope: s, chain: strings.Split(object, "."), start: math.MaxUint32})
	}
}

// literal returns the text of a plain string.
func (w *pyWalk) literal(n *ts.Node) (string, bool) {
	if w.kind(n) != "string" || n.NamedChildCount() != 3 {
		return "", false
	}
	content := n.NamedChild(1)
	if w.kind(content) != "string_content" {
		return "", false
	}
	return content.Text(w.source), true
}
