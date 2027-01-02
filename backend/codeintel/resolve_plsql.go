package codeintel

import (
	"context"
	"slices"
	"strings"
)

// PL/SQL destinations combine two readings. A lexical one of every SQL file,
// parsed or not, decides whether a name is unique and still exists. The parse
// tree of each accepted file says what a declaration contains and where calls
// are written. A destination needs both to agree.

// plsqlModuleKind carries the parsed declarations of one file.
const plsqlModuleKind = "plsql-module"

type plUnitKind uint8

const (
	plOtherUnit   plUnitKind = iota // Standalone, trigger, block or statement.
	plPackageUnit                   // Package specification or body.
	plTypeUnit                      // Object type methods shadow other names.
)

// plUnit is one top-level statement.
type plUnit struct {
	kind plUnitKind
	name sqlName // The package or standalone name, possibly qualified.
	// shadow holds the names used here other than as a call or a qualifier,
	// and the local subprograms: variables, types, cursors, aliases and so on.
	shadow map[string]bool
}

type plUse struct {
	chain  sqlName
	unit   *plUnit
	module *plModule // Set only on the module reference.
}

// plMember aggregates the declarations of one name in one package side.
type plMember struct {
	name          sqlPart
	specs, bodies int
	signature     string
	differ        bool        // Overloads, or specification and body disagree.
	first, body   sqlPosition // First declaration and implementation.
}

type plPackage struct {
	body    bool
	name    sqlName
	at      sqlPosition
	unit    *plUnit
	members map[string]*plMember
}

type plModule struct {
	packages []*plPackage
	// subprograms counts the parsed procedures and functions of each name.
	subprograms map[string]int
}

type plCreation struct {
	kind        string // procedure, function, package, package body, synonym or type.
	name        sqlName
	first, last sqlPosition
}

// plCatalog is the lexical reading.
type plCatalog struct {
	creations map[string][]plCreation
	removed   map[string]bool
	// keywords counts `PROCEDURE name` and `FUNCTION name` by file.
	keywords map[string]map[string]int
	unusable map[string]bool // Files whose text may not mean what it says.
	off      bool
}

func (c *plCatalog) scan(path, source string, shifted bool) {
	if c.creations == nil {
		c.creations = map[string][]plCreation{}
		c.removed = map[string]bool{}
		c.keywords = map[string]map[string]int{}
		c.unusable = map[string]bool{}
	}
	trimmed, bom := strings.CutPrefix(source, "\ufeff")
	tokens, _, _ := sqlLex(trimmed)
	if bom {
		for n := range tokens {
			if tokens[n].line == 1 {
				tokens[n].col += 3
			}
		}
	}
	c.unusable[path] = c.unusable[path] || shifted
	c.keywords[path] = map[string]int{}
	c.read(path, tokens, 0)
	if rest, found := plWithoutClientQuotes(trimmed); found {
		// Read again without those lines so nothing after them stays hidden.
		c.unusable[path] = true
		tokens, _, _ = sqlLex(rest)
		c.read(path, tokens, 0)
	}
}

// plWithoutClientQuotes blanks SQL*Plus HOST, !, PROMPT and REMARK lines that
// open a quote or comment they do not close.
func plWithoutClientQuotes(source string) (string, bool) {
	lines, found := strings.Split(source, "\n"), false
	for n, line := range lines {
		command := strings.ToLower(strings.TrimSpace(line))
		if !strings.HasPrefix(command, "!") {
			word, _, _ := strings.Cut(command, " ")
			switch word {
			case "ho", "host", "pro", "prompt", "rem", "remark":
			default:
				continue
			}
		}
		if strings.Count(line, "'")%2 != 0 || strings.Count(line, `"`)%2 != 0 ||
			strings.Count(line, "/*") != strings.Count(line, "*/") {
			lines[n], found = "", true
		}
	}
	return strings.Join(lines, "\n"), found
}

func (c *plCatalog) read(path string, tokens []sqlToken, depth int) {
	for i, t := range tokens {
		var next, previous sqlToken
		if i+1 < len(tokens) {
			next = tokens[i+1]
		}
		if i > 0 {
			previous = tokens[i-1]
		}
		switch {
		case t.kind == sqlString:
			if depth < maxSQLDynamic {
				inner, _, _ := sqlLex(t.text)
				c.read(path, inner, depth+1)
			}
		case t.punct("$") && (next.word("if") || next.word("elsif") || next.word("else") || next.word("error")):
			c.unusable[path] = true
		case t.word("current_schema"):
			c.unusable[path] = true
		case t.word("create"):
			c.create(path, tokens, i)
		case t.word("drop"):
			c.drop(tokens, i, depth)
		case depth == 0 && (t.word("procedure") || t.word("function")):
			if previous.word("end") || previous.word("drop") || previous.word("alter") || previous.word("on") {
				continue
			}
			if name, _ := sqlChain(tokens, i+1); len(name) > 0 {
				c.keywords[path][name.last()]++
			}
		}
	}
}

