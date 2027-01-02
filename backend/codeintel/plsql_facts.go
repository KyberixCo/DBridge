//go:build gotreesitter_no_copyleft

package codeintel

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/antlr4-go/antlr/v4"
)

// plFacts collects what PL/SQL destinations need from one accepted parse.
type plFacts struct {
	path   string
	tokens []antlr.Token // Default channel only.
	index  map[int]int   // Parser token index to position in tokens.
	at     func(antlr.ParserRuleContext) Location
	module *plModule
}

func newPLFacts(path string, all []antlr.Token, at func(antlr.ParserRuleContext) Location) *plFacts {
	f := &plFacts{path: path, index: map[int]int{}, at: at, module: &plModule{subprograms: map[string]int{}}}
	for _, token := range all {
		if token.GetChannel() == antlr.TokenDefaultChannel && token.GetTokenType() != antlr.TokenEOF {
			f.index[token.GetTokenIndex()] = len(f.tokens)
			f.tokens = append(f.tokens, token)
		}
	}
	return f
}

func (f *plFacts) text(i int) string {
	if i < 0 || i >= len(f.tokens) {
		return ""
	}
	return f.tokens[i].GetText()
}

func (f *plFacts) identifier(i int) bool {
	text := f.text(i)
	first, _ := utf8.DecodeRuneInString(text)
	return first == '"' || first == '_' || unicode.IsLetter(first)
}

func (f *plFacts) part(i int) sqlPart {
	text := f.text(i)
	return sqlPart{text, strings.HasPrefix(text, `"`)}
}

// chain reads the whole dotted name around position i and returns its bounds.
func (f *plFacts) chain(i int) (name sqlName, head, end int) {
	head, end = i, i+1
	for n := 0; n < maxSQLChain && f.text(head-1) == "." && f.identifier(head-2); n++ {
		head -= 2
	}
	for n := 0; n < maxSQLChain && f.text(end) == "." && f.identifier(end+1); n++ {
		end += 2
	}
	for j := head; j < end; j += 2 {
		name = append(name, f.part(j))
	}
	return name, head, end
}

func (f *plFacts) start(node antlr.ParserRuleContext) (int, bool) {
	if node == nil || node.GetStart() == nil {
		return 0, false
	}
	i, ok := f.index[node.GetStart().GetTokenIndex()]
	return i, ok
}

// unit reads the names a top-level statement uses as something other than a
// call, a qualifier or the name of a unit.
func (f *plFacts) unit(node antlr.ParserRuleContext) *plUnit {
	unit := &plUnit{shadow: map[string]bool{}}
	first, ok := f.start(node)
	if !ok || node.GetStop() == nil {
		return unit
	}
	last, ok := f.index[node.GetStop().GetTokenIndex()]
	if !ok {
		last = len(f.tokens) - 1
	}
	for i := first; i <= last; i++ {
		if i < first+6 && strings.EqualFold(f.text(i), "type") && strings.EqualFold(f.text(first), "create") {
			unit.kind = plTypeUnit
		}
		if !f.identifier(i) || f.text(i+1) == "(" && !strings.EqualFold(f.text(i-1), "cursor") || f.text(i+1) == "." {
			continue
		}
		head := i
		for n := 0; n < maxSQLChain && f.text(head-1) == "."; n++ {
			head -= 2
		}
		switch before := strings.ToLower(f.text(head - 1)); before {
		case "procedure", "function", "end", "package", "body", "trigger":
		default:
			// A name that is a whole statement is a parameterless call.
			if f.text(i+1) == ";" && (slices.Contains([]string{";", "begin", "then", "else", "loop", ">>"}, before) ||
				before == ">" && f.text(head-2) == ">") { // After a label.
				continue
			}
			unit.shadow[sqlFold(f.part(i))] = true
		}
	}
	return unit
}

func (f *plFacts) position(node antlr.ParserRuleContext) sqlPosition {
	at := f.at(node)
	return sqlPosition{f.path, at.Line, at.Column}
}

func (f *plFacts) pkg(id antlr.ParserRuleContext, unit *plUnit, body bool) *plPackage {
	i, ok := f.start(id)
	if !ok || unit == nil {
		return nil
	}
	name, _, _ := f.chain(i)
	unit.kind, unit.name = plPackageUnit, name
	pkg := &plPackage{body: body, name: name, at: f.position(id), unit: unit, members: map[string]*plMember{}}
	f.module.packages = append(f.module.packages, pkg)
	return pkg
}

func (f *plFacts) standalone(id antlr.ParserRuleContext, unit *plUnit) {
	if i, ok := f.start(id); ok && unit != nil {
		unit.name, _, _ = f.chain(i)
	}
}

func (f *plFacts) count(id antlr.ParserRuleContext) {
	if i, ok := f.start(id); ok {
		name, _, _ := f.chain(i)
		f.module.subprograms[name.last()]++
	}
}

// signature normalizes the parameters and result written after a name.
func (f *plFacts) signature(i int) string {
	var out []string
	depth, skipping := 0, false
	for ; i < len(f.tokens); i++ {
		text := strings.ToUpper(f.text(i))
		if strings.HasPrefix(f.text(i), `"`) {
			text = f.text(i)
		}
		if depth == 0 && slices.Contains([]string{";", "IS", "AS", "DETERMINISTIC", "PIPELINED", "PARALLEL_ENABLE", "RESULT_CACHE", "AGGREGATE", "LANGUAGE", "AUTHID", "ACCESSIBLE"}, text) {
			break
		}
		if skipping && depth == 1 && (text == "," || text == ")") {
			skipping = false
		}
		switch text {
		case "(":
			depth++
		case ")":
			depth--
		case ":=", "DEFAULT":
			skipping = skipping || depth == 1
		}
		if !skipping && text != "NOCOPY" && (text != "IN" || strings.EqualFold(f.text(i+1), "out")) {
			out = append(out, text)
		}
	}
	return strings.Join(out, " ")
}

// subprogram records a declaration inside a unit: a member of pkg, else local.
func (f *plFacts) subprogram(id antlr.ParserRuleContext, unit *plUnit, pkg *plPackage, body bool) {
	f.count(id)
	i, ok := f.start(id)
	if !ok || unit == nil {
		return
	}
	written := f.part(i)
	name := sqlFold(written)
	if pkg == nil {
		unit.shadow[name] = true
		return
	}
	signature, at := f.signature(i+1), f.position(id)
	member := pkg.members[name]
	if member == nil {
		member = &plMember{name: written, signature: signature, first: at}
		pkg.members[name] = member
	}
	member.differ = member.differ || member.signature != signature || !sqlSame(sqlName{member.name}, sqlName{written})
	if at.line < member.first.line || at.line == member.first.line && at.column < member.first.column {
		member.first = at
	}
	if body {
		member.bodies, member.body = member.bodies+1, at
	} else {
		member.specs++
	}
}

// use reads the name of a call as written, or nothing when it is not a plain
// local name: a bind variable, a database link or part of a longer expression.
func (f *plFacts) use(node antlr.ParserRuleContext, target string, unit *plUnit) *plUse {
	i, ok := f.start(node)
	if !ok || unit == nil {
		return nil
	}
	name, head, end := f.chain(i)
	if head != i || f.text(head-1) == "." || f.text(head-1) == ":" || f.text(end) == "@" || f.text(end) == "%" {
		return nil
	}
	parts := make([]string, len(name))
	for n, part := range name {
		parts[n] = part.text
	}
	if !strings.EqualFold(strings.Join(parts, "."), target) {
		return nil
	}
	return &plUse{chain: name, unit: unit}
}
