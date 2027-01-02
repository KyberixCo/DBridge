package codeintel

import (
	"context"
	"path"
	"slices"
	"strings"
	"unicode"
)

// SQL destinations come from a lexical reading of every SQL file rather than
// from the parse tree, which misparses some statements without reporting it.

const (
	maxSQLNameParts = 3
	maxSQLChain     = 8
	maxSQLDynamic   = 3   // Nesting of SQL inside literals that is inspected.
	maxSQLColumns   = 512 // Tokens of a column list before `AS (`.
)

// sqlPostgresKind marks an Oracle-routed file that was read as PostgreSQL.
const sqlPostgresKind = "sql-postgres"

type sqlOccurrence struct {
	at  sqlPosition
	use sqlUse
}

type sqlPosition struct {
	path         string
	line, column int
}

type sqlPart struct {
	text   string
	quoted bool
}

type sqlName []sqlPart

func (n sqlName) last() string { return sqlFold(n[len(n)-1]) }

func sqlFold(p sqlPart) string {
	text := p.text
	if p.quoted && len(text) >= 2 {
		text = text[1 : len(text)-1]
	}
	return strings.ToLower(text)
}

// sqlSchema is the lookup key of the qualifiers of a name.
func sqlSchema(n sqlName) string {
	var parts []string
	for _, part := range n[:len(n)-1] {
		parts = append(parts, sqlFold(part))
	}
	return strings.Join(parts, "\x00")
}

// sqlSame requires equal quoting: quoted names exactly, others ignoring case.
func sqlSame(a, b sqlName) bool {
	// Only the parts both names have are compared, from the right.
	for i := 1; i <= min(len(a), len(b)); i++ {
		x, y := a[len(a)-i], b[len(b)-i]
		if x.quoted != y.quoted || (x.quoted && x.text != y.text) || !strings.EqualFold(x.text, y.text) {
			return false
		}
	}
	return true
}

type sqlDecl struct {
	name      sqlName
	at        sqlPosition
	temporary bool
	dependent bool // A CASCADE elsewhere may drop it.
	usable    bool // A plain table, view or function outside doubtful files.
}

type sqlGroup struct {
	decls   []sqlDecl
	schemas map[string][]int // Declarations by qualifiers.
	removed bool             // Dropped, renamed or altered somewhere.
}

type sqlUse struct {
	name    sqlName
	routine bool
}

type sqlCatalog struct {
	relations, routines map[string]*sqlGroup
	uses                map[sqlPosition]sqlUse
	oracle, postgres    map[string]bool // Files by routing and parser.
	cascaded            bool            // Some drop also removes dependents.
	off                 bool            // Some statement could concern any name.
	pl                  plCatalog
}

func (c *sqlCatalog) group(routine bool, name string) *sqlGroup {
	groups := &c.relations
	if routine {
		groups = &c.routines
	}
	if *groups == nil {
		*groups = make(map[string]*sqlGroup)
	}
	group := (*groups)[name]
	if group == nil {
		group = &sqlGroup{schemas: make(map[string][]int)}
		(*groups)[name] = group
	}
	return group
}

func (c *sqlCatalog) declare(routine bool, decl sqlDecl) {
	group := c.group(routine, decl.name.last())
	schema := sqlSchema(decl.name)
	group.schemas[schema] = append(group.schemas[schema], len(group.decls))
	group.decls = append(group.decls, decl)
}

func isSQLSource(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".sql", ".plsql", ".pls", ".pks", ".pkb", ".prc", ".fnc", ".trg":
		return true
	}
	return false
}

// sqlFile is the reading of one source.
type sqlFile struct {
	catalog *sqlCatalog
	path    string
	// shifted: names depend on the session or the delimiting is doubtful.
	// removing: the text may not run, so it only removes names.
	shifted, removing bool
	declared          []sqlDecl
	routines          []bool // Parallel to declared.
	uses              []sqlOccurrence
}