func (c *plCatalog) create(path string, tokens []sqlToken, i int) {
	j := sqlSkip(tokens, i+1, "or", "replace", "and", "resolve", "compile", "noforce", "force", "editionable", "noneditionable", "public")
	if j >= len(tokens) {
		return
	}
	kind := strings.ToLower(tokens[j].text)
	switch kind {
	case "procedure", "function", "synonym":
		j++
	case "package", "type":
		j++
		if j < len(tokens) && tokens[j].word("body") {
			if kind == "type" {
				return // The type itself declares the name.
			}
			kind, j = "package body", j+1
		}
	default:
		return
	}
	j = sqlSkip(tokens, j, "if", "not", "exists")
	name, end := sqlChain(tokens, j)
	if len(name) == 0 || end < len(tokens) && (tokens[end].punct(".") || tokens[end].punct("%")) {
		c.unusable[path] = true // The name is computed.
		return
	}
	last := end - 1
	c.creations[name.last()] = append(c.creations[name.last()], plCreation{
		kind: kind, name: name,
		first: sqlPosition{path, tokens[j].line, tokens[j].col},
		last:  sqlPosition{path, tokens[last].line, tokens[last].col},
	})
}

func (c *plCatalog) drop(tokens []sqlToken, i, depth int) {
	j := i + 1
	if j >= len(tokens) {
		c.off = c.off || depth > 0 // The kind is added when the text runs.
		return
	}
	switch strings.ToLower(tokens[j].text) {
	case "package", "type", "procedure", "function", "synonym":
	default:
		return
	}
	j = sqlSkip(tokens, j+1, "body", "if", "exists")
	name, end := sqlChain(tokens, j)
	if len(name) == 0 || end < len(tokens) && tokens[end].punct(".") {
		c.off = c.off || depth > 0
		return
	}
	c.removed[name.last()] = true
}

// plsqlBuiltins extends the SQL ones with names PL/SQL provides.
var plsqlBuiltins = sqlWords(`raise_application_error sqlcode sqlerrm empty_blob empty_clob to_blob to_clob
to_nclob to_char to_nchar rawtohex hextoraw bitand mod remainder regexp_substr regexp_instr regexp_count
sys_context userenv numtodsinterval numtoyminterval to_dsinterval to_yminterval from_tz tz_offset
dbtimezone sessiontimezone current_date vsize dump ora_hash standard_hash chartorowid rowidtochar
lengthb substrb instrb nchr unistr asciistr compose decompose soundex treat value ref deref cursor
nanvl to_binary_float to_binary_double to_timestamp_tz next_day new_time sys_extract_utc scn_to_timestamp
timestamp_to_scn exists count delete extend trim first last prior next limit multiset collect set
nls_upper nls_lower nls_initcap nlssort nls_charset_id nls_charset_name nls_charset_decl_len
nls_collation_id nls_collation_name collation sinh cosh tanh bfilename substr2 substr4 substrc instr2 instr4
instrc length2 length4 lengthc to_single_byte to_multi_byte uid rowidtonchar rawtonhex to_lob reftohex
make_ref empty lnnvl sys_connect_by_path powermultiset width_bucket ratio_to_report grouping_id group_id
cube rollup presentv presentnnv previous iteration_number cv validate_conversion approx_count_distinct
bit_and_agg checksum kurtosis skewness sys_dburigen sys_typeid sys_xmlagg sys_xmlgen xmlcdata xmlcomment
xmlconcat xmlpi xmlroot xmlpatch xmltransform xmlexists xmltable existsnode extractvalue updatexml deletexml
insertxmlbefore insertchildxml appendchildxml json_table json_exists inserting updating deleting
ora_dst_affected ora_dst_convert ora_dst_error ora_invoking_user ora_invoking_userid ora_login_user
ora_sysevent ora_database_name ora_instance_num ora_dict_obj_name ora_dict_obj_owner ora_dict_obj_type
ora_server_error ora_is_servererror
xmltype xmlelement xmlforest xmlserialize xmlquery xmlcast json_value json_query anydata anytype`)

