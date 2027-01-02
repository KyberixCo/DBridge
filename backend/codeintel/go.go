package codeintel

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func extractGo(name string, source []byte) ([]Symbol, []Reference, error) {
	set := token.NewFileSet()
	file, _ := parser.ParseFile(set, name, source, parser.SkipObjectResolution|parser.AllErrors)
	if file == nil {
		return nil, nil, nil
	}

	at := func(pos token.Pos) Location {
		p := set.PositionFor(pos, false) // Ignore //line directives in untrusted source.
		return Location{Path: name, Line: p.Line, Column: p.Column}
	}
	var symbols []Symbol
	var refs []Reference
	addSymbol := func(id *ast.Ident, kind string) {
		if id.Name != "_" {
			symbols = append(symbols, Symbol{Location: at(id.Pos()), Name: id.Name, Kind: kind, Language: "go"})
		}
	}
	scan := func(node ast.Node, caller string) {
		ast.Inspect(node, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if target := goCallName(call.Fun); target != "" {
					refs = append(refs, Reference{Location: at(call.Fun.Pos()), Name: target, Kind: "call", Caller: caller})
				}
			}
			return true
		})
	}

	for _, declaration := range file.Decls {
		switch d := declaration.(type) {
		case *ast.FuncDecl:
			kind := "function"
			if d.Recv != nil {
				kind = "method"
			}
			addSymbol(d.Name, kind)
			if d.Body != nil {
				scan(d.Body, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					addSymbol(s.Name, "type")
				case *ast.ValueSpec:
					for _, id := range s.Names {
						addSymbol(id, d.Tok.String())
					}
					for _, value := range s.Values {
						scan(value, "")
					}
				}
			}
		}
	}
	return symbols, refs, nil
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
