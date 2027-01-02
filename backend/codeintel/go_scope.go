package codeintel

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

type goUseKind uint8

const (
	goFuncUse goUseKind = iota
	goMethodUse
	goTypeUse
)

// goUse is what one occurrence names, as far as its own file can tell. The
// destination is looked up in each snapshot.
type goUse struct {
	file      *goFile
	from      string // Path of the occurrence.
	kind      goUseKind
	qualifier string   // Import name; empty for the caller's own package.
	receiver  *goNamed // Binding whose type receives a method call.
	fields    string   // Dotted field names between the receiver and the method.
	name      string
}

// goNamed is a type written as a package-level name. A nil value is a binding
// whose static type is unknown or unsupported.
// With result set, name is instead a function, or a method of via's type, whose
// result, counted from 1, gives the type.
type goNamed struct {
	qualifier, name string
	result          int
	via             *goNamed
	depth           int // Method results behind this binding.
}

// goResultDepth bounds the method results one binding may depend on, which keeps
// a long chain of reassignments linear.
const goResultDepth = 4

// goPredeclared names never produce type occurrences.
var goPredeclared = map[string]bool{
	"any": true, "bool": true, "byte": true, "comparable": true, "complex64": true,
	"complex128": true, "error": true, "float32": true, "float64": true, "int": true,
	"int8": true, "int16": true, "int32": true, "int64": true, "rune": true,
	"string": true, "uint": true, "uint8": true, "uint16": true, "uint32": true,
	"uint64": true, "uintptr": true,
}

// goScopes follows the lexical bindings of one file.
type goScopes struct {
	file    *goFile
	scopes  []map[string]bool     // Names declared by each open scope.
	bound   map[string][]*goNamed // Bindings of a name, innermost last.
	calls   map[*ast.CallExpr]*goUse
	returns map[*ast.FuncType][]*goNamed // Result types of each signature.
	caller  string
	structs map[*ast.TypeSpec]map[string]*goNamed // Named field types.
	typeAt  func(ast.Expr, string, *goUse)
}

func (w *goScopes) push() { w.scopes = append(w.scopes, map[string]bool{}) }

func (w *goScopes) pop() {
	for name := range w.scopes[len(w.scopes)-1] {
		w.bound[name] = w.bound[name][:len(w.bound[name])-1]
	}
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *goScopes) declare(id ast.Expr, named *goNamed) {
	// Package-level names are not scope bindings.
	name, ok := id.(*ast.Ident)
	if !ok || name.Name == "_" || len(w.scopes) == 0 {
		return
	}
	if top := w.scopes[len(w.scopes)-1]; top[name.Name] {
		w.bound[name.Name][len(w.bound[name.Name])-1] = named
	} else {
		top[name.Name] = true
		w.bound[name.Name] = append(w.bound[name.Name], named)
	}
}

// lookup is constant time, so deep nesting cannot make a walk quadratic.
func (w *goScopes) lookup(name string) (*goNamed, bool) {
	if stack := w.bound[name]; len(stack) > 0 {
		return stack[len(stack)-1], true
	}
	return nil, false
}

// named returns the package-level type written by x or *x, or nil.
func (w *goScopes) named(x ast.Expr) *goNamed {
	x = ast.Unparen(x)
	if star, ok := x.(*ast.StarExpr); ok {
		x = ast.Unparen(star.X)
	}
	switch expr := goUnindexed(x).(type) {
	case *ast.Ident:
		if _, bound := w.lookup(expr.Name); !bound && !goPredeclared[expr.Name] && !w.file.dot {
			return &goNamed{name: expr.Name}
		}
	case *ast.SelectorExpr:
		if q, ok := expr.X.(*ast.Ident); ok {
			if _, bound := w.lookup(q.Name); !bound {
				return &goNamed{qualifier: q.Name, name: expr.Sel.Name}
			}
		}
	}
	return nil
}

// literal returns the type of T{} or &T{}, the only values that name one.
func (w *goScopes) literal(x ast.Expr) *goNamed {
	x = ast.Unparen(x)
	if address, ok := x.(*ast.UnaryExpr); ok && address.Op == token.AND {
		x = ast.Unparen(address.X)
	}
	if literal, ok := x.(*ast.CompositeLit); ok && literal.Type != nil {
		if _, pointer := literal.Type.(*ast.StarExpr); !pointer {
			return w.named(literal.Type)
		}
	}
	return nil
}

func goUnindexed(x ast.Expr) ast.Expr {
	for {
		switch expr := ast.Unparen(x).(type) {
		case *ast.IndexExpr:
			x = expr.X
		case *ast.IndexListExpr:
			x = expr.X
		default:
			return expr
		}
	}
}

