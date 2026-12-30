//go:build gotreesitter_no_copyleft

package codeintel

import (
	"path"
	"regexp"
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

var (
	// psOpaque matches text that may change which function a name means.
	psOpaque = regexp.MustCompile(`(?i)function:|alias:|invokescript|newscriptblock|scriptblock\]\s*::|\$executioncontext|sessionstate|\$\{?(\w+:)?psscriptroot\}?\s*=`)
	// psAliasAttribute matches the attribute that gives a function aliases.
	psAliasAttribute = regexp.MustCompile(`(?i)\[\s*alias\s*\(([^)]*)\)`)
	psModuleName     = regexp.MustCompile(`^[\w.-]+$`)
	// psStopParsing matches a --% that ends its line: the parser then reads the
	// next line as its argument.
	psStopParsing = regexp.MustCompile(`--%\s*[\r\n]`)
)

type psFrame struct {
	node     *ts.Node
	body     int64 // Start of the outermost enclosing body; -1 outside one.
	certain  bool  // Runs exactly once when the file runs.
	noTarget bool  // Calls here do not look up functions as scripts do.
}

// psArgument is one argument of a command.
type psArgument struct {
	param string // Lower-case parameter name without the dash.
	text  string
	kind  string
	start uint32
}

// psAnalyze records on each call where it runs and appends the hidden
// reference that carries the file's facts to the snapshot.
func (t treeSource) psAnalyze(root *ts.Node, refs []Reference) []Reference {
	m := &psModule{opaque: root.HasError() || psOpaque.Match(t.source) || psStopParsing.Match(t.source), returns: -1}
	for _, match := range psAliasAttribute.FindAllSubmatch(t.source, -1) {
		for _, name := range strings.Split(string(match[1]), ",") {
			m.globals = append(m.globals, strings.ToLower(strings.Trim(strings.TrimSpace(name), `"'`)))
		}
	}
	uses := make(map[Location]*psUse)
	local := make(map[uint32]bool) // Starts of blocks proven to run in this session.
	stack := []psFrame{{node: root, body: -1}}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := f.node
		inner := psFrame{body: f.body, noTarget: f.noTarget}
		enter := func() {
			if inner.body < 0 {
				inner.body = int64(n.StartByte())
			}
		}
		kind := n.Type(t.lang)
		switch kind {
		case "program":
			inner.certain = true
		case "statement_list", "script_block_body", "pipeline", "pipeline_chain":
			inner.certain = f.certain
		case "function_statement":
			workflow := n.ChildCount() > 0 && strings.EqualFold(n.Child(0).Text(t.source), "workflow")
			t.psDefine(m, n, f.certain && !workflow)
			inner.noTarget = inner.noTarget || workflow
			enter()
		case "class_statement":
			inner.noTarget = true
			enter()
		case "script_block_expression":
			// Any other block may be handed to a job, a remote or a new session.
			inner.noTarget = inner.noTarget || !local[n.StartByte()]
		case "trap_statement":
			inner.body = 0 // A handler may run from anywhere.
		case "flow_control_statement":
			if f.body < 0 && n.ChildCount() > 0 {
				switch strings.ToLower(n.Child(0).Text(t.source)) {
				case "return", "exit", "throw":
					if m.returns < 0 || int64(n.StartByte()) < m.returns {
						m.returns = int64(n.StartByte())
					}
				}
			}
		case "invokation_expression":
			if f.body < 0 {
				m.commands = append(m.commands, psRun{pos: n.StartByte(), dynamic: true})
			}
		case "command":
			t.psCommand(m, n, f, uses, local)
		}
		chains := 0
		if kind == "pipeline" {
			for i := range n.NamedChildCount() {
				if n.NamedChild(i).Type(t.lang) == "pipeline_chain" {
					chains++
				}
			}
		}
		// Push in reverse so facts are recorded in source order.
		for i := n.ChildCount() - 1; i >= 0; i-- {
			child := n.Child(i)
			if child == nil || !child.IsNamed() {
				continue
			}
			next := inner
			next.node = child
			next.certain = inner.certain && chains <= 1
			stack = append(stack, next)
		}
	}
	for i := range refs {
		if refs[i].Kind == "call" {
			refs[i].ps = uses[refs[i].Location]
		}
	}
	return append(refs, Reference{Location: Location{Path: t.path}, Kind: psModuleKind, psModule: m, hidden: true})
}

func (t treeSource) psDefine(m *psModule, n *ts.Node, certain bool) {
	id := t.declarationName(n, "powershell")
	if id == nil {
		return
	}
	name := t.identifier(id)
	if name == "" {
		// A scope qualifier can define the function anywhere.
		if _, scoped, ok := strings.Cut(id.Text(t.source), ":"); ok {
			m.globals = append(m.globals, strings.ToLower(scoped))
		}
		return
	}
	m.defs = append(m.defs, psDefinition{
		name: strings.ToLower(name), spelled: name, loc: t.location(id),
		start: n.StartByte(), end: n.EndByte(), certain: certain,
	})
}

