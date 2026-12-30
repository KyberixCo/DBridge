//go:build gotreesitter_no_copyleft

package codeintel

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

// Classes, method receivers and stated variable types.

type pyClassBody struct {
	scope *pyScope
	bases []pyCall
}

// pyWrite is an attribute set through self or cls.
type pyWrite struct {
	scope            *pyScope
	receiver, member string
	dynamic          bool
}

// definition binds a function or class and opens its scope.
func (w *pyWalk) definition(f, next pyFrame) {
	n, s := f.node, f.scope
	id := w.field(n, "name")
	name := w.identifier(id)
	isClass := w.kind(n) == "class_definition"
	b := pyBinding{kind: pyDefinition, ok: !f.conditional && !f.decorated, end: n.EndByte(), loc: w.location(id)}
	inner := pyFunctionScope
	if isClass {
		b.kind, inner = pyOther, pyClassScope
	}
	scope := pyChild(s, inner)
	switch {
	case isClass && s == w.module:
		scope.class = w.class(n, scope, name, b.loc)
		scope.class.opaque = scope.class.opaque || f.conditional || f.decorated
		b.kind, b.class = pyClassDef, scope.class
	case !isClass && s.class != nil && f.wrapper != "" && f.wrapper != "property":
		b.ok, b.wrapper = !f.conditional, f.wrapper
	}
	s.bind(name, b)
	// Parameters bind inside; defaults, bases and annotations are read outside.
	parameters := w.field(n, "parameters")
	if parameters != nil {
		w.parameters(parameters, scope, s, n.StartByte())
		if s.class != nil {
			w.receiver(parameters, scope, s.class, f)
		}
	}
	w.annotation(w.field(n, "return_type"), s, n.StartByte())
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
}

// wrapper names the sole decorator of a definition when it leaves the body's
// first parameter alone.
func (w *pyWalk) wrapper(n *ts.Node) string {
	name, decorators := "", 0
	for i := 0; i < n.NamedChildCount(); i++ {
		if d := n.NamedChild(i); w.kind(d) == "decorator" {
			decorators++
			name = w.identifier(d.NamedChild(0))
		}
	}
	if decorators == 1 && (name == "staticmethod" || name == "classmethod" || name == "property") {
		return name
	}
	return ""
}

// receiver marks the first parameter of a method. Attributes set through it
// belong to the class; calls reach the class only through plain self or cls.
func (w *pyWalk) receiver(parameters *ts.Node, scope *pyScope, class *pyClass, f pyFrame) {
	if f.wrapper == "staticmethod" || parameters.NamedChildCount() == 0 {
		return
	}
	p := parameters.NamedChild(0)
	if w.kind(p) == "typed_parameter" {
		p = p.NamedChild(0)
	}
	name := w.identifier(p)
	if b := scope.bindings[name]; b != nil {
		plain := name == "self" && (!f.decorated || f.wrapper == "property") || name == "cls" && f.wrapper == "classmethod"
		*b = pyBinding{kind: pyReceiver, ok: true, class: class, resolvable: plain}
	}
}

func (w *pyWalk) class(n *ts.Node, scope *pyScope, name string, loc Location) *pyClass {
	class := &pyClass{name: name, loc: loc}
	item := pyClassBody{scope: scope}
	if superclasses := w.field(n, "superclasses"); superclasses != nil {
		for i := 0; i < superclasses.NamedChildCount(); i++ {
			base := superclasses.NamedChild(i)
			if w.kind(base) == "comment" {
				continue
			}
			// Keywords, unpacking and computed bases may change the class.
			if written := w.qualified(base, 0); written != "" {
				item.bases = append(item.bases, pyCall{scope: w.module, chain: strings.Split(written, "."), start: n.StartByte()})
			} else {
				class.opaque = true
			}
		}
	}
	w.classes = append(w.classes, item)
	return class
}

// annotation records a plain or dotted type name as a type use.
func (w *pyWalk) annotation(n *ts.Node, s *pyScope, start uint32) *pyCall {
	if w.kind(n) == "type" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	written := ""
	switch w.kind(n) {
	case "identifier", "attribute":
		written = w.qualified(n, 0)
	case "member_type":
		written = strings.Join(strings.Fields(n.Text(w.source)), "")
		if strings.ContainsAny(written, "[]()|\"'#\\") {
			return nil
		}
	}
	if written == "" {
		return nil
	}
	call := pyCall{scope: s, chain: strings.Split(written, "."), start: start, at: w.location(n)}
	w.types = append(w.types, call)
	return &call
}

