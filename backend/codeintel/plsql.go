//go:build gotreesitter_no_copyleft

package codeintel

import (
	"bytes"
	"strings"
	"time"
	"unicode"

	"github.com/antlr4-go/antlr/v4"
	oracle "github.com/bytebase/parser/plsql"
)

const (
	maxOracleBytes = 256 << 10
	maxOracleSteps = 500_000
)

func extractOracle(path string, source []byte) (symbols []Symbol, refs []Reference, err error) {
	if len(source) > maxOracleBytes {
		return nil, nil, errParserLimit
	}
	// The parser's token-stream API has no cancellation result. Recover only
	// our private budget signal; let unexpected parser failures propagate.
	defer func() {
		if failure := recover(); failure != nil {
			if _, limited := failure.(oracleBudgetExceeded); !limited {
				panic(failure)
			}
			symbols, refs, err = nil, nil, errParserLimit
		}
	}()

	source, bom := bytes.CutPrefix(source, []byte("\xef\xbb\xbf"))
	text := string(source)
	lexer := oracle.NewPlSqlLexer(antlr.NewInputStream(text))
	lexer.RemoveErrorListeners()
	syntax := &oracleSyntaxListener{DefaultErrorListener: antlr.NewDefaultErrorListener()}
	lexer.AddErrorListener(syntax)
	tokens := &oracleTokenStream{CommonTokenStream: antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)}
	parser := oracle.NewPlSqlParser(tokens)
	parser.RemoveErrorListeners()
	parser.AddErrorListener(syntax)
	tokens.deadline = time.Now().Add(time.Second)
	root := parser.Sql_script()
	if syntax.invalid {
		return nil, nil, errParserSyntax
	}

	runeBytes := make([]int, 0, len(source)+1)
	for offset := range text {
		runeBytes = append(runeBytes, offset)
	}
	runeBytes = append(runeBytes, len(source))
	at := func(id antlr.ParserRuleContext) Location {
		tok := id.GetStart()
		column := tok.GetColumn()
		start, lineStart := tok.GetStart(), tok.GetStart()-column
		if lineStart >= 0 && lineStart <= start && start < len(runeBytes) {
			column = runeBytes[start] - runeBytes[lineStart]
		}
		if bom && tok.GetLine() == 1 {
			column += 3
		}
		return Location{Path: path, Line: tok.GetLine(), Column: column + 1}
	}

	type frame struct {
		node   antlr.Tree
		caller string
	}
	stack := []frame{{node: root}}
	for len(stack) > 0 {
		tokens.check()
		last := len(stack) - 1
		f := stack[last]
		stack = stack[:last]
		if id, kind, scope := oracleDeclaration(f.node); id != nil {
			if scope {
				f.caller = ""
			}
			if name := oracleName(id); name != "" {
				symbols = append(symbols, Symbol{Location: at(id), Name: name, Kind: kind, Language: "plsql"})
				if scope {
					f.caller = name
				}
			}
		}
		if id, target := oracleCall(f.node); target != "" {
			refs = append(refs, Reference{Location: at(id), Name: target, Kind: "call", Caller: f.caller})
		}
		children := f.node.GetChildren()
		for i := len(children) - 1; i >= 0; i-- {
			stack = append(stack, frame{node: children[i], caller: f.caller})
		}
	}
	return symbols, refs, nil
}

type oracleSyntaxListener struct {
	*antlr.DefaultErrorListener
	invalid bool
}

func (l *oracleSyntaxListener) SyntaxError(antlr.Recognizer, any, int, int, string, antlr.RecognitionException) {
	l.invalid = true
}

type oracleBudgetExceeded struct{}

type oracleTokenStream struct {
	*antlr.CommonTokenStream
	deadline time.Time
	steps    int
}

func (s *oracleTokenStream) check() {
	s.steps++
	if s.steps > maxOracleSteps || (s.steps%128 == 0 && !s.deadline.IsZero() && time.Now().After(s.deadline)) {
		panic(oracleBudgetExceeded{})
	}
}

func (s *oracleTokenStream) LA(n int) int         { s.check(); return s.CommonTokenStream.LA(n) }
func (s *oracleTokenStream) LT(n int) antlr.Token { s.check(); return s.CommonTokenStream.LT(n) }
func (s *oracleTokenStream) Consume()             { s.check(); s.CommonTokenStream.Consume() }

