//go:build gotreesitter_no_copyleft

package codeintel

import (
	"regexp"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

var (
	// shCode matches handler text that may change which function a name means.
	shCode = regexp.MustCompile(`\b(eval|source|unset|alias|function)\b|\(\s*\)|(^|[\s;'"])\.\s`)
	// shScriptDir matches a path rooted at the script's own directory.
	shScriptDir = regexp.MustCompile(`^(?:\$\(dirname (\$0|\$BASH_SOURCE|\$\{BASH_SOURCE(?:\[0\])?\})\)|\$\{(BASH_SOURCE)(?:\[0\])?%/\*\})/(.+)$`)
	shUnquote   = strings.NewReplacer(`\`, "", `"`, "", `'`, "")
)

type shFrame struct {
	node    *ts.Node
	body    int64 // Start of the outermost enclosing function; -1 outside one.
	certain bool  // Runs exactly once, in this shell, when the file runs.
}

// shAnalyze records on each call where it runs and appends the hidden
// reference that carries the file's facts to the snapshot.
func (t treeSource) shAnalyze(root *ts.Node, refs []Reference) []Reference {
	m := &shModule{opaque: root.HasError(), returns: -1}
	uses := make(map[Location]*shUse)
	stack := []shFrame{{node: root, body: -1}}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := f.node
		inner := shFrame{body: f.body}
		switch n.Type(t.lang) {
		case "program":
			inner.certain = true
		case "redirected_statement":
			inner.certain = f.certain
		case "function_definition":
			t.shDefine(m, n, f.certain)
			if f.body < 0 {
				inner.body = int64(n.StartByte())
			}
		case "unset_command":
			var args []*ts.Node
			for i := range n.NamedChildCount() {
				args = append(args, n.NamedChild(i))
			}
			t.shUnset(m, args)
		case "command":
			t.shCommand(m, n, f, uses)
		}
		// Push in reverse so facts are recorded in source order.
		background := false
		for i := n.ChildCount() - 1; i >= 0; i-- {
			child := n.Child(i)
			if child == nil {
				continue
			}
			if !child.IsNamed() {
				background = background || child.Type(t.lang) == "&"
				continue
			}
			next := inner
			next.node, next.certain = child, inner.certain && !background
			background = false
			stack = append(stack, next)
		}
	}
	for i := range refs {
		if refs[i].Kind == "call" {
			refs[i].sh = uses[refs[i].Location]
		}
	}
	return append(refs, Reference{Location: Location{Path: t.path}, Kind: shModuleKind, shModule: m, hidden: true})
}

func (t treeSource) shDefine(m *shModule, n *ts.Node, certain bool) {
	id := t.declarationName(n, "bash")
	name := t.identifier(id)
	if name == "" {
		return
	}
	switch name {
	case "eval", "source", ".", "unset", "alias", "return", "trap", "cd":
		m.opaque = true // The statements read below no longer mean the builtin.
	}
	m.defs = append(m.defs, shDefinition{name: name, loc: t.location(id), start: n.StartByte(), end: n.EndByte(), certain: certain})
}

func (t treeSource) shCommand(m *shModule, n *ts.Node, f shFrame, uses map[Location]*shUse) {
	id := t.field(n, "name")
	var args []*ts.Node
	for i := range n.NamedChildCount() {
		child := n.NamedChild(i)
		switch {
		case child.Type(t.lang) == "command_name":
			id = child
		case id != nil:
			args = append(args, child)
		}
	}
	if id == nil {
		return
	}
	uses[t.location(id)] = &shUse{pos: n.StartByte(), body: f.body}
	name := shUnquote.Replace(id.Text(t.source))
	if f.body < 0 {
		m.commands = append(m.commands, shRun{name: name, pos: n.StartByte(), dynamic: t.identifier(id) == ""})
	}
	switch name {
	case "eval", "alias":
		m.opaque = true
	case "cd", "pushd", "popd":
		m.moves = true
	case "return":
		if f.body < 0 && (m.returns < 0 || int64(n.StartByte()) < m.returns) {
			m.returns = int64(n.StartByte())
		}
	case "unset":
		t.shUnset(m, args)
	case "trap", "mapfile", "readarray":
		for _, arg := range args {
			m.opaque = m.opaque || shCode.MatchString(arg.Text(t.source))
		}
	case "command", "builtin":
		for _, arg := range args {
			text, ok := t.shLiteral(arg)
			if ok && strings.HasPrefix(text, "-") {
				if strings.ContainsAny(text, "vV") {
					break // Only queries the name.
				}
				continue
			}
			switch text {
			case "eval", "alias", "source", ".", "unset", "command", "builtin", "trap":
				ok = false
			}
			m.opaque = m.opaque || !ok
			break
		}
	case "source", ".":
		source := shSource{start: n.StartByte(), end: n.EndByte(), certain: f.certain}
		if len(args) > 0 {
			source.form, source.path = t.shSourcePath(args[0])
		}
		m.sources = append(m.sources, source)
	}
}

// shUnset records names that `unset` may remove from the functions.
func (t treeSource) shUnset(m *shModule, args []*ts.Node) {
	variables, functions := false, false
	for _, arg := range args {
		text, ok := t.shLiteral(arg)
		if arg.Type(t.lang) == "variable_name" {
			text, ok = arg.Text(t.source), true
		}
		switch {
		case ok && strings.HasPrefix(text, "-"):
			variables = variables || strings.Contains(text, "v")
			functions = functions || strings.Contains(text, "f")
		case variables && !functions:
		case ok:
			m.unsets = append(m.unsets, text)
		case arg.Type(t.lang) != "subscript":
			m.opaque = true
		}
	}
}

// shLiteral returns the value of an argument that involves no expansion.
func (t treeSource) shLiteral(n *ts.Node) (string, bool) {
	text := n.Text(t.source)
	switch n.Type(t.lang) {
	case "word", "number":
		return text, !strings.ContainsAny(text, "\\$`*?[{~")
	case "raw_string":
		return strings.Trim(text, "'"), strings.HasPrefix(text, "'")
	case "string":
		for i := range n.NamedChildCount() {
			if n.NamedChild(i).Type(t.lang) != "string_content" {
				return "", false
			}
		}
		return strings.Trim(text, `"`), !strings.Contains(text, `\`)
	}
	return "", false
}

func (t treeSource) shSourcePath(n *ts.Node) (shForm, string) {
	if text, ok := t.shLiteral(n); ok {
		if strings.ContainsAny(text, "\\$`*?[{~") || strings.HasPrefix(text, "-") {
			return shDynamic, ""
		}
		return shRelative, text
	}
	text := n.Text(t.source)
	if len(text) > 1024 || strings.Contains(text, `'`) {
		return shDynamic, ""
	}
	match := shScriptDir.FindStringSubmatch(strings.ReplaceAll(text, `"`, ""))
	if match == nil || strings.ContainsAny(match[3], "\\$`*?[{~()") {
		return shDynamic, ""
	}
	if match[1] == "$0" {
		return shEntryDir, match[3]
	}
	return shFileDir, match[3]
}