// typ records the named type uses of a type expression.
func (w *goScopes) typ(x ast.Expr) {
	switch expr := x.(type) {
	case *ast.Ident:
		if !goPredeclared[expr.Name] && expr.Name != "_" {
			w.typeUse(expr, "", expr.Name)
		}
	case *ast.SelectorExpr:
		if q, ok := expr.X.(*ast.Ident); ok {
			w.typeUse(expr, q.Name, expr.Sel.Name)
		}
	case *ast.StarExpr:
		w.typ(expr.X)
	case *ast.ParenExpr:
		w.typ(expr.X)
	case *ast.ArrayType:
		w.walk(expr.Len)
		w.typ(expr.Elt)
	case *ast.Ellipsis:
		w.typ(expr.Elt)
	case *ast.MapType:
		w.typ(expr.Key)
		w.typ(expr.Value)
	case *ast.ChanType:
		w.typ(expr.Value)
	case *ast.FuncType:
		w.fields(expr.TypeParams)
		w.fields(expr.Params)
		w.fields(expr.Results)
	case *ast.StructType:
		w.fields(expr.Fields)
	case *ast.InterfaceType:
		w.fields(expr.Methods)
	case *ast.IndexExpr:
		w.typ(expr.X)
		w.typ(expr.Index)
	case *ast.IndexListExpr:
		w.typ(expr.X)
		for _, index := range expr.Indices {
			w.typ(index)
		}
	case *ast.BinaryExpr: // Constraint unions.
		w.typ(expr.X)
		w.typ(expr.Y)
	case *ast.UnaryExpr:
		w.typ(expr.X)
	}
}

func (w *goScopes) typeUse(at ast.Expr, qualifier, name string) {
	written, root := name, name
	if qualifier != "" {
		written, root = qualifier+"."+name, qualifier
	}
	var use *goUse
	if _, bound := w.lookup(root); !bound && (qualifier != "" || !w.file.dot) {
		use = &goUse{file: w.file, kind: goTypeUse, qualifier: qualifier, name: name}
	}
	w.typeAt(at, written, use)
}

func (w *goScopes) fields(list *ast.FieldList) {
	if list != nil {
		for _, field := range list.List {
			w.typ(field.Type)
		}
	}
}

// receiverBase returns the type name and type parameters of a receiver.
func receiverBase(receiver *ast.FieldList) (string, []ast.Expr) {
	if receiver == nil || len(receiver.List) != 1 {
		return "", nil
	}
	x := ast.Unparen(receiver.List[0].Type)
	if star, ok := x.(*ast.StarExpr); ok {
		x = ast.Unparen(star.X)
	}
	var parameters []ast.Expr
	switch expr := x.(type) {
	case *ast.IndexExpr:
		x, parameters = expr.X, []ast.Expr{expr.Index}
	case *ast.IndexListExpr:
		x, parameters = expr.X, expr.Indices
	}
	if id, ok := x.(*ast.Ident); ok {
		return id.Name, parameters
	}
	return "", parameters
}

// function opens the scope shared by type parameters, receiver, parameters,
// results and the outermost statements of the body.
func (w *goScopes) function(receiver *ast.FieldList, signature *ast.FuncType, body *ast.BlockStmt) {
	w.push()
	defer w.pop()
	_, parameters := receiverBase(receiver)
	for _, parameter := range parameters {
		w.declare(parameter, nil)
	}
	if signature.TypeParams != nil {
		for _, field := range signature.TypeParams.List {
			for _, id := range field.Names {
				w.declare(id, nil)
			}
		}
	}
	if receiver != nil {
		for _, field := range receiver.List {
			x := ast.Unparen(field.Type)
			if star, ok := x.(*ast.StarExpr); ok {
				x = star.X
			}
			w.typ(goUnindexed(x))
		}
	}
	if w.returns == nil {
		w.returns = make(map[*ast.FuncType][]*goNamed)
	}
	w.returns[signature] = w.results(signature)
	w.fields(signature.TypeParams)
	w.fields(signature.Params)
	w.fields(signature.Results)
	// Resolve every parameter type before any parameter name is bound.
	type binding struct {
		id    *ast.Ident
		named *goNamed
	}
	var bindings []binding
	for _, list := range []*ast.FieldList{receiver, signature.Params, signature.Results} {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			named := w.named(field.Type)
			for _, id := range field.Names {
				bindings = append(bindings, binding{id, named})
			}
		}
	}
	for _, b := range bindings {
		w.declare(b.id, b.named)
	}
	if body != nil {
		w.statements(body.List)
	}
}

func (w *goScopes) statements(list []ast.Stmt) {
	for _, statement := range list {
		w.walk(statement)
	}
}