func (c *sqlCatalog) add(name string, content []byte) {
	f := &sqlFile{catalog: c, path: name}
	if strings.ToLower(path.Ext(name)) != ".sql" || oracleSQLPrefix(content) {
		if c.oracle == nil {
			c.oracle = make(map[string]bool)
		}
		c.oracle[name] = true
	}
	source := string(content)
	tokens, doubtful, hidden := sqlLex(source)
	f.shifted = doubtful
	f.read(tokens, 0)
	if doubtful {
		// Read again ignoring every delimiter, so nothing stays hidden.
		flat, _, _ := sqlLex(strings.NewReplacer("'", " ", "\"", " ", "`", " ", "#", " ", "\\", " ", "/*", " ", "*/", " ", "$", " ").Replace(source))
		f.read(flat, maxSQLDynamic)
	}
	f.comments(hidden)
	c.pl.scan(name, source, f.shifted)
	for i, decl := range f.declared {
		decl.usable = decl.usable && !f.shifted
		c.declare(f.routines[i], decl)
	}
	if f.shifted {
		return
	}
	if c.uses == nil {
		c.uses = make(map[sqlPosition]sqlUse)
	}
	for _, occurrence := range f.uses {
		c.uses[occurrence.at] = occurrence.use
	}
}

// comments applies the removals that commented text would make if it ran.
func (f *sqlFile) comments(hidden []string) {
	shifted := f.shifted
	f.removing = true
	for _, comment := range hidden {
		tokens, _, _ := sqlLex(comment)
		f.read(tokens, 1)
	}
	f.removing, f.shifted = false, shifted
}

// read splits tokens into statements. depth is positive for SQL held in a
// literal, which declares and removes names but has no occurrences.
func (f *sqlFile) read(tokens []sqlToken, depth int) {
	start := 0
	for i := 0; i <= len(tokens); i++ {
		if i < len(tokens) && !tokens[i].punct(";") {
			continue
		}
		f.statement(tokens[start:i], depth)
		start = i + 1
	}
}

// sqlChain reads a possibly qualified name at i and returns the index after it.
func sqlChain(tokens []sqlToken, i int) (sqlName, int) {
	var name sqlName
	for i < len(tokens) && (tokens[i].kind == sqlWord || tokens[i].kind == sqlQuoted) {
		// Longer chains name nothing; bounding them keeps reading linear.
		if len(name) == maxSQLChain {
			break
		}
		name = append(name, sqlPart{tokens[i].text, tokens[i].kind == sqlQuoted})
		i++
		if i+1 >= len(tokens) || !tokens[i].punct(".") {
			break
		}
		i++
	}
	return name, i
}

func sqlSkip(tokens []sqlToken, i int, words ...string) int {
	for i < len(tokens) && slices.ContainsFunc(words, tokens[i].word) {
		i++
	}
	return i
}

