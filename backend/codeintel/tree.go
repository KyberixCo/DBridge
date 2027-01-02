//go:build gotreesitter_no_copyleft

package codeintel

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/bash"
	"github.com/odvcencio/gotreesitter/grammars/java"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
	"github.com/odvcencio/gotreesitter/grammars/powershell"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/sql"
	"github.com/odvcencio/gotreesitter/grammars/tsx"
	"github.com/odvcencio/gotreesitter/grammars/typescript"
)

func treeParserFor(extension string) extract {
	var dialect treeDialect
	switch extension {
	case ".java":
		dialect = treeDialect{"java", java.Language}
	case ".js", ".mjs", ".cjs", ".jsx":
		dialect = treeDialect{"javascript", javascript.Language}
	case ".ts", ".mts", ".cts":
		dialect = treeDialect{"typescript", typescript.Language}
	case ".tsx":
		dialect = treeDialect{"typescript", tsx.Language}
	case ".sh", ".bash":
		dialect = treeDialect{"bash", bash.Language}
	case ".ps1", ".psm1":
		dialect = treeDialect{"powershell", powershell.Language}
	case ".py", ".pyi":
		dialect = treeDialect{"python", python.Language}
	case ".sql":
		return extractSQL
	case ".plsql", ".pls", ".pks", ".pkb", ".prc", ".fnc", ".trg":
		return extractOracle
	default:
		return nil
	}
	return func(path string, source []byte) ([]Symbol, []Reference, error) {
		return extractTree(path, source, dialect)
	}
}

var treeSQL = treeDialect{"sql", sql.Language}

type treeDialect struct {
	name     string
	language func() *ts.Language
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
	resolver := t.scopeResolver(tree.RootNode(), dialect.name)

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
				id := t.declarationName(n, dialect.name)
				if name := t.qualified(id, 0); name != "" {
					symbol := Symbol{Location: t.location(id), Name: name, Kind: kind, Language: dialect.name,
						EndLine: int(n.EndPoint().Row) + 1}
					head := n
					for up := len(stack) - 2; up >= 0 && declarationWrapper(stack[up].node.Type(t.lang)); up-- {
						head = stack[up].node
					}
					symbol.StartLine = int(head.StartPoint().Row) + 1
					if resolver != nil {
						resolver.declaration(n, &symbol)
					}
					symbols = append(symbols, symbol)
					if routine {
						f.caller = name
					}
				}
			}
			if id, target := t.call(n, dialect.name); target != "" {
				ref := Reference{Location: t.location(id), Name: target, Kind: "call", Caller: f.caller}
				if resolver != nil {
					resolver.call(n, &ref)
				}
				refs = append(refs, ref)
			}
			if dialect.name == "sql" && n.Type(t.lang) == "from_clause" {
				id := n.NamedChild(0)
				if target := t.qualified(id, 0); target != "" {
					refs = append(refs, Reference{Location: t.location(id), Name: target, Kind: "relation", Caller: f.caller})
				}
			}
			if resolver != nil {
				resolver.observe(n, &refs)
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
	if resolver != nil {
		resolver.finish(refs)
	}
	if dialect.name == "python" && strings.HasSuffix(t.path, ".py") && !tree.RootNode().HasError() {
		refs = t.pyAnalyze(tree.RootNode(), refs)
	}
	if dialect.name == "bash" {
		refs = t.shAnalyze(tree.RootNode(), refs)
	}
	if dialect.name == "powershell" {
		refs = t.psAnalyze(tree.RootNode(), refs)
	}
	if tree.RootNode().HasError() {
		refs = append(refs, Reference{Kind: partialKind, hidden: true})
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
	case "word", "function_name", "command_name":
		name := n.Text(t.source)
		if strings.IndexFunc(name, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-./", r)
		}) == -1 {
			return name
		}
	}
	return ""
}

func (t treeSource) location(n *ts.Node) Location {
	p := n.StartPoint()
	return Location{Path: t.path, Line: int(p.Row) + 1, Column: int(p.Column) + 1}
}

func (t treeSource) declarationName(n *ts.Node, dialect string) *ts.Node {
	if id := t.field(n, "name"); id != nil {
		return id
	}
	switch dialect {
	case "bash", "powershell", "sql":
		return n.NamedChild(0)
	}
	return nil
}

func (t treeSource) declaration(n *ts.Node, dialect string) (kind string, routine bool) {
	nodeType := n.Type(t.lang)
	switch nodeType {
	case "class_declaration", "class_definition":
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
	case "type_alias_declaration":
		return "type", false
	case "create_table_statement":
		return "table", false
	case "create_view_statement":
		return "view", true
	case "generator_function_declaration", "function_declaration", "function_statement", "function_definition":
		return "function", true
	case "variable_declarator":
		if dialect == "javascript" || dialect == "typescript" {
			value := t.field(n, "value")
			if dialect == "javascript" {
				value = t.jsUngroupExpression(value)
			}
			switch t.kind(value) {
			case "arrow_function", "function_expression", "generator_function":
				return "function", true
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
	case (dialect == "javascript" || dialect == "typescript") && n.Type(t.lang) == "new_expression":
		id := t.field(n, "constructor")
		return id, t.qualified(id, 0)
	case dialect == "java" && n.Type(t.lang) == "object_creation_expression":
		id := t.javaCreationType(n)
		return id, t.identifier(id)
	case (dialect == "javascript" || dialect == "typescript") && n.Type(t.lang) == "call_expression",
		dialect == "python" && n.Type(t.lang) == "call":
		id := t.field(n, "function")
		return id, t.qualified(id, 0)
	case (dialect == "bash" || dialect == "powershell") && n.Type(t.lang) == "command":
		id := t.field(n, "name")
		if id == nil {
			id = n.NamedChild(0)
		}
		if id != nil && id.Type(t.lang) == "command_name" {
			return id, t.identifier(id)
		}
	case dialect == "sql" && n.Type(t.lang) == "function_call":
		id := n.NamedChild(0)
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
	case "attribute":
		member = t.field(n, "attribute")
	case "dotted_name":
		parts := make([]string, 0, 3)
		for i := 0; i < n.ChildCount(); i++ {
			child := n.Child(i)
			if child == nil || !child.IsNamed() {
				continue
			}
			name := t.qualified(child, depth+1)
			if name == "" || len(parts) >= 16 {
				return ""
			}
			parts = append(parts, name)
		}
		return strings.Join(parts, ".")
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

// declarationWrapper names nodes that hold the start of the declaration inside.
func declarationWrapper(kind string) bool {
	switch kind {
	case "decorated_definition", "export_statement", "lexical_declaration", "variable_declaration":
		return true
	}
	return false
}