func (t treeSource) psCommand(m *psModule, n *ts.Node, f psFrame, uses map[Location]*psUse, local map[uint32]bool) {
	var operator string
	var id, elements *ts.Node
	for i := range n.NamedChildCount() {
		child := n.NamedChild(i)
		switch child.Type(t.lang) {
		case "command_invokation_operator":
			operator = child.Text(t.source)
		case "command_name", "command_name_expr":
			id = child
		case "command_elements":
			elements = child
		}
	}
	if id == nil {
		m.opaque = true
		return
	}
	word := id.Text(t.source)
	// A name that spans lines means the parser joined two statements.
	m.opaque = m.opaque || strings.ContainsAny(word, "\r\n")
	name := strings.ToLower(strings.Trim(strings.ReplaceAll(word, "`", ""), `"'`))
	block := strings.HasPrefix(word, "{")
	script := strings.HasSuffix(name, ".ps1")
	if at := strings.LastIndexByte(name, '\\'); at >= 0 && !script {
		name = name[at+1:] // A module-qualified name.
	}
	args := t.psArguments(elements)
	if expr := t.psUnwrap(id); operator != "" && expr.Type(t.lang) == "script_block_expression" {
		local[expr.StartByte()] = true
	}
	for _, start := range psLocalBlocks(name, args) {
		local[start] = true
	}
	if id.Type(t.lang) == "command_name" {
		uses[t.location(id)] = &psUse{pos: n.StartByte(), body: f.body, noTarget: f.noTarget}
	}
	if f.body < 0 && operator != "." && !block {
		dynamic := script || operator == "&" && strings.ContainsAny(word, "$(")
		switch name {
		case "%", "?", "foreach", "foreach-object", "where", "where-object", "invoke-command", "icm", "start-job":
			dynamic = dynamic || slices.ContainsFunc(args, func(a psArgument) bool { return a.kind == "variable" })
		}
		m.commands = append(m.commands, psRun{name: name, pos: n.StartByte(), dynamic: dynamic})
	}
	certain := f.certain && f.body < 0
	if operator == "." && !block {
		source := psSource{start: n.StartByte(), end: n.EndByte(), certain: certain, loads: true}
		source.form, source.path = psPath(word, ".ps1")
		m.sources = append(m.sources, source)
	}
	switch name {
	case "invoke-expression", "iex", "import-alias", "ipal", "new-module", "nmo", "remove-module", "rmo":
		m.opaque = true
	case "cd", "cd..", "chdir", "sl", "set-location", "pushd", "push-location", "popd", "pop-location":
		m.moves = true
	case "set-alias", "new-alias", "sal", "nal":
		m.alias(args)
	case "export-modulemember":
		m.export(args, certain)
	case "import-module", "ipmo":
		m.imports(args, psSource{start: n.StartByte(), end: n.EndByte(), certain: certain, module: true, loads: true})
	}
}

// psUnwrap descends the single-child chain the grammar wraps expressions in.
func (t treeSource) psUnwrap(n *ts.Node) *ts.Node {
	for n.Type(t.lang) != "string_literal" && n.ChildCount() == 1 && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

func (t treeSource) psArguments(elements *ts.Node) []psArgument {
	var args []psArgument
	if elements == nil {
		return nil
	}
	add := func(n *ts.Node) {
		args = append(args, psArgument{text: n.Text(t.source), kind: n.Type(t.lang), start: n.StartByte()})
	}
	for i := range elements.NamedChildCount() {
		child := elements.NamedChild(i)
		switch child.Type(t.lang) {
		case "command_argument_sep", "redirection", "comment":
		case "command_parameter":
			args = append(args, psArgument{param: strings.ToLower(strings.TrimRight(strings.TrimLeft(child.Text(t.source), "-"), ":"))})
		default:
			value := t.psUnwrap(child)
			if value.Type(t.lang) != "array_literal_expression" {
				add(value)
				continue
			}
			for j := range value.NamedChildCount() {
				add(t.psUnwrap(value.NamedChild(j)))
			}
		}
	}
	return args
}

// psLocalBlocks returns where the script block arguments that certainly run in
// this session start. Unknown parameters may move them elsewhere.
func psLocalBlocks(name string, args []psArgument) []uint32 {
	// Each parameter is listed with its shortest unambiguous spelling.
	var allowed map[string]int
	remote := false
	switch name {
	case "%", "foreach", "foreach-object":
		allowed = map[string]int{"begin": 1, "process": 3, "end": 1, "remainingscripts": 1, "inputobject": 1}
	case "?", "where", "where-object":
		allowed = map[string]int{"filterscript": 1, "inputobject": 1}
	case "invoke-command", "icm":
		allowed = map[string]int{"scriptblock": 2, "argumentlist": 3, "args": 4, "nonewscope": 3, "inputobject": 3, "erroraction": 6}
		remote = true // The first positional argument may name a computer.
	default:
		return nil
	}
	var blocks []uint32
	positional, value := 0, false
	for _, arg := range args {
		if arg.param != "" {
			full := ""
			for candidate, shortest := range allowed {
				if len(arg.param) >= shortest && strings.HasPrefix(candidate, arg.param) {
					full = candidate
				}
			}
			if full == "" {
				return nil
			}
			value = full == "argumentlist" || full == "args" || full == "inputobject" || full == "erroraction"
			continue
		}
		if arg.kind == "variable" && strings.HasPrefix(arg.text, "@") {
			return nil // A splat may add any parameter.
		}
		if !value {
			positional++
			if arg.kind == "script_block_expression" {
				blocks = append(blocks, arg.start)
			}
		}
		value = false
	}
	if remote && positional != 1 {
		return nil
	}
	return blocks
}

// psLiteral returns the value of an argument that involves no expansion.
func psLiteral(text string) (string, bool) {
	if len(text) >= 2 && (text[0] == '\'' || text[0] == '"') && text[len(text)-1] == text[0] {
		if text[0] == '"' && strings.ContainsAny(text, "$`") {
			return "", false
		}
		return text[1 : len(text)-1], true
	}
	return text, text != "" && !strings.ContainsAny(text, "$`@(){}\"',")
}

// alias records the name an alias statement takes over.
func (m *psModule) alias(args []psArgument) {
	named, positional := "", ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg.param == "":
			if positional == "" {
				positional = arg.text
			}
		case strings.HasPrefix("name", arg.param) && i+1 < len(args):
			i++
			named = args[i].text
		case arg.param == "value" || arg.param == "scope" || arg.param == "option" || arg.param == "description":
			i++
		case arg.param == "force" || arg.param == "passthru":
		default:
			m.opaque = true
		}
	}
	if named == "" {
		named = positional
	}
	if name, ok := psLiteral(named); ok {
		m.globals = append(m.globals, strings.ToLower(name))
	} else {
		m.opaque = true
	}
}