func (f *sqlFile) statement(tokens []sqlToken, depth int) {
	aliases := map[string]bool{}
	declared := len(f.declared)
	drops, cascades, child := false, false, false
	var uses []sqlOccurrence
	var parens []bool // Whether each open parenthesis holds a query.
	functions := 0    // Open parentheses that do not.
	queried := false
	formats := false // Builds text with CONCAT or FORMAT.
	// The sources of these statements are roles, streams or cursors.
	foreign := len(tokens) > 0 && slices.ContainsFunc([]string{"grant", "revoke", "copy", "fetch", "move", "show"}, tokens[0].word)
	for i, t := range tokens {
		var next sqlToken
		if i+1 < len(tokens) {
			next = tokens[i+1]
		}
		var previous sqlToken
		if i > 0 {
			previous = tokens[i-1]
		}
		switch {
		case t.punct("("):
			query := next.punct("(") || next.word("select") || next.word("with") || next.word("values")
			parens = append(parens, query)
			if !query {
				functions++
			}
		case t.punct(")"):
			if n := len(parens); n > 0 {
				if !parens[n-1] {
					functions--
				}
				parens = parens[:n-1]
			}
		case t.kind == sqlString || (t.kind == sqlQuoted && strings.ContainsAny(t.text, " \n\t")):
			f.literal(t, depth)
			// A removal completed at run time could name anything.
			concatenated := next.punct("|") || next.punct("+") || previous.punct("+") || previous.punct("|") ||
				(previous.punct("(") || previous.punct(",")) && (next.punct(",") || next.punct(")")) && formats
			if t.kind == sqlString && sqlRemoves(t.text) && (concatenated || strings.ContainsAny(t.text, "%{")) {
				f.catalog.off = true
			}
		}
		if t.kind == sqlString {
			if strings.Contains(strings.ToLower(t.text), "search_path") {
				f.shifted = true
			}
			continue
		}
		if t.kind == sqlPunct {
			continue
		}
		formats = formats || t.word("concat") || t.word("concat_ws") || t.word("format")
		f.effect(tokens, i, depth)
		drops = drops || t.word("drop")
		cascades = cascades || t.word("cascade") && !previous.word("delete") && !previous.word("update")
		child = child || t.word("inherits") || t.word("partition") && next.word("of")
		queried = queried || t.word("select") || t.word("delete")
		if depth > 0 {
			continue
		}
		// An alias or a common table expression hides a relation of its name.
		if (previous.word("as") || ((previous.kind == sqlWord && !sqlReserved[strings.ToLower(previous.text)]) || previous.kind == sqlQuoted || previous.punct(")"))) &&
			!sqlReserved[strings.ToLower(t.text)] {
			if part := (sqlPart{t.text, t.kind == sqlQuoted}); previous.punct(")") || previous.word("as") || sqlFold(part) != sqlFold(sqlPart{previous.text, previous.kind == sqlQuoted}) {
				aliases[sqlFold(part)] = true
			}
		}
		if previous.punct(",") || previous.word("with") || previous.word("recursive") {
			if next.word("as") || next.punct("(") {
				if sqlCommonTable(tokens, i+1) {
					aliases[sqlFold(sqlPart{t.text, t.kind == sqlQuoted})] = true
				}
			}
		}
		if previous.punct(".") {
			continue
		}
		name, end := sqlChain(tokens, i)
		if len(name) == 0 || len(name) > maxSQLNameParts {
			continue
		}
		var after sqlToken
		if end < len(tokens) {
			after = tokens[end]
		}
		at := sqlPosition{f.path, t.line, t.col}
		switch {
		case after.punct("("):
			if !slices.ContainsFunc([]string{"into", "table", "references", "function", "procedure", "view", "on", "update", "exists", "as", "with", "recursive", "index", "trigger", "drop", "create", "alter", "call", "exec", "execute"}, previous.word) {
				uses = append(uses, sqlOccurrence{at, sqlUse{name, true}})
			}
		case previous.word("from") && functions == 0 && queried && !foreign && !(i > 1 && tokens[i-2].word("distinct")) &&
			!after.punct("@") && !after.punct("."):
			uses = append(uses, sqlOccurrence{at, sqlUse{name, false}})
		}
	}
	f.catalog.cascaded = f.catalog.cascaded || drops && cascades
	for n := declared; child && n < len(f.declared); n++ {
		f.declared[n].dependent = true
	}
	for _, p := range uses {
		if len(p.use.name) == 1 && aliases[p.use.name.last()] {
			continue
		}
		f.uses = append(f.uses, p)
	}
}

// sqlCommonTable reports `[(columns)] AS [NOT] [MATERIALIZED] (` at i.
func sqlCommonTable(tokens []sqlToken, i int) bool {
	if i < len(tokens) && tokens[i].punct("(") {
		for start := i; i < len(tokens) && !tokens[i].punct(")"); i++ {
			// Too long to read: hiding the name is the safe reading.
			if i-start >= maxSQLColumns {
				return true
			}
		}
		i++
	}
	if i >= len(tokens) || !tokens[i].word("as") {
		return false
	}
	i = sqlSkip(tokens, i+1, "not", "materialized")
	return i < len(tokens) && tokens[i].punct("(")
}

// literal reads SQL held in a string, which may run at any time.
func (f *sqlFile) literal(t sqlToken, depth int) {
	text := t.text
	if t.kind == sqlQuoted {
		text = text[1 : len(text)-1]
	}
	if depth >= maxSQLDynamic {
		return
	}
	tokens, doubtful, hidden := sqlLex(text)
	if !f.removing {
		f.comments(hidden)
	}
	// Doubt inside a literal matters only if it may hide a statement.
	lower := strings.ToLower(text)
	if doubtful && (strings.Contains(lower, "create") || strings.Contains(lower, "drop") || strings.Contains(lower, "rename")) {
		f.shifted = true
	}
	f.read(tokens, depth+1)
}

