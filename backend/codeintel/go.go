package codeintel

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
)

func extractGo(name string, source []byte) ([]Symbol, []Reference, error) {
	set := token.NewFileSet()
	file, parseErr := parser.ParseFile(set, name, source, parser.SkipObjectResolution|parser.AllErrors|parser.ParseComments)
	if file == nil || file.Name == nil {
		return nil, nil, nil
	}

	at := func(pos token.Pos) Location {
		p := set.PositionFor(pos, false) // Ignore //line directives in untrusted source.
		return Location{Path: name, Line: p.Line, Column: p.Column}
	}
	facts := &goFile{dir: path.Dir(name), pkg: file.Name.Name, broken: parseErr != nil}
	facts.constraint = goConstraint(name, file)
	facts.imports, facts.dot = goImports(file)
	var symbols []Symbol
	refs := []Reference{{Location: Location{Path: name}, Kind: goPackageKind, goUse: &goUse{file: facts, from: name}}}
	addSymbol := func(id *ast.Ident, kind, receiver string, concrete bool) {
		if id.Name == "_" {
			return
		}
		symbol := Symbol{Location: at(id.Pos()), Name: id.Name, Kind: kind, Language: "go",
			goDecl: &goDecl{file: facts, concrete: concrete}}
		key := id.Name
		if kind == "method" {
			if receiver == "" {
				key = ""
			} else {
				key = receiver + "." + key
				symbol.goDecl.receiver = receiver
			}
		}
		if key != "" {
			symbol.key = declarationKey{"go", goScope(facts.dir, facts.pkg), key}
		}
		symbols = append(symbols, symbol)
	}
	walker := &goScopes{file: facts, bound: make(map[string][]*goNamed),
		calls: make(map[*ast.CallExpr]*goUse)}
	var types []Reference
	walker.typeAt = func(x ast.Expr, written string, use *goUse) {
		if use != nil {
			use.from = name
		}
		types = append(types, Reference{Location: at(x.Pos()), Name: written, Kind: "type", Caller: walker.caller, goUse: use})
	}
	scan := func(node ast.Node, caller string) {
		ast.Inspect(node, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if target := goCallName(call.Fun); target != "" {
					use := walker.calls[call]
					if use != nil {
						use.from = name
					}
					refs = append(refs, Reference{Location: at(call.Fun.Pos()), Name: target, Kind: "call", Caller: caller, goUse: use})
				}
			}
			return true
		})
	}

	for _, declaration := range file.Decls {
		switch d := declaration.(type) {
		case *ast.FuncDecl:
			kind, receiver := "function", ""
			if d.Recv != nil {
				kind = "method"
				receiver, _ = receiverBase(d.Recv)
			}
			addSymbol(d.Name, kind, receiver, false)
			walker.caller = d.Name.Name
			walker.function(d.Recv, d.Type, d.Body)
			if d.Body != nil {
				scan(d.Body, d.Name.Name)
			}
			if d.Recv == nil && d.Name.Name != "_" {
				symbols[len(symbols)-1].goDecl.results = walker.returns[d.Type]
			}
		case *ast.GenDecl:
			walker.caller = ""
			walker.general(d)
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					_, isInterface := ast.Unparen(s.Type).(*ast.InterfaceType)
					addSymbol(s.Name, "type", "", !s.Assign.IsValid() && !isInterface)
					if fields := walker.structs[s]; fields != nil && s.Name.Name != "_" {
						symbols[len(symbols)-1].goDecl.fields = fields
					}
					if target, ok := goUnindexed(s.Type).(*ast.Ident); ok && s.Assign.IsValid() && s.Name.Name != "_" {
						symbols[len(symbols)-1].goDecl.alias = target.Name
					}
				case *ast.ValueSpec:
					for _, id := range s.Names {
						addSymbol(id, d.Tok.String(), "", false)
					}
					for _, value := range s.Values {
						scan(value, "")
					}
				}
			}
		}
	}
	extents := goDeclarationExtents(set, file)
	for n := range symbols {
		if extent, ok := extents[[2]int{symbols[n].Line, symbols[n].Column}]; ok {
			symbols[n].StartLine = set.PositionFor(extent[0], false).Line
			symbols[n].EndLine = set.PositionFor(extent[1], false).Line
		}
	}
	return symbols, append(refs, types...), nil
}

// goDeclarationExtents maps each top-level declared name to the start and end
// of its declaration.
func goDeclarationExtents(set *token.FileSet, file *ast.File) map[[2]int][2]token.Pos {
	extents := make(map[[2]int][2]token.Pos)
	add := func(id *ast.Ident, node ast.Node) {
		p := set.PositionFor(id.Pos(), false)
		extents[[2]int{p.Line, p.Column}] = [2]token.Pos{node.Pos(), node.End()}
	}
	for _, declaration := range file.Decls {
		switch d := declaration.(type) {
		case *ast.FuncDecl:
			add(d.Name, d)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				// An ungrouped declaration starts at its keyword.
				node := ast.Node(spec)
				if !d.Lparen.IsValid() {
					node = d
				}
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(s.Name, node)
				case *ast.ValueSpec:
					for _, id := range s.Names {
						add(id, node)
					}
				}
			}
		}
	}
	return extents
}

func goCallName(x ast.Expr) string {
	switch expr := x.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		if owner := goCallName(expr.X); owner != "" {
			return owner + "." + expr.Sel.Name
		}
		return ""
	case *ast.IndexExpr:
		return goCallName(expr.X)
	case *ast.IndexListExpr:
		return goCallName(expr.X)
	case *ast.ParenExpr:
		return goCallName(expr.X)
	}
	return ""
}