func (w *goScopes) general(d *ast.GenDecl) {
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.ValueSpec:
			w.typ(s.Type)
			for _, value := range s.Values {
				w.walk(value)
			}
			var named *goNamed
			if d.Tok == token.VAR && s.Type != nil {
				named = w.named(s.Type)
			}
			for _, id := range s.Names {
				w.declare(id, named)
			}
		case *ast.TypeSpec:
			w.declare(s.Name, nil) // A local type is in scope inside itself.
			w.push()
			if s.TypeParams != nil {
				for _, field := range s.TypeParams.List {
					for _, id := range field.Names {
						w.declare(id, nil)
					}
				}
			}
			w.fields(s.TypeParams)
			w.typ(s.Type)
			if body, ok := s.Type.(*ast.StructType); ok && len(w.scopes) == 1 {
				w.structFields(s, body) // While type parameters are bound.
			}
			w.pop()
		}
	}
}

// structFields records the fields of a package-level struct whose type is a
// package-level name. Embedded fields are not recorded.
func (w *goScopes) structFields(spec *ast.TypeSpec, body *ast.StructType) {
	fields := make(map[string]*goNamed)
	for _, field := range body.Fields.List {
		if named := w.named(field.Type); named != nil {
			for _, id := range field.Names {
				fields[id.Name] = named
			}
		}
	}
	if len(fields) > 0 {
		if w.structs == nil {
			w.structs = make(map[*ast.TypeSpec]map[string]*goNamed)
		}
		w.structs[spec] = fields
	}
}

// result names the n-th result of a call to a package-level function, or to a
// method of a local variable with a known type.
func (w *goScopes) result(x ast.Expr, n int) *goNamed {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || w.file.dot {
		return nil
	}
	switch fun := goUnindexed(call.Fun).(type) {
	case *ast.Ident:
		if _, bound := w.lookup(fun.Name); !bound {
			return &goNamed{name: fun.Name, result: n}
		}
	case *ast.SelectorExpr:
		if q, ok := fun.X.(*ast.Ident); ok {
			receiver, bound := w.lookup(q.Name)
			if !bound {
				return &goNamed{qualifier: q.Name, name: fun.Sel.Name, result: n}
			}
			if receiver != nil && receiver.depth < goResultDepth {
				return &goNamed{name: fun.Sel.Name, result: n, via: receiver, depth: receiver.depth + 1}
			}
		}
	}
	return nil
}

// results lists the package-level types a signature returns, one per value.
// Call it while the type parameters are bound, so that they name nothing.
func (w *goScopes) results(signature *ast.FuncType) (out []*goNamed) {
	if signature.Results == nil {
		return nil
	}
	for _, field := range signature.Results.List {
		named := w.named(field.Type)
		for range max(len(field.Names), 1) {
			out = append(out, named)
		}
	}
	return out
}

// define handles :=, which keeps the earlier binding of a name in this scope.
func (w *goScopes) define(s *ast.AssignStmt) {
	named := make([]*goNamed, len(s.Lhs))
	if len(s.Lhs) == len(s.Rhs) {
		for i, value := range s.Rhs {
			named[i] = w.literal(value)
			if named[i] == nil && len(s.Lhs) == 1 {
				named[i] = w.result(value, 1)
			}
		}
	} else if len(s.Rhs) == 1 {
		// Read the call once: doing it per name is quadratic.
		if first := w.result(s.Rhs[0], 1); first != nil {
			for i := range s.Lhs {
				each := *first
				each.result = i + 1
				named[i] = &each
			}
		}
	}
	for i, x := range s.Lhs {
		if id, ok := x.(*ast.Ident); ok && len(w.scopes) > 0 {
			if !w.scopes[len(w.scopes)-1][id.Name] {
				w.declare(id, named[i])
			}
		}
	}
}

func (w *goScopes) call(call *ast.CallExpr) {
	var use *goUse
	switch fun := goUnindexed(call.Fun).(type) {
	case *ast.Ident:
		if _, bound := w.lookup(fun.Name); !bound && !w.file.dot {
			use = &goUse{file: w.file, kind: goFuncUse, name: fun.Name}
		}
	case *ast.SelectorExpr:
		if q, ok := fun.X.(*ast.Ident); ok {
			if named, bound := w.lookup(q.Name); !bound {
				use = &goUse{file: w.file, kind: goFuncUse, qualifier: q.Name, name: fun.Sel.Name}
			} else if named != nil {
				use = &goUse{file: w.file, kind: goMethodUse, receiver: named, name: fun.Sel.Name}
			}
		} else if root, fields := goFieldChain(fun.X); root != "" {
			if named, _ := w.lookup(root); named != nil {
				use = &goUse{file: w.file, kind: goMethodUse, receiver: named, fields: fields, name: fun.Sel.Name}
			}
		}
	}
	if use != nil {
		w.calls[call] = use
	}
}

