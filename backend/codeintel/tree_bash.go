//go:build gotreesitter_no_copyleft

package codeintel

import (
	"math"
	"regexp"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

var (
	// shCode matches handler text that may change which function a name means.
	shCode = regexp.MustCompile(`\b(eval|source|unset|alias|function)\b|\(\s*\)|(^|[\s;'"])\.\s`)
	// shScriptDir matches a path rooted at the script's own directory.
	shScriptDir = regexp.MustCompile(`^(?:\$\(dirname (\$0|\$BASH_SOURCE|\$\{BASH_SOURCE(?:\[0\])?\})\)|\$\{(BASH_SOURCE)(?:\[0\])?%/\*\})/(.+)$`)
	shUnquote   = strings.NewReplacer("\\\r\n", "", "\\\n", "", `\`, "", `"`, "", `'`, "")
	// shSplice matches a line continuation that may rewrite a command word.
	shSplice = regexp.MustCompile(`[^ \t\r\n;&|(\\]\\\r?\n`)
)

type shFrame struct {
	node    *ts.Node
	body    int64 // Start of the outermost enclosing function; -1 outside one.
	certain bool  // Runs exactly once, in this shell, when the file runs.
	sub     bool  // Inside a substitution, which cannot move this shell.
	stmt    int64 // Start of the enclosing redirected statement.
	heredoc bool  // In a heredoc, which runs before its statement.
}

// shAnalyze records on each call where it runs and appends the hidden
// reference that carries the file's facts to the snapshot.
func (t treeSource) shAnalyze(root *ts.Node, refs []Reference) []Reference {
	m := &shModule{opaque: root.HasError() || shSplice.Match(t.source), returns: -1, cdAt: math.MaxUint32}
	uses := make(map[Location]*shUse)
	stack := []shFrame{{node: root, body: -1}}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := f.node
		inner := shFrame{body: f.body, sub: f.sub, stmt: f.stmt, heredoc: f.heredoc}
		switch n.Type(t.lang) {
		case "program":
			inner.certain = true
		case "redirected_statement":
			inner.certain = f.certain
			inner.stmt = int64(n.StartByte())
		case "heredoc_redirect":
			inner.heredoc = true
			t.shHeredoc(m, n, f)
		case "command_substitution", "process_substitution":
			inner.sub = true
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
	pos := n.StartByte()
	if f.heredoc {
		pos = uint32(f.stmt)
	}
	uses[t.location(id)] = &shUse{pos: pos, body: f.body}
	word := id.Text(t.source)
	name := strings.TrimSpace(shUnquote.Replace(word))
	// ANSI-C and translated strings can spell any builtin.
	m.opaque = m.opaque || strings.Contains(word, `$'`) || strings.HasPrefix(word, `$"`)
	if f.body < 0 {
		m.commands = append(m.commands, shRun{name: name, pos: pos, dynamic: t.identifier(id) == ""})
	}
	switch name {
	case "eval", "alias":
		m.opaque = true
	case "cd", "pushd", "popd":
		m.move(f, n.StartByte())
	case "return":
		m.leave(f, n.StartByte())
	case "unset":
		t.shUnset(m, args)
	case "trap", "mapfile", "readarray":
		for _, arg := range args {
			m.opaque = m.opaque || shCode.MatchString(arg.Text(t.source))
		}
	case "command", "builtin", "time", "coproc", "!":
		t.shWrapped(m, name, args, f, n.StartByte())
	case "source", ".":
		source := shSource{start: n.StartByte(), end: n.EndByte(), certain: f.certain, inBody: f.body >= 0}
		if len(args) > 0 {
			source.form, source.path = t.shSourcePath(args[0])
		}
		m.sources = append(m.sources, source)
	}
}

func (m *shModule) move(f shFrame, pos uint32) {
	m.moves = true
	if !f.sub {
		m.shifts = true
		if f.body < 0 {
			m.cdAt = min(m.cdAt, pos)
		}
	}
}

func (m *shModule) leave(f shFrame, pos uint32) {
	if f.body < 0 && (m.returns < 0 || int64(pos) < m.returns) {
		m.returns = int64(pos)
	}
}

// shWrapped reads the command that `command`, `time` and the like run. The
// parser does not structure it, so anything that needs its structure abstains.
func (t treeSource) shWrapped(m *shModule, wrapper string, args []*ts.Node, f shFrame, pos uint32) {
	for at, arg := range args {
		text, ok := t.shLiteral(arg)
		switch {
		case !ok:
			m.opaque = true
		case strings.HasPrefix(text, "-"):
			if wrapper == "command" && strings.ContainsAny(text, "vV") {
				return // Only queries the name.
			}
			continue
		case text == "command" || text == "builtin" || text == "time" || text == "coproc" || text == "!":
			wrapper = text
			continue
		case strings.Contains(text, "="):
			continue
		}
		switch text {
		case "eval", "alias", "unset", "source", ".", "enable":
			m.opaque = true
		case "cd", "pushd", "popd":
			m.move(f, pos)
		case "return":
			m.leave(f, pos)
		case "trap", "mapfile", "readarray":
			for _, rest := range args[at+1:] {
				m.opaque = m.opaque || shCode.MatchString(rest.Text(t.source))
			}
		}
		return
	}
}

// shHeredoc counts an expanding heredoc that runs commands as one that may call
// any function: the parser does not report all of them.
func (t treeSource) shHeredoc(m *shModule, n *ts.Node, f shFrame) {
	if f.body >= 0 {
		return
	}
	for i := range n.NamedChildCount() {
		child := n.NamedChild(i)
		if child.Type(t.lang) == "heredoc_start" && strings.ContainsAny(child.Text(t.source), `\'"`) {
			return
		}
	}
	if text := n.Text(t.source); strings.Contains(text, "`") || strings.Contains(text, "$(") {
		m.commands = append(m.commands, shRun{pos: uint32(f.stmt), dynamic: true})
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