func oracleName(id antlr.ParserRuleContext) string {
	if id == nil || id.GetStart() == nil || id.GetStop() == nil {
		return ""
	}
	if size := id.GetStop().GetStop() - id.GetStart().GetStart() + 1; size <= 0 || size > 256 {
		return ""
	}
	name := id.GetText()
	if len(name) <= 256 && !strings.Contains(name, "<missing") {
		return name
	}
	return ""
}

func oracleDeclaration(node antlr.Tree) (antlr.ParserRuleContext, string, bool) {
	switch n := node.(type) {
	case *oracle.Create_packageContext:
		return n.Package_name(0), "package", true
	case *oracle.Create_package_bodyContext:
		return n.Package_name(0), "package", true
	case *oracle.Create_procedure_bodyContext:
		return n.Procedure_name(), "procedure", true
	case *oracle.Create_function_bodyContext:
		return n.Function_name(), "function", true
	case *oracle.Create_triggerContext:
		return n.Trigger_name(), "trigger", true
	case *oracle.Procedure_bodyContext:
		return n.Identifier(), "procedure", true
	case *oracle.Function_bodyContext:
		return n.Identifier(), "function", true
	case *oracle.Procedure_specContext:
		return n.Identifier(), "procedure", false
	case *oracle.Function_specContext:
		return n.Identifier(), "function", false
	case *oracle.Variable_declarationContext:
		// The pinned grammar recovers a bare PROCEDURE name; in a
		// package spec as a variable whose type is the routine's name.
		// Match only that unquoted keyword and the unqualified type shape.
		if _, spec := n.GetParent().(*oracle.Package_obj_specContext); spec &&
			n.GetStart().GetTokenType() == oracle.PlSqlLexerPROCEDURE &&
			n.CONSTANT() == nil && n.NOT() == nil && n.Default_value_part() == nil {
			if typ := n.Type_spec(); typ != nil && typ.REF() == nil && typ.PERCENT_TYPE() == nil && typ.PERCENT_ROWTYPE() == nil {
				if name := typ.Type_name(); name != nil && name.GetChildCount() == 1 {
					return name.Id_expression(0), "procedure", false
				}
			}
		}
	}
	return nil, "", false
}

func oracleCall(node antlr.Tree) (antlr.ParserRuleContext, string) {
	switch n := node.(type) {
	case *oracle.Plsql_call_statementContext:
		id := n.Routine_name()
		return id, oracleName(id)
	case *oracle.General_elementContext:
		var parts []string
		for _, part := range n.AllGeneral_element_part() {
			id := part.Id_expression()
			name := oracleName(id)
			if name == "" || len(parts) == 16 {
				return nil, ""
			}
			parts = append(parts, name)
			if part.Function_argument() != nil {
				target := strings.Join(parts, ".")
				if len(target) <= 256 {
					return n, target
				}
				return nil, ""
			}
		}
	}
	return nil, ""
}

// oracleSQLPrefix only routes obvious procedural .sql scripts. The SQL and
// Oracle grammars, not this header check, produce all index data.
func oracleSQLPrefix(source []byte) bool {
	s := strings.TrimPrefix(string(source[:min(len(source), 4096)]), "\ufeff")
	next := func() string {
		for {
			s = strings.TrimLeftFunc(s, unicode.IsSpace)
			switch {
			case strings.HasPrefix(s, "--"):
				if i := strings.IndexByte(s, '\n'); i >= 0 {
					s = s[i+1:]
					continue
				}
				return ""
			case strings.HasPrefix(s, "/*"):
				if i := strings.Index(s[2:], "*/"); i >= 0 {
					s = s[i+4:]
					continue
				}
				return ""
			}
			i := 0
			for i < len(s) && ((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') || s[i] == '_') {
				i++
			}
			word := strings.ToUpper(s[:i])
			s = s[i:]
			return word
		}
	}
	switch next() {
	case "DECLARE", "BEGIN":
		return true
	case "CREATE":
		word := next()
		if word == "OR" {
			if next() != "REPLACE" {
				return false
			}
			word = next()
		}
		if word == "EDITIONABLE" || word == "NONEDITIONABLE" {
			word = next()
		}
		switch word {
		case "PACKAGE", "PROCEDURE", "FUNCTION", "TRIGGER":
			return true
		}
	}
	return false
}

func extractSQL(path string, source []byte) ([]Symbol, []Reference, error) {
	if oracleSQLPrefix(source) {
		return extractOracle(path, source)
	}
	return extractTree(path, source, treeSQL)
}