// effect records what the statement keyword at i declares, removes or changes.
func (f *sqlFile) effect(tokens []sqlToken, i, depth int) {
	t := tokens[i]
	if t.kind != sqlWord {
		return
	}
	var next sqlToken
	if i+1 < len(tokens) {
		next = tokens[i+1]
	}
	switch strings.ToLower(t.text) {
	case "search_path":
		f.shifted = true
	case "current_schema":
		f.shifted = f.shifted || i > 0 && tokens[i-1].word("set")
	case "attach", "detach":
		// Prose in a literal is not a statement.
		f.shifted = f.shifted || depth == 0 || i == 0
	case "use":
		if (depth == 0 || i == 0) && ((next.kind == sqlWord && !next.word("index") && !next.word("key")) || next.kind == sqlQuoted) {
			f.shifted = true
		}
	case "set":
		if next.word("schema") && i == 0 {
			f.shifted = true
		}
	case "sp_rename":
		f.catalog.off = true
	case "into":
		if i > 0 && slices.ContainsFunc([]string{"insert", "merge", "ignore", "replace", "overwrite"}, tokens[i-1].word) {
			return
		}
		at := sqlSkip(tokens, i+1, "temp", "temporary", "unlogged", "table")
		if name, _ := sqlChain(tokens, at); len(name) > 0 {
			f.declare(false, sqlDecl{name: name})
		}
	case "create":
		f.create(tokens, i, depth)
	case "declare":
		if kind, name, _, temporary, _ := sqlCreation(tokens, i); kind == "table" && temporary && len(name) > 0 {
			f.declare(false, sqlDecl{name: name})
		}
	case "drop":
		f.drop(tokens, i, depth)
	case "alter":
		f.alter(tokens, i)
	case "rename":
		if next.word("table") {
			for _, token := range tokens[i+2 : sqlSegment(tokens, i+2)] {
				if token.kind == sqlWord || token.kind == sqlQuoted {
					f.remove(sqlName{{token.text, token.kind == sqlQuoted}})
				}
			}
			return
		}
		// Oracle renames a relation without saying TABLE.
		if name, end := sqlChain(tokens, i+1); len(name) > 0 && end < len(tokens) && tokens[end].word("to") {
			f.remove(name)
			if renamed, _ := sqlChain(tokens, end+1); len(renamed) > 0 {
				f.remove(renamed)
			}
		}
	}
}

// sqlObjectKinds follow the ALTER that starts another statement.
var sqlObjectKinds = []string{"table", "view", "function", "procedure", "synonym", "routine", "sequence",
	"schema", "database", "session", "materialized", "foreign"}

// sqlSegment ends the clauses starting at i where another ALTER or RENAME
// TABLE begins, so statements without separators are read once.
func sqlSegment(tokens []sqlToken, i int) int {
	for ; i+1 < len(tokens); i++ {
		if tokens[i].word("alter") && slices.ContainsFunc(sqlObjectKinds, tokens[i+1].word) ||
			tokens[i].word("rename") && tokens[i+1].word("table") {
			return i
		}
	}
	return len(tokens)
}

// sqlRemoves reports text that starts by removing or renaming an object.
func sqlRemoves(text string) bool {
	words := strings.Fields(strings.ToLower(text[:min(len(text), 256)]))
	if len(words) == 0 {
		return false
	}
	switch words[0] {
	case "rename":
		return true
	case "drop", "alter":
		return len(words) > 1 && slices.Contains(sqlObjectKinds, words[1])
	}
	return false
}

func (f *sqlFile) declare(routine bool, decl sqlDecl) {
	if f.removing {
		return
	}
	f.declared = append(f.declared, decl)
	f.routines = append(f.routines, routine)
}

func (f *sqlFile) remove(name sqlName) {
	f.catalog.group(false, name.last()).removed = true
	f.catalog.group(true, name.last()).removed = true
}

// sqlOtherObjects end a CREATE that declares no relation or routine.
var sqlOtherObjects = []string{"index", "trigger", "type", "schema", "policy", "publication", "subscription",
	"rule", "user", "role", "extension", "statistics", "server", "domain", "cast", "operator", "event",
	"database", "package", "cursor"}

