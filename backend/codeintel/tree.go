//go:build gotreesitter_no_copyleft

package codeintel

import (
	"errors"
	"fmt"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/java"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
)

func treeParserFor(extension string) extract {
	switch extension {
	case ".java":
		return extractJava
	case ".js", ".mjs", ".cjs", ".jsx":
		return extractJavaScript
	default:
		return nil
	}
}

type treeDialect struct {
	name     string
	language func() *ts.Language
}

func extractJava(path string, source []byte) ([]Symbol, []Reference, error) {
	return extractTree(path, source, treeDialect{"java", java.Language})
}

func extractJavaScript(path string, source []byte) ([]Symbol, []Reference, error) {
	return extractTree(path, source, treeDialect{"javascript", javascript.Language})
}

type treeSource struct {
	lang   *ts.Language
	source []byte
	path   string
}

func extractTree(path string, source []byte, dialect treeDialect) ([]Symbol, []Reference, error) {
	t := treeSource{lang: dialect.language(), source: source, path: path}
	p := ts.NewParser(t.lang)
	p.SetTimeoutMicros(1_000_000)
	p.SetMemoryBudgetBytes(32 << 20)
	tree, err := p.ParseStrict(source)
	if tree != nil {
		defer tree.Release()
	}
	if err != nil {
		var stopped *ts.ParseStoppedEarlyError
		if errors.As(err, &stopped) {
			switch stopped.Reason {
			case ts.ParseStopTimeout, ts.ParseStopMemoryBudget, ts.ParseStopNodeLimit, ts.ParseStopStackDepthLimit, ts.ParseStopIterationLimit:
				return nil, nil, errParserLimit
			}
		}
		return nil, nil, fmt.Errorf("%s parser: %w", dialect.name, err)
	}
	if tree == nil || tree.RootNode() == nil {
		return nil, nil, nil
	}
	var symbols []Symbol
	var refs []Reference

	type frame struct {
		node   *ts.Node
		caller string
		child  int
	}
	stack := []frame{{node: tree.RootNode(), child: -1}}
	for len(stack) > 0 {
		f := &stack[len(stack)-1]
		if f.child == -1 {
			n := f.node
			if n.IsMissing() || n.IsError() {
				stack = stack[:len(stack)-1]
				continue
			}
			kind, routine := t.declaration(n, dialect.name)
			if kind != "" {
				id := t.field(n, "name")
				if name := t.identifier(id); name != "" {
					symbols = append(symbols, Symbol{Location: t.location(id), Name: name, Kind: kind, Language: dialect.name})
					if routine {
						f.caller = name
					}
				}
			}
			if id, target := t.call(n, dialect.name); target != "" {
				refs = append(refs, Reference{Location: t.location(id), Name: target, Kind: "call", Caller: f.caller})
			}
			f.child = 0
		}
		if f.child == f.node.ChildCount() {
			stack = stack[:len(stack)-1]
			continue
		}
		child := f.node.Child(f.child)
		f.child++
		if child != nil && child.IsNamed() {
			stack = append(stack, frame{node: child, caller: f.caller, child: -1})
		}
	}
	return symbols, refs, nil
}

func (t treeSource) field(n *ts.Node, name string) *ts.Node {
	return n.ChildByFieldName(name, t.lang)
}

func (t treeSource) identifier(n *ts.Node) string {
	if n == nil || n.IsMissing() || n.EndByte()-n.StartByte() > 256 {
		return ""
	}
	switch n.Type(t.lang) {
	case "identifier", "type_identifier", "property_identifier", "private_property_identifier", "this", "super":
		return n.Text(t.source)
	}
	return ""
}

func (t treeSource) location(n *ts.Node) Location {
	p := n.StartPoint()
	return Location{Path: t.path, Line: int(p.Row) + 1, Column: int(p.Column) + 1}
}

func (t treeSource) declaration(n *ts.Node, dialect string) (kind string, routine bool) {
	nodeType := n.Type(t.lang)
	switch nodeType {
	case "class_declaration":
		return "class", false
	case "method_declaration", "method_definition":
		return "method", true
	case "interface_declaration":
		return "interface", false
	case "enum_declaration":
		return "enum", false
	case "record_declaration":
		return "record", false
	case "constructor_declaration", "compact_constructor_declaration":
		return "constructor", true
	case "generator_function_declaration", "function_declaration":
		return "function", true
	case "variable_declarator":
		if dialect == "javascript" {
			if value := t.field(n, "value"); value != nil {
				switch value.Type(t.lang) {
				case "arrow_function", "function_expression", "generator_function":
					return "function", true
				}
			}
		}
		return "variable", false
	}
	return "", false
}

func (t treeSource) call(n *ts.Node, dialect string) (*ts.Node, string) {
	switch {
	case dialect == "java" && n.Type(t.lang) == "method_invocation":
		id := t.field(n, "name")
		name := t.identifier(id)
		if name == "" {
			return nil, ""
		}
		if object := t.field(n, "object"); object != nil {
			if qualifier := t.qualified(object, 0); qualifier != "" {
				return object, qualifier + "." + name
			}
			return nil, ""
		}
		return id, name
	case dialect == "javascript" && n.Type(t.lang) == "call_expression":
		id := t.field(n, "function")
		return id, t.qualified(id, 0)
	}
	return nil, ""
}

func (t treeSource) qualified(n *ts.Node, depth int) string {
	if n == nil || depth >= 16 {
		return ""
	}
	if name := t.identifier(n); name != "" {
		return name
	}
	var member *ts.Node
	switch n.Type(t.lang) {
	case "member_expression":
		member = t.field(n, "property")
	case "field_access":
		member = t.field(n, "field")
	default:
		return ""
	}
	object := t.qualified(t.field(n, "object"), depth+1)
	if property := t.identifier(member); object != "" && property != "" {
		return object + "." + property
	}
	return ""
}