// plSupplied reports a qualifier or name of an Oracle-supplied package.
func plSupplied(chain sqlName) bool {
	for n, part := range chain {
		name := sqlFold(part)
		if strings.HasPrefix(name, "dbms_") || strings.HasPrefix(name, "utl_") || strings.HasPrefix(name, "apex_") ||
			n == 0 && len(chain) > 1 && (name == "sys" || name == "standard" || name == "htp" || name == "htf") {
			return true
		}
	}
	return false
}

type plResolver struct {
	sql      *sqlCatalog
	symbols  map[sqlPosition]Symbol
	packages map[sqlPosition]*plPackage
	modules  map[string]*plModule
}

func sqlQualifier(name sqlName) sqlName { return name[:len(name)-1] }

// plSameQualifier requires the same schema, written or not.
func plSameQualifier(a, b sqlName) bool { return len(a) == len(b) && sqlSame(a, b) }

// plOtherSchema reports a caller and a declaration in different schemas.
func plOtherSchema(unit *plUnit, declared sqlName) bool {
	return len(declared) > 1 && len(unit.name) > 1 && !plSameQualifier(sqlQualifier(unit.name), sqlQualifier(declared))
}

// sound reports that both readings of name agree in a file.
func (r *plResolver) sound(path, name string) bool {
	module := r.modules[path]
	return module != nil && !r.sql.pl.unusable[path] && r.sql.pl.keywords[path][name] == module.subprograms[name]
}

func (r *plResolver) gone(name string) bool {
	for _, group := range []*sqlGroup{r.sql.relations[name], r.sql.routines[name]} {
		if group != nil && group.removed {
			return true
		}
	}
	return r.sql.pl.removed[name]
}

func (r *plResolver) symbol(at sqlPosition, name string) (Symbol, bool) {
	symbol, ok := r.symbols[at]
	ok = ok && (symbol.Kind == "procedure" || symbol.Kind == "function") && r.sound(at.path, name)
	return symbol, ok
}

func (r *plResolver) standalone(use *plUse) (Symbol, bool) {
	written := use.chain[len(use.chain)-1]
	name := sqlFold(written)
	creations := r.sql.pl.creations[name]
	if len(creations) != 1 || r.gone(name) {
		return Symbol{}, false
	}
	decl := creations[0]
	if decl.kind != "procedure" && decl.kind != "function" || !sqlSame(sqlName{written}, decl.name[len(decl.name)-1:]) {
		return Symbol{}, false
	}
	if len(use.chain) > 1 {
		if !plSameQualifier(sqlQualifier(use.chain), sqlQualifier(decl.name)) {
			return Symbol{}, false
		}
	} else if plOtherSchema(use.unit, decl.name) {
		return Symbol{}, false
	}
	return r.symbol(decl.first, name)
}

// pkg returns the specification and body of the one package of that name.
// A declared but unparsed side makes the package unknown.
func (r *plResolver) pkg(written sqlPart) (spec, body *plPackage, ok bool) {
	name := sqlFold(written)
	if r.gone(name) {
		return nil, nil, false
	}
	var qualifier sqlName
	for n, decl := range r.sql.pl.creations[name] {
		if decl.kind != "package" && decl.kind != "package body" ||
			!sqlSame(sqlName{written}, decl.name[len(decl.name)-1:]) ||
			n > 0 && !plSameQualifier(qualifier, sqlQualifier(decl.name)) {
			return nil, nil, false
		}
		qualifier = sqlQualifier(decl.name)
		parsed := r.packages[decl.first]
		if parsed == nil {
			parsed = r.packages[decl.last]
		}
		side := &spec
		if decl.kind == "package body" {
			side = &body
		}
		if parsed == nil || *side != nil || parsed.body != (decl.kind == "package body") || r.sql.pl.unusable[decl.first.path] {
			return nil, nil, false
		}
		*side = parsed
	}
	return spec, body, spec != nil || body != nil
}

// member resolves the last part of the chain inside a package.
func (r *plResolver) member(use *plUse, at sqlPosition, spec, body *plPackage, inside bool) (Symbol, bool) {
	written := use.chain[len(use.chain)-1]
	name := sqlFold(written)
	var public, private *plMember
	if spec != nil {
		public = spec.members[name]
	}
	if body != nil {
		private = body.members[name]
	}
	found := private
	switch {
	case public != nil && (public.specs != 1 || public.differ || !sqlSame(sqlName{written}, sqlName{public.name})):
		return Symbol{}, false
	case spec != nil && public == nil && !inside:
		return Symbol{}, false
	case body == nil:
		if public == nil {
			return Symbol{}, false
		}
		return r.symbol(public.first, name)
	case found == nil || found.bodies != 1 || found.specs > 1 || found.differ ||
		!sqlSame(sqlName{written}, sqlName{found.name}):
		return Symbol{}, false
	case public != nil && public.signature != found.signature:
		return Symbol{}, false
	case public == nil && inside && (at.line < found.first.line || at.line == found.first.line && at.column < found.first.column):
		return Symbol{}, false // Not yet declared here.
	}
	return r.symbol(found.body, name)
}