// sqlCreation locates the object a CREATE at i declares.
func sqlCreation(tokens []sqlToken, i int) (kind string, name sqlName, at int, temporary, plain bool) {
	plain = true
	for j := i + 1; j < len(tokens) && j < i+24; j++ {
		t := tokens[j]
		if t.punct("(") {
			return
		}
		switch word := strings.ToLower(t.text); {
		case t.kind != sqlWord:
		case word == "temp" || word == "temporary":
			temporary = true
		case word == "materialized" || word == "virtual" || word == "foreign" || word == "external":
			plain = false
		case word == "table" || word == "view" || word == "function" || word == "procedure" ||
			word == "synonym" || word == "aggregate" || word == "sequence":
			at = sqlSkip(tokens, j+1, "if", "not", "exists")
			name, _ = sqlChain(tokens, at)
			return word, name, at, temporary, plain
		case slices.Contains(sqlOtherObjects, word):
			return
		}
	}
	return
}

func (f *sqlFile) create(tokens []sqlToken, i, depth int) {
	kind, name, at, temporary, plain := sqlCreation(tokens, i)
	if kind == "" {
		return
	}
	// A dot left after the name means the rest of it is computed.
	_, end := sqlChain(tokens, at)
	if len(name) == 0 || end < len(tokens) && (tokens[end].punct(".") || tokens[end].punct("%")) {
		// The name is computed: it could be any.
		f.shifted = true
		return
	}
	routine := kind == "function" || kind == "procedure" || kind == "aggregate"
	if len(name) > 1 {
		schema := sqlFold(name[len(name)-2])
		temporary = temporary || schema == "temp" || strings.HasPrefix(schema, "pg_temp") || sqlFold(name[0]) == "tempdb"
	}
	f.declare(routine, sqlDecl{
		name: name, at: sqlPosition{f.path, tokens[at].line, tokens[at].col}, temporary: temporary,
		dependent: kind != "table",
		usable:    depth == 0 && plain && len(name) <= maxSQLNameParts && (kind == "table" || kind == "view" || kind == "function"),
	})
}

func (f *sqlFile) drop(tokens []sqlToken, i, depth int) {
	j := sqlSkip(tokens, i+1, "temporary", "temp", "materialized", "foreign", "virtual", "external")
	if j >= len(tokens) {
		return
	}
	switch strings.ToLower(tokens[j].text) {
	case "schema", "database", "owned":
		f.catalog.off = true
		return
	case "user":
		// With CASCADE, Oracle drops everything the user owns.
		f.catalog.off = f.catalog.off || slices.ContainsFunc(tokens[j+1:min(j+6, len(tokens))], func(t sqlToken) bool { return t.word("cascade") })
		return
	case "table", "view", "function", "procedure", "synonym", "aggregate", "routine", "sequence":
	default:
		return
	}
	j = sqlSkip(tokens, j+1, "if", "exists", "concurrently")
	found := false
	// Every following word is taken as a listed name.
	for ; j < len(tokens) && !tokens[j].word("create") && !tokens[j].word("drop"); j++ {
		if tokens[j].punct("%") {
			f.shifted = true
			f.catalog.off = f.catalog.off || depth > 0
		}
		if t := tokens[j]; t.kind == sqlWord || t.kind == sqlQuoted {
			f.remove(sqlName{{t.text, t.kind == sqlQuoted}})
			found = true
		}
	}
	// The name is added when the text runs.
	if depth > 0 && (!found || tokens[len(tokens)-1].punct(".")) {
		f.catalog.off = true
	}
}

