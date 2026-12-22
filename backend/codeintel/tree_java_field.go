//go:build gotreesitter_no_copyleft

package codeintel

import ts "github.com/odvcencio/gotreesitter"

func (r *treeResolver) markJavaField(n *ts.Node, symbol *Symbol) {
	if r.kind(n) != "variable_declarator" {
		return
	}
	declaration := n.Parent()
	if r.kind(declaration) != "field_declaration" || r.kind(declaration.Parent()) != "class_body" {
		return
	}
	if owner := r.javaOwner(n); owner != nil {
		symbol.key = declarationKey{"java-field", r.javaClassScope(owner), symbol.Name}
		symbol.eligible = r.direct(r.direct(declaration, "modifiers"), "static") == nil
	}
}

func (r *treeResolver) javaFieldReference(n *ts.Node, refs *[]Reference) {
	if r.kind(r.field(n, "object")) != "this" {
		return
	}
	id := r.field(n, "field")
	name := r.identifier(id)
	if name == "" {
		return
	}
	ref := Reference{Location: r.location(id), Name: "this." + name, Kind: "field"}
	if !r.javaLocalMemberUncertain {
		if owner := r.javaOwner(n); owner != nil && r.javaInstanceContext(n, owner) {
			ref.key = declarationKey{"java-field", r.javaClassScope(owner), name}
		}
	}
	*refs = append(*refs, ref)
}

func (r *treeResolver) javaInstanceContext(n, owner *ts.Node) bool {
	for p := n.Parent(); p != nil && !sameSpan(p, owner); p = p.Parent() {
		switch r.kind(p) {
		case "static_initializer":
			return false
		case "method_declaration", "field_declaration":
			if r.direct(r.direct(p, "modifiers"), "static") != nil {
				return false
			}
		}
	}
	return true
}