func (w *goScopes) walk(node ast.Node) {
	if node == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BlockStmt:
			w.push()
			w.statements(x.List)
			w.pop()
		case *ast.IfStmt:
			w.scoped(x.Init, x.Cond, x.Body, x.Else)
		case *ast.ForStmt:
			w.scoped(x.Init, x.Cond, x.Post, x.Body)
		case *ast.SwitchStmt:
			w.scoped(x.Init, x.Tag, x.Body)
		case *ast.CaseClause:
			w.push()
			for _, value := range x.List {
				w.walk(value)
			}
			w.statements(x.Body)
			w.pop()
		case *ast.CommClause:
			w.push()
			w.walk(x.Comm)
			w.statements(x.Body)
			w.pop()
		case *ast.TypeSwitchStmt:
			w.typeSwitch(x)
		case *ast.RangeStmt:
			w.push()
			w.walk(x.X)
			if x.Tok == token.DEFINE {
				w.declare(x.Key, nil)
				w.declare(x.Value, nil)
			} else {
				w.walk(x.Key)
				w.walk(x.Value)
			}
			w.walk(x.Body)
			w.pop()
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				return true
			}
			for _, value := range x.Rhs {
				w.walk(value)
			}
			w.define(x)
		case *ast.GenDecl:
			w.general(x)
		case *ast.FuncLit:
			w.function(nil, x.Type, x.Body)
		case *ast.CompositeLit:
			w.typ(x.Type)
			for _, element := range x.Elts {
				w.walk(element)
			}
		case *ast.TypeAssertExpr:
			w.walk(x.X)
			w.typ(x.Type)
		case *ast.CallExpr:
			w.call(x)
			if id, ok := x.Fun.(*ast.Ident); ok && (id.Name == "new" || id.Name == "make") && len(x.Args) > 0 {
				if _, bound := w.lookup(id.Name); !bound {
					w.typ(x.Args[0])
					for _, argument := range x.Args[1:] {
						w.walk(argument)
					}
					return false
				}
			}
			return true
		case *ast.SelectorExpr:
			w.walk(x.X)
		case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.StructType, *ast.InterfaceType, *ast.FuncType:
			w.typ(x.(ast.Expr))
		default:
			return true
		}
		return false
	})
}

// scoped walks the parts of a statement that share one implicit scope. Absent
// parts arrive as typed or untyped nils.
func (w *goScopes) scoped(parts ...ast.Node) {
	w.push()
	defer w.pop()
	for _, part := range parts {
		if block, ok := part.(*ast.BlockStmt); ok && block == nil {
			continue
		}
		w.walk(part)
	}
}

// typeSwitch declares the switched name, with no supported type, per clause.
func (w *goScopes) typeSwitch(s *ast.TypeSwitchStmt) {
	w.push()
	defer w.pop()
	w.walk(s.Init)
	var name ast.Expr
	if assign, ok := s.Assign.(*ast.AssignStmt); ok {
		for _, value := range assign.Rhs {
			w.walk(value)
		}
		if len(assign.Lhs) == 1 {
			name = assign.Lhs[0]
		}
	} else {
		w.walk(s.Assign)
	}
	for _, statement := range s.Body.List {
		clause, ok := statement.(*ast.CaseClause)
		if !ok {
			continue
		}
		w.push()
		for _, value := range clause.List {
			w.typ(value)
		}
		w.declare(name, nil)
		w.statements(clause.Body)
		w.pop()
	}
}

// goImports records import names; a name of "" defaults to the package clause.
func goImports(file *ast.File) (imports []goImport, dot bool) {
	for _, spec := range file.Imports {
		imported, err := strconv.Unquote(spec.Path.Value)
		if err != nil || strings.TrimSpace(imported) == "" {
			continue
		}
		name := ""
		if spec.Name != nil {
			name = spec.Name.Name
		}
		switch name {
		case ".":
			dot = true
		case "_":
		default:
			imports = append(imports, goImport{name: name, path: imported})
		}
	}
	return imports, dot
}

// goMaxFieldChain bounds the fields followed to reach a receiver.
const goMaxFieldChain = 8

// goFieldChain splits x.a.b into x and "a.b".
func goFieldChain(x ast.Expr) (root, fields string) {
	var names []string
	for len(names) < goMaxFieldChain {
		selector, ok := ast.Unparen(x).(*ast.SelectorExpr)
		if !ok {
			break
		}
		names = append(names, selector.Sel.Name)
		x = selector.X
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || len(names) == 0 {
		return "", ""
	}
	slices.Reverse(names)
	return id.Name, strings.Join(names, ".")
}