// assignment binds a variable whose class the statement states, as `x: C` or
// `x = C()`, and any other target as unknown.
func (w *pyWalk) assignment(n *ts.Node, f pyFrame) {
	s := f.scope
	left, right := w.field(n, "left"), w.field(n, "right")
	annotation := w.field(n, "type")
	written := w.annotation(annotation, s, n.StartByte())
	constructed := false
	if annotation == nil && w.kind(right) == "call" {
		if function := w.qualified(w.field(right, "function"), 0); function != "" {
			written = &pyCall{scope: s, chain: strings.Split(function, "."), start: n.StartByte()}
			constructed = true
		}
	}
	b := pyBinding{kind: pyOther}
	if written != nil && w.kind(left) == "identifier" {
		b = pyBinding{kind: pyTyped, ok: !f.conditional, end: n.EndByte(), typed: written, constructed: constructed}
	}
	w.targets(left, s, b)
}

// narrow records a name that a runtime test may give a more specific type.
func (w *pyWalk) narrow(n *ts.Node, s *pyScope) {
	if name := w.identifier(n); name != "" {
		w.narrowed = append(w.narrowed, pyName{s, name})
	}
}

// comparison narrows x in `type(x) is C` and `x.__class__ == C`.
func (w *pyWalk) comparison(n *ts.Node, s *pyScope) {
	for i := 0; i < n.NamedChildCount(); i++ {
		switch side := n.NamedChild(i); w.kind(side) {
		case "call":
			arguments := w.field(side, "arguments")
			if w.identifier(w.field(side, "function")) == "type" && arguments != nil && arguments.NamedChildCount() == 1 {
				w.narrow(arguments.NamedChild(0), s)
			}
		case "attribute":
			if w.identifier(w.field(side, "attribute")) == "__class__" {
				w.narrow(w.field(side, "object"), s)
			}
		}
	}
}

// lookup finds the binding a name of a scope refers to.
func (w *pyWalk) lookup(n pyName) *pyBinding {
	if n.scope.depth > 32 {
		w.facts.uncertain = true
		return nil
	}
	for s := n.scope; s != nil; s = s.parent {
		if s.kind == pyClassScope && s != n.scope {
			continue
		}
		if b := s.bindings[n.name]; b != nil {
			return b
		}
	}
	return nil
}

// finishClasses applies what later statements say about receivers and types,
// then indexes each class once.
func (w *pyWalk) finishClasses() {
	for _, n := range w.nonlocals {
		if n.scope.parent != nil {
			if b := w.lookup(pyName{n.scope.parent, n.name}); b != nil {
				b.ok = false
			}
		}
	}
	for _, n := range w.narrowed {
		if b := w.lookup(n); b != nil {
			b.narrowed = true
		}
	}
	for _, write := range w.writes {
		b := w.lookup(pyName{write.scope, write.receiver})
		switch {
		case b == nil || b.kind != pyReceiver || !b.ok:
			// Which object is patched is unknown.
			if !write.dynamic {
				w.facts.patch(write.member)
			}
		case write.dynamic:
			b.class.dynamic = true
		default:
			b.class.patch(write.member)
		}
	}
	for _, item := range w.classes {
		w.finishClass(item)
	}
}

func (w *pyWalk) finishClass(item pyClassBody) {
	class := item.scope.class
	for name, b := range item.scope.bindings {
		switch name {
		case "__new__":
			class.constructs = true
		case "__getattr__", "__getattribute__":
			class.intercepts = true
		case "__init_subclass__":
			class.hooksSubclasses = true
		}
		rebound := b.wrapper != "" && (w.module.bindings[b.wrapper] != nil || item.scope.bindings[b.wrapper] != nil)
		if b.kind != pyDefinition || !b.ok || rebound {
			continue
		}
		if class.methods == nil {
			class.methods = make(map[string]Location)
		}
		class.methods[name] = b.loc
	}
	for _, base := range item.bases {
		if len(base.chain) == 1 && pyPlainBases[base.chain[0]] && w.module.bindings[base.chain[0]] == nil {
			continue
		}
		if use := w.use(base); use != nil && use.member == "" {
			class.bases = append(class.bases, *use)
		} else {
			class.opaque = true
		}
	}
}