func (f *sqlFile) alter(tokens []sqlToken, i int) {
	j := sqlSkip(tokens, i+1, "materialized", "foreign")
	if j >= len(tokens) {
		return
	}
	kind := strings.ToLower(tokens[j].text)
	switch kind {
	case "schema", "database":
		f.shifted = true
		moved := false
		for _, t := range tokens[j+1 : sqlSegment(tokens, j+1)] {
			switch {
			case t.word("rename"):
				f.catalog.off = true
			case t.word("transfer"):
				moved = true
			case moved && (t.kind == sqlWord || t.kind == sqlQuoted):
				f.remove(sqlName{{t.text, t.kind == sqlQuoted}})
			}
		}
		return
	case "session":
		f.shifted = true
		return
	case "table", "view", "function", "procedure", "synonym", "routine", "sequence":
	default:
		return
	}
	j = sqlSkip(tokens, j+1, "if", "exists", "only")
	name, end := sqlChain(tokens, j)
	end = min(end, len(tokens))
	rest := tokens[end:sqlSegment(tokens, end)]
	changed, swapped, renamedTo := false, false, sqlName(nil)
	for k, t := range rest {
		switch {
		case t.word("rename"):
			// Columns and constraints may be renamed without moving the object.
			if k+1 >= len(rest) || slices.ContainsFunc([]string{"column", "constraint", "index", "key", "partition", "value", "attribute", "trigger"}, rest[k+1].word) {
				break
			}
			changed = true
			to := k + 1
			if rest[to].word("to") || rest[to].word("as") {
				to++
			}
			renamedTo, _ = sqlChain(rest, to)
		case !swapped && (t.word("swap") || t.word("exchange")):
			changed, swapped = true, true
			for _, other := range rest[k+1:] {
				if other.kind == sqlWord || other.kind == sqlQuoted {
					f.remove(sqlName{{other.text, other.kind == sqlQuoted}})
				}
			}
		case t.word("set") && k+1 < len(rest) && rest[k+1].word("schema"):
			changed = true
		case (kind == "view" || kind == "function" || kind == "procedure") && (t.word("as") || t.word("returns") || t.word("begin")):
			changed = true // Redefinition.
		}
	}
	if !changed {
		return
	}
	if len(name) == 0 {
		f.shifted = true
		return
	}
	f.remove(name)
	if len(renamedTo) > 0 {
		f.remove(renamedTo)
	}
}

// resolve returns the declaration an occurrence in use.path certainly names.
func (c *sqlCatalog) resolve(at sqlPosition, use sqlUse) (sqlDecl, bool) {
	groups := c.relations
	if use.routine {
		groups = c.routines
		if len(use.name) == 1 && !use.name[0].quoted && sqlBuiltins[use.name.last()] {
			return sqlDecl{}, false
		}
	}
	group := groups[use.name.last()]
	if c.off || group == nil || group.removed {
		return sqlDecl{}, false
	}
	candidate := 0
	if len(use.name) == 1 {
		if len(group.decls) != 1 {
			return sqlDecl{}, false
		}
	} else {
		matches := group.schemas[sqlSchema(use.name)]
		// A bare declaration may be in the same schema.
		if len(matches) != 1 || len(group.schemas[""]) != 0 {
			return sqlDecl{}, false
		}
		candidate = matches[0]
	}
	decl := group.decls[candidate]
	if !decl.usable || c.cascaded && decl.dependent || !sqlSame(use.name, decl.name) {
		return sqlDecl{}, false
	}
	if decl.temporary && (decl.at.path != at.path || at.line < decl.at.line || at.line == decl.at.line && at.column < decl.at.column) {
		return sqlDecl{}, false
	}
	return decl, true
}

func (i *Index) resolveSQL(ctx context.Context) error {
	symbols := make(map[sqlPosition]Symbol)
	for _, symbol := range i.symbols {
		if symbol.Language == "sql" {
			symbols[sqlPosition{symbol.Path, symbol.Line, symbol.Column}] = symbol
		}
	}
	for n := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := &i.references[n]
		at := sqlPosition{ref.Path, ref.Line, ref.Column}
		use, ok := i.sql.uses[at]
		// An Oracle-routed file has occurrences only if PostgreSQL took it.
		if !ok || use.routine != (ref.Kind == "call") || path.Ext(ref.Path) != ".sql" ||
			i.sql.oracle[ref.Path] && !i.sql.postgres[ref.Path] {
			continue
		}
		decl, ok := i.sql.resolve(at, use)
		if !ok {
			continue
		}
		if symbol, ok := symbols[decl.at]; ok && (symbol.Kind == "function") == use.routine {
			ref.sqlTarget = &symbol
		}
	}
	return nil
}