func (r *plResolver) resolve(at sqlPosition, use *plUse) (Symbol, bool) {
	chain, unit := use.chain, use.unit
	if len(chain) == 0 || len(chain) > maxSQLNameParts || unit.kind == plTypeUnit || plSupplied(chain) ||
		unit.shadow[sqlFold(chain[0])] || !r.sound(at.path, chain.last()) {
		return Symbol{}, false
	}
	var own sqlPart
	if unit.kind == plPackageUnit && len(unit.name) > 0 {
		own = unit.name[len(unit.name)-1]
	}
	// The own specification declares objects that look like qualifiers.
	if own.text != "" && len(chain) > 1 {
		spec, _, ok := r.pkg(own)
		if !ok || spec != nil && spec.unit.shadow[sqlFold(chain[0])] ||
			spec == nil && sqlFold(chain[0]) != sqlFold(own) {
			return Symbol{}, false
		}
	}
	// enter resolves a package member, checking names the package declares.
	enter := func(written sqlPart, qualifier sqlName) (Symbol, bool) {
		spec, body, ok := r.pkg(written)
		if !ok {
			return Symbol{}, false
		}
		declared := spec
		if declared == nil {
			declared = body
		}
		inside := own.text != "" && sqlSame(sqlName{own}, sqlName{written})
		if len(qualifier) > 0 && !plSameQualifier(qualifier, sqlQualifier(declared.name)) ||
			len(qualifier) == 0 && plOtherSchema(unit, declared.name) ||
			inside && spec != nil && spec.unit.shadow[chain.last()] {
			return Symbol{}, false
		}
		return r.member(use, at, spec, body, inside)
	}
	switch len(chain) {
	case 1:
		if sqlBuiltins[chain.last()] && !chain[0].quoted || plsqlBuiltins[chain.last()] && !chain[0].quoted {
			return Symbol{}, false
		}
		if own.text == "" {
			return r.standalone(use)
		}
		spec, body, ok := r.pkg(own)
		if !ok || spec != nil && spec.unit.shadow[chain.last()] {
			return Symbol{}, false
		}
		if spec != nil && spec.members[chain.last()] != nil || body != nil && body.members[chain.last()] != nil {
			return r.member(use, at, spec, body, true)
		}
		// An unseen specification may declare the name.
		if spec == nil || body == nil {
			return Symbol{}, false
		}
		return r.standalone(use)
	case 2:
		// So many declarations are ambiguous; this also bounds the search.
		if len(r.sql.pl.creations[sqlFold(chain[0])]) > maxSQLChain || len(r.sql.pl.creations[chain.last()]) > maxSQLChain {
			return Symbol{}, false
		}
		isPackage := slices.ContainsFunc(r.sql.pl.creations[sqlFold(chain[0])], func(c plCreation) bool {
			return c.kind == "package" || c.kind == "package body"
		})
		inSchema := slices.ContainsFunc(r.sql.pl.creations[chain.last()], func(c plCreation) bool {
			return len(c.name) > 1 && sqlFold(c.name[len(c.name)-2]) == sqlFold(chain[0])
		})
		switch {
		case isPackage && inSchema:
			return Symbol{}, false
		case isPackage:
			return enter(chain[0], nil)
		}
		return r.standalone(use)
	}
	return enter(chain[1], chain[:1])
}

func (i *Index) resolvePLSQL(ctx context.Context) error {
	if i.sql.off || i.sql.pl.off || len(i.plModules) == 0 {
		return nil
	}
	r := &plResolver{sql: &i.sql, symbols: map[sqlPosition]Symbol{}, packages: map[sqlPosition]*plPackage{}, modules: i.plModules}
	for _, symbol := range i.symbols {
		if symbol.Language == "plsql" {
			r.symbols[sqlPosition{symbol.Path, symbol.Line, symbol.Column}] = symbol
		}
	}
	for _, module := range i.plModules {
		for _, pkg := range module.packages {
			r.packages[pkg.at] = pkg
		}
	}
	for n := range i.references {
		if err := ctx.Err(); err != nil {
			return err
		}
		ref := &i.references[n]
		if ref.pl == nil {
			continue
		}
		if symbol, ok := r.resolve(sqlPosition{ref.Path, ref.Line, ref.Column}, ref.pl); ok {
			ref.plTarget = &symbol
		}
	}
	return nil
}
