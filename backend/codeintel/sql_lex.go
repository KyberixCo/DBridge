package codeintel

import "strings"

// maxSQLUnclosedTags stops searching for closers, which keeps lexing linear.
const maxSQLUnclosedTags = 16

// sqlToken kinds. Strings keep their unescaped content so that dynamic SQL
// can be inspected.
type sqlKind uint8

const (
	sqlWord   sqlKind = iota // Unquoted identifier or keyword.
	sqlQuoted                // Delimited identifier.
	sqlString                // Literal, including dollar-quoted bodies.
	sqlPunct
)

type sqlToken struct {
	kind      sqlKind
	text      string // Source text; the content for strings.
	line, col int
	dollar    bool // A dollar-quoted string.
}

// word reports whether the token is the unquoted keyword, given in lower case.
func (t sqlToken) word(keyword string) bool {
	return t.kind == sqlWord && strings.EqualFold(t.text, keyword)
}

func (t sqlToken) punct(c string) bool { return t.kind == sqlPunct && t.text == c }

func sqlNameByte(c byte) bool {
	return c == '_' || c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// sqlLex tokenizes one source in linear time. doubtful reports a construct
// whose meaning depends on the dialect or client, so strings or comments may
// have been delimited differently than here.
// hidden returns the `--` comments without a following space, which MySQL runs
// as operators.
func sqlLex(s string) (tokens []sqlToken, doubtful bool, hidden []string) {
	line, lineStart := 1, 0
	i := 0
	// advance moves to end, keeping the line count.
	advance := func(end int) {
		for ; i < end; i++ {
			if s[i] == '\n' {
				line, lineStart = line+1, i+1
			}
		}
	}
	emit := func(kind sqlKind, text string, end int) {
		tokens = append(tokens, sqlToken{kind: kind, text: text, line: line, col: i - lineStart + 1})
		advance(end)
	}
	// delimited returns the end of a literal closed by c, which doubling escapes.
	delimited := func(from int, c byte) int {
		for j := from; j < len(s); j++ {
			if c == '\'' && s[j] == '\\' && j+1 < len(s) && s[j+1] == '\'' {
				doubtful = true
			}
			if s[j] != c {
				continue
			}
			if j+1 < len(s) && s[j+1] == c {
				j++
				continue
			}
			return j + 1
		}
		doubtful = true
		return len(s)
	}
	content := func(from, end int, c string) string {
		return strings.ReplaceAll(strings.TrimSuffix(s[from:end], c), c+c, c)
	}
	// dollarTags remembers tags without a closing delimiter.
	unclosed := map[string]bool{}
	for i < len(s) {
		c := s[i]
		var next byte
		if i+1 < len(s) {
			next = s[i+1]
		}
		switch {
		case c == '-' && next == '-':
			end := strings.IndexByte(s[i:], '\n')
			if end < 0 {
				end = len(s) - i
			}
			if body := strings.TrimLeft(s[i:i+end], "-"); body != "" && !strings.ContainsRune(" \t\r", rune(body[0])) {
				hidden = append(hidden, body)
			}
			advance(i + end)
		case c == '/' && next == '*':
			if i+2 < len(s) && (s[i+2] == '!' || s[i+2] == '+') {
				doubtful = true
			}
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				doubtful = true
				end = len(s) - i - 2
			} else {
				end += 2
			}
			if strings.Contains(s[i+2:i+2+end-min(end, 2)], "/*") {
				doubtful = true // Nested in some dialects only.
			}
			advance(min(i+2+end, len(s)))
		case c == '\'':
			end := delimited(i+1, '\'')
			emit(sqlString, content(i+1, end, "'"), end)
		case c == '"' || c == '`':
			end := delimited(i+1, c)
			emit(sqlQuoted, s[i:end], end)
		case c == '[' && sqlBracketName(tokens):
			end := delimited(i+1, ']')
			emit(sqlQuoted, s[i:end], end)
		case c == '$':
			j := i + 1
			for j < len(s) && j-i < 64 && sqlNameByte(s[j]) {
				j++
			}
			if j >= len(s) || s[j] != '$' || (j > i+1 && s[i+1] >= '0' && s[i+1] <= '9') || unclosed[s[i:j+1]] || len(unclosed) >= maxSQLUnclosedTags {
				emit(sqlPunct, "$", i+1)
				break
			}
			tag := s[i : j+1]
			end := strings.Index(s[j+1:], tag)
			if end < 0 {
				unclosed[tag], doubtful = true, true
				emit(sqlPunct, "$", i+1)
				break
			}
			emit(sqlString, s[j+1:j+1+end], j+1+end+len(tag))
			tokens[len(tokens)-1].dollar = true
		case (c == 'q' || c == 'Q') && next == '\'' && i+2 < len(s):
			closer := s[i+2]
			if k := strings.IndexByte("[({<", closer); k >= 0 {
				closer = "])}>"[k]
			}
			end := strings.Index(s[i+3:], string([]byte{closer, '\''}))
			if end < 0 {
				doubtful = true
				end = len(s) - i - 3
			}
			emit(sqlString, s[i+3:i+3+end], min(i+5+end, len(s)))
		case sqlNameByte(c):
			j := i + 1
			for j < len(s) && (sqlNameByte(s[j]) || s[j] == '$') {
				j++
			}
			emit(sqlWord, s[i:j], j)
		case c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f':
			advance(i + 1)
		default:
			// MySQL comments and client commands cannot be told apart.
			doubtful = doubtful || c == '#' || c == '\\'
			emit(sqlPunct, s[i:i+1], i+1)
		}
	}
	return tokens, doubtful, hidden
}

// sqlBracketName distinguishes a bracketed identifier from a subscript.
func sqlBracketName(tokens []sqlToken) bool {
	if len(tokens) == 0 {
		return true
	}
	last := tokens[len(tokens)-1]
	switch last.kind {
	case sqlPunct:
		return last.text != ")" && last.text != "]"
	case sqlWord:
		switch strings.ToLower(last.text) {
		case "from", "join", "table", "view", "into", "update", "function", "exists", "on", "select":
			return true
		}
	}
	return false
}