// sqlFunctionSymbols reports the functions a parsed .sql file creates, which
// the tree extraction does not.
func sqlFunctionSymbols(name string, source []byte) []Symbol {
	tokens, _, _ := sqlLex(string(source))
	var symbols []Symbol
	for i, t := range tokens {
		if !t.word("create") {
			continue
		}
		kind, declared, at, _, _ := sqlCreation(tokens, i)
		if kind != "function" || len(declared) == 0 || len(declared) > maxSQLNameParts {
			continue
		}
		parts := make([]string, len(declared))
		for n, part := range declared {
			parts[n] = part.text
		}
		if full := strings.Join(parts, "."); len(full) <= 256 {
			end := at
			for end < len(tokens)-1 && tokens[end].text != ";" {
				end++
			}
			symbols = append(symbols, Symbol{
				StartLine: tokens[i].line,
				EndLine:   tokens[end].line,
				Location:  Location{Path: name, Line: tokens[at].line, Column: tokens[at].col},
				Name:      full, Kind: "function", Language: "sql",
			})
		}
	}
	return symbols
}

// sqlReserved lists keywords that are never read as aliases or alias owners.
var sqlReserved = sqlWords(`add all alter and any apply array as asc begin between by case cast check
collate column connect constraint create cross current cursor declare default delete desc distinct drop
else end escape except exec execute exists explain fetch for foreign from full function grant group having
if ignore in index inner insert intersect into is join key language lateral left like limit merge minus
natural not null offset on only or order outer over partition primary procedure references return returns
revoke right rollback select set show table temp temporary then to trigger truncate union unique update use
using values view when where window with without returning replace recursive materialized first last next
prior nulls filter within lock of off no do start commit transaction each row before after instead`)

// sqlBuiltins lists unqualified function names some dialect already provides.
var sqlBuiltins = sqlWords(`abs acos add_months age any_value array array_agg array_length ascii asin atan
atan2 avg bit_and bit_or bit_length bool_and bool_or btrim cardinality cast ceil ceiling char char_length
character_length charindex chr coalesce concat concat_ws contains convert corr cos cot count covar_pop
covar_samp cume_dist curdate current_date current_time current_timestamp currval curtime date date_add
date_format date_part date_sub date_trunc dateadd datediff datename datepart datetime day dayname
dayofmonth dayofweek dayofyear decode degrees dense_rank div encode every exists exp extract first_value
floor format from_unixtime gen_random_uuid generate_series generate_subscripts getdate getutcdate
glob greatest group_concat grouping hex hour if ifnull iif initcap instr isnull json json_agg
json_array json_build_array json_build_object json_extract json_object json_object_agg jsonb_agg
jsonb_build_array jsonb_build_object jsonb_set julianday lag last_day last_insert_id
last_insert_rowid last_value lastval lead least left len length like listagg ln localtime localtimestamp
locate log log10 log2 lower lpad ltrim make_date max md5 median min minute mod month monthname
months_between newid nextval now nth_value ntile nullif nvl nvl2 octet_length overlay
percent_rank percentile_cont percentile_disc pi position power printf quarter quote quote_ident
quote_literal quote_nullable radians rand random randomblob range rank regexp_like regexp_matches
regexp_replace regexp_split_to_table repeat replace reverse right round row row_number row_to_json rpad
rtrim scope_identity second set_config current_setting setval sha1 sha2 sha256 sign sin soundex space
split_part sqrt stddev stddev_pop stddev_samp str str_to_date strftime string_agg string_to_array
stuff substr substring sum sys_guid sysdate systimestamp tan time timestamp to_char to_date to_json
to_jsonb to_number to_timestamp total translate trim trunc truncate try_cast try_convert typeof unnest
upper user uuid uuid_generate_v4 values var_pop var_samp variance week weekday xmlagg year zeroblob
in not and or over filter within values using select from where lateral all any some table`)

func sqlWords(list string) map[string]bool {
	words := make(map[string]bool)
	for _, word := range strings.Fields(list) {
		words[word] = true
	}
	return words
}

// sqlPostgres reports a dollar-quoted body after AS or a PostgreSQL LANGUAGE,
// neither of which PL/SQL writes.
func sqlPostgres(source []byte) bool {
	tokens, _, _ := sqlLex(string(source))
	for i := 1; i < len(tokens); i++ {
		t, previous := tokens[i], tokens[i-1]
		if t.dollar && previous.word("as") {
			return true
		}
		language := strings.Trim(strings.ToLower(t.text), "'")
		if previous.word("language") && (language == "sql" || language == "plpgsql") {
			return true
		}
	}
	return false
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