// export records the functions a module statement exports.
func (m *psModule) export(args []psArgument, certain bool) {
	m.exports.called = true
	m.exports.unknown = m.exports.unknown || !certain
	functions := true
	for _, arg := range args {
		switch {
		case arg.param != "":
			functions = strings.HasPrefix("function", arg.param)
			if !functions && !strings.HasPrefix("alias", arg.param) && !strings.HasPrefix("cmdlet", arg.param) &&
				!strings.HasPrefix("variable", arg.param) {
				m.exports.unknown = true
			}
		case functions:
			name, ok := psLiteral(arg.text)
			switch {
			case ok && name == "*":
				m.exports.all = true
			case !ok || strings.ContainsAny(name, "*?["):
				m.exports.unknown = true
			default:
				m.exports.names = append(m.exports.names, strings.ToLower(name))
			}
		}
	}
}

func (m *psModule) imports(args []psArgument, source psSource) {
	var values []psArgument
	for i := 0; i < len(args); i++ {
		switch args[i].param {
		case "":
			values = append(values, args[i])
		case "name", "force", "disablenamechecking", "global", "passthru", "verbose":
		case "erroraction", "warningaction", "scope":
			i++
		default:
			i++
			source.loads = false // It may rename or filter the functions.
		}
	}
	if len(values) == 1 {
		word := values[0].text
		if name, ok := psLiteral(word); ok && psModuleName.MatchString(name) && !strings.HasPrefix(name, ".") &&
			!strings.HasPrefix(strings.ToLower(path.Ext(name)), ".ps") {
			m.named = true // Found through PSModulePath.
			return
		}
		source.form, source.path = psPath(word, ".psm1")
	}
	m.sources = append(m.sources, source)
}

// psPath reads a static script path with the given extension: rooted at the
// script's own directory, or literally relative.
func psPath(word, extension string) (psForm, string) {
	quote := byte(0)
	if len(word) >= 2 && (word[0] == '\'' || word[0] == '"') && word[len(word)-1] == word[0] {
		quote, word = word[0], word[1:len(word)-1]
	}
	form := psDynamic
	lower := strings.ToLower(word)
	for _, root := range []string{`$psscriptroot`, `${psscriptroot}`} {
		if quote != '\'' && len(word) > len(root) && strings.HasPrefix(lower, root) && strings.ContainsRune(`/\`, rune(word[len(root)])) {
			form, word = psRooted, word[len(root)+1:]
			break
		}
	}
	if form == psDynamic {
		for _, prefix := range []string{`./`, `.\`, `../`, `..\`} {
			if strings.HasPrefix(word, prefix) {
				form = psRelative
			}
		}
	}
	if form == psDynamic || strings.ContainsAny(word, "$`*?[\"':\r\n") || quote == 0 && strings.ContainsAny(word, " \t") {
		return psDynamic, ""
	}
	word = strings.TrimLeft(path.Clean(strings.ReplaceAll(word, `\`, "/")), "/")
	if !strings.EqualFold(path.Ext(word), extension) {
		return psDynamic, ""
	}
	return form, word
}
