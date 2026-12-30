//go:build gotreesitter_no_copyleft

package codeintel

import (
	"bytes"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type treeResolver struct {
	treeSource
	dialect, javaPackage     string
	javaOwners               map[string]javaOwnerCandidate
	javaLocalMemberUncertain bool
	imports                  map[string]declarationKey
	jsNamespaces             map[string]jsNamespace
	jsCommonJS               bool
	jsCommonJSFunctions      map[string]uint32
	jsExportBindingCounts    map[string]int
	jsHoisted                jsHoistedBindings
	jsReexports              map[uint32]Reference
	jsClosedExports          *jsStarReservation
	jsLocalExportNames       map[string]bool
	jsDefaultFunction        uint32
	jsDefaultImports         map[string]uint32
	jsClasses                *jsClassFacts
	locals                   map[string]jsLocalFunction
	blocked                  map[string]bool
	importRefs               map[uint32]Reference
	dynamic                  bool
	typeScript               *tsFacts     // Nil for Java and JavaScript.
	tsTypes                  *tsTypeFacts // Set with typeScript.
}

func (t treeSource) scopeResolver(root *ts.Node, dialect string) *treeResolver {
	if root.HasError() || (dialect != "java" && dialect != "javascript" && dialect != "typescript") {
		return nil
	}
	r := &treeResolver{treeSource: t, dialect: dialect}
	if dialect == "typescript" {
		if tsDeclarationFile(t.path) {
			return nil
		}
		dialect, r.dialect = "javascript", "javascript"
		r.typeScript = t.tsCollectFacts(root)
	}
	if dialect == "javascript" {
		if path.Ext(t.path) == ".cjs" {
			r.jsCommonJS = true
			r.jsNamespaces = t.jsCommonJSImports(root)
			r.jsReexports, r.jsCommonJSFunctions = t.jsCommonJSExports(root)
			return r
		}
		r.locals = t.jsLocalFunctions(root)
		r.jsClasses = t.jsCollectClassFacts(root)
		r.jsNamespaces = t.jsNamespaceImports(root)
		r.jsHoisted = t.jsHoistedVarBindings(root)
		var provenExportSlots bool
		r.jsReexports, provenExportSlots, r.jsClosedExports = t.jsExportAliases(root)
		if r.jsClosedExports == nil && len(r.jsReexports) == 0 {
			r.jsClosedExports = t.jsDirectExportCatalog(root)
		}
		r.jsExportBindingCounts = t.jsTopLevelBindingCounts(root, false, provenExportSlots)
		if provenExportSlots {
			// Newly admitted mixed const exports must also exclude var
			// bindings hoisted from module-level blocks.
			for name := range r.jsExportBindingCounts {
				if r.jsHoisted.mayBind(name) {
					delete(r.jsExportBindingCounts, name)
				}
			}
		}
		r.jsDefaultFunction = t.jsDefaultFunctionOffset(root, r.jsHoisted)
	}
	for i := 0; i < root.ChildCount(); i++ {
		n := root.Child(i)
		switch {
		case dialect == "java" && t.kind(n) == "package_declaration":
			r.javaPackage = t.javaPath(n)
		case dialect == "javascript" && t.kind(n) == "import_statement":
			r.bindImports(n)
		}
	}
	if dialect == "java" {
		r.javaOwners = t.javaReceiverOwners(root, r.javaPackage)
		r.javaLocalMemberUncertain = bytes.Contains(t.source, []byte(`\u`)) || bytes.IndexFunc(t.source, javaIdentifierIgnorable) >= 0
	} else {
		r.bindJSLocalExports()
	}
	if r.typeScript != nil {
		r.tsTypes = r.tsCollectTypes(root)
	}
	return r
}

func (t treeSource) kind(n *ts.Node) string {
	if n == nil {
		return ""
	}
	return n.Type(t.lang)
}

func (t treeSource) direct(n *ts.Node, kind string) *ts.Node {
	for i := 0; n != nil && i < n.ChildCount(); i++ {
		if child := n.Child(i); t.kind(child) == kind {
			return child
		}
	}
	return nil
}

func (r *treeResolver) declaration(n *ts.Node, symbol *Symbol) {
	if id := r.field(n, "name"); r.tsTypes != nil && id != nil && r.tsTypes.names[id.StartByte()] && symbol.Kind != "method" {
		symbol.tsType = true
	}
	if r.dialect == "javascript" {
		if r.jsCommonJS {
			id := r.field(n, "name")
			if offset, ok := r.jsCommonJSFunctions[symbol.Name]; ok && id != nil && id.StartByte() == offset {
				symbol.key = declarationKey{jsCommonJSLocal, r.path, symbol.Name}
				symbol.eligible, symbol.jsReexportable = true, true
			}
			return
		}
		if r.typeScript != nil && symbol.Kind != "method" && r.typeScript.tainted[symbol.Name] {
			return
		}
		if symbol.Kind == "class" || symbol.Kind == "method" {
			r.jsClassDeclaration(n, symbol)
			return
		}
		symbol.jsLocalExport = r.jsIsLocalExport(n, *symbol)
		if r.jsDirectFunctionExport(n, symbol.Kind) &&
			(r.kind(n) != "variable_declarator" || r.jsExportBindingCounts[symbol.Name] == 1) {
			symbol.key = declarationKey{"js-export", r.path, symbol.Name}
			symbol.eligible = true
			symbol.jsReexportable = r.jsExportBindingCounts[symbol.Name] == 1 && !r.jsHoisted.mayBind(symbol.Name)
		} else if r.kind(n) == "function_declaration" || (r.kind(n) == "variable_declarator" && symbol.Kind == "function") {
			id := r.field(n, "name")
			if r.jsDefaultFunction != 0 && id != nil && id.StartByte() == r.jsDefaultFunction {
				symbol.jsDefaultExport = true
			}
			local := r.locals[symbol.Name]
			if id != nil && local.key.domain != "" && id.StartByte() == local.nameOffset {
				symbol.key, symbol.eligible = local.key, true
			}
		}
		return
	}
	r.markJavaField(n, symbol)
	if r.kind(n.Parent()) == "program" && r.javaPackage != "" {
		switch r.kind(n) {
		case "class_declaration", "enum_declaration", "record_declaration", "interface_declaration", "annotation_type_declaration":
			symbol.key = declarationKey{"java-type", r.javaPackage + "." + symbol.Name, ""}
			symbol.eligible = true
			symbol.javaPublicType = r.direct(r.direct(n, "modifiers"), "public") != nil
			if r.javaTopLevelClass(n) && symbol.javaPublicType {
				symbol.javaStaticScope = r.javaClassScope(n)
			}
		}
	}
	if r.kind(n) == "constructor_declaration" && r.kind(n.Parent()) == "class_body" {
		if owner := r.javaOwner(n); owner != nil && symbol.Name == r.identifier(r.field(owner, "name")) {
			symbol.key = declarationKey{"java-constructor", r.javaClassScope(owner), symbol.Name}
			symbol.eligible = r.javaEmptyList(r.field(n, "parameters")) &&
				r.direct(r.direct(n, "modifiers"), "public") != nil &&
				r.direct(r.direct(owner, "modifiers"), "abstract") == nil
		}
	}
	if r.kind(n) == "method_declaration" && r.kind(n.Parent()) == "class_body" {
		if owner := r.javaOwner(n); owner != nil {
			symbol.key = declarationKey{"java-method", r.javaClassScope(owner), symbol.Name}
			params, modifiers := r.field(n, "parameters"), r.direct(n, "modifiers")
			noParams := r.javaEmptyList(params)
			private := r.direct(modifiers, "private") != nil
			symbol.eligible = noParams && private
			static := r.direct(modifiers, "static") != nil
			symbol.javaStaticMethod = noParams && r.direct(modifiers, "public") != nil && static
			// A declared receiver is metadata, not an invocation parameter.
			symbol.javaInstanceMethod = !private && !static && (noParams || r.javaListEmptyExcept(params, "receiver_parameter"))
		}
	}
}

func (r *treeResolver) javaClassScope(owner *ts.Node) string {
	return r.path + ":" + strconv.FormatUint(uint64(owner.StartByte()), 10)
}

func (r *treeResolver) javaTopLevelClass(n *ts.Node) bool {
	return r.kind(n) == "class_declaration" && r.kind(n.Parent()) == "program" &&
		r.direct(n, "superclass") == nil && r.direct(n, "super_interfaces") == nil
}

func (r *treeResolver) javaOwner(n *ts.Node) *ts.Node {
	for p, depth := n.Parent(), 0; p != nil && depth < 64; p, depth = p.Parent(), depth+1 {
		switch r.kind(p) {
		case "class_body":
			owner := p.Parent()
			if r.javaTopLevelClass(owner) {
				return owner
			}
			return nil
		case "enum_body", "interface_body":
			return nil
		}
	}
	return nil
}

func (r *treeResolver) call(n *ts.Node, ref *Reference) {
	if r.tsTypes != nil && r.kind(n) == "call_expression" {
		if use, ok := r.tsTypes.calls[n.StartByte()]; ok {
			ref.ts = &use
		}
	}
	if r.dialect == "javascript" {
		if r.typeScript != nil && r.typeScript.scoped(n) {
			return
		}
		if r.kind(n) == "new_expression" {
			r.jsConstruct(n, ref)
			return
		}
		if fun := r.field(n, "function"); r.kind(fun) == "identifier" {
			if r.jsCommonJS {
				if binding := r.jsNamespaces[ref.Name]; binding.exported != "" && r.direct(n, "optional_chain") == nil {
					ref.key = declarationKey{jsCommonJSExport, binding.module, binding.exported}
				}
				return
			}
			ref.key = r.imports[ref.Name]
			if ref.key.domain == "" {
				ref.key = r.locals[ref.Name].key
			}
		} else if len(r.jsNamespaces) != 0 {
			if object, member := r.jsNamespaceCallee(n, !r.jsCommonJS); object != nil {
				if binding, ok := r.jsNamespaces[r.identifier(object)]; ok {
					if r.jsCommonJS {
						if binding.exported == "" {
							ref.key = declarationKey{jsCommonJSExport, binding.module, member}
						}
					} else {
						ref.key = jsSlotKey(binding, member)
					}
				}
			}
		}
		if !r.jsCommonJS {
			r.jsMethodCall(n, ref)
		}
		return
	}
	if r.kind(n) == "object_creation_expression" {
		if owner := r.javaOwners[ref.Name].forUse(javaConstructorUse); owner != "" && r.javaOwner(n) != nil &&
			r.javaEmptyList(r.field(n, "arguments")) && r.direct(n, "class_body") == nil && r.direct(n, "type_arguments") == nil {
			ref.key = declarationKey{javaConstructorCall, owner, ref.Name}
		}
		return
	}
	receiver, args := r.field(n, "object"), r.field(n, "arguments")
	if args == nil {
		return
	}
	method := r.identifier(r.field(n, "name"))
	if receiver == nil || r.kind(receiver) == "this" {
		if owner := r.javaOwner(n); owner != nil && r.javaEmptyList(args) {
			domain := "java-method"
			if receiver != nil && !r.javaLocalMemberUncertain && r.javaInstanceContext(n, owner) {
				domain = javaExplicitMethodCall
			}
			ref.key = declarationKey{domain, r.javaClassScope(owner), method}
		}
	} else if r.kind(receiver) == "identifier" && r.javaEmptyList(args) {
		if owner := r.javaOwners[r.identifier(receiver)].forUse(javaStaticUse); owner != "" && r.javaOwner(n) != nil {
			ref.key = declarationKey{javaStaticCall, owner, method}
		}
	}
}

func (t treeSource) javaPath(n *ts.Node) string {
	id := t.direct(n, "scoped_identifier")
	if id == nil {
		return t.identifier(t.direct(n, "identifier"))
	}
	if id.EndByte()-id.StartByte() > 4096 {
		return ""
	}

	// The grammar nests the scope on the left. Read only identifier
	// fields: comments between a name and its separator are AST extras.
	var parts []string
	for t.kind(id) == "scoped_identifier" {
		name := t.identifier(t.field(id, "name"))
		if name == "" {
			return ""
		}
		parts = append(parts, name)
		id = t.field(id, "scope")
	}
	base := t.identifier(id)
	if base == "" {
		return ""
	}
	parts = append(parts, base)
	slices.Reverse(parts)
	return strings.Join(parts, ".")
}

func (r *treeResolver) observe(n *ts.Node, refs *[]Reference) {
	if r.dialect == "java" {
		if r.kind(n) == "import_declaration" && r.direct(n, "static") == nil && r.direct(n, "asterisk") == nil {
			if id, name := r.direct(n, "scoped_identifier"), r.javaPath(n); id != nil && name != "" {
				*refs = append(*refs, Reference{Location: r.location(id), Name: name, Kind: "import", key: declarationKey{"java-type", name, ""}})
			}
		} else if r.kind(n) == "field_access" {
			r.javaFieldReference(n, refs)
		} else if r.javaDirectTypeUse(n) {
			if name := r.identifier(n); name != "" {
				ref := Reference{Location: r.location(n), Name: name, Kind: "type"}
				if owner := r.javaOwners[name].forUse(javaTypeUse); owner != "" && r.javaOwner(n) != nil {
					ref.key = declarationKey{javaTypeReference, owner, ""}
				}
				*refs = append(*refs, ref)
			}
		}
		return
	}
	if r.tsTypes != nil {
		if r.kind(n) == "program" {
			*refs = append(*refs, Reference{Location: Location{Path: r.path}, Kind: tsModuleKind, tsModule: r.tsTypes.module})
		} else if use, ok := r.tsTypes.uses[n]; ok {
			name := n.Text(r.source)
			if use.name != "" {
				name = use.name
			}
			*refs = append(*refs, Reference{Location: r.location(n), Name: name, Kind: "type", ts: &use})
		}
	}
	if r.jsClosedExports != nil && r.kind(n) == "program" {
		// Keep module facts with the cached extraction without exposing
		// them as syntactic reference occurrences.
		*refs = append(*refs, Reference{Location: Location{Path: r.path},
			Kind: jsDirectExportCatalogKind, jsStarReserved: r.jsClosedExports})
	}
	if len(r.jsReexports) == 0 && len(r.imports) == 0 {
		return
	}
	kind := r.kind(n)
	commonJSExport := r.jsCommonJS && (kind == "assignment_expression" ||
		kind == "pair" || kind == "shorthand_property_identifier")
	if kind == "export_specifier" || kind == "export_statement" || commonJSExport {
		if ref, ok := r.jsReexports[n.StartByte()]; ok {
			// TypeScript reports only the occurrences it already had.
			ref.hidden = r.typeScript != nil
			*refs = append(*refs, ref)
		}
	}
	if len(r.imports) == 0 {
		return
	}
	if kind == "import_specifier" && len(r.jsDefaultImports) > 0 {
		id := r.field(n, "alias")
		if id == nil {
			id = r.field(n, "name")
		}
		name := r.identifier(id)
		if offset, ok := r.jsDefaultImports[name]; ok && offset != n.StartByte() {
			r.blocked[name] = true
		}
	}
	if kind == "import_specifier" || (kind == "identifier" && r.kind(n.Parent()) == "import_clause") {
		if ref, ok := r.importRefs[n.StartByte()]; ok && r.typeScript == nil {
			*refs = append(*refs, ref)
		}
	}
	if kind == "with_statement" {
		r.dynamic = true
	}
	if kind = r.jsBindingKind(n, n.Parent()); kind != "identifier" && kind != "shorthand_property_identifier_pattern" {
		return
	}
	name := n.Text(r.source)
	// Escapes can make distinct spellings name the same lexical binding.
	if strings.ContainsRune(name, '\\') {
		r.dynamic = true
	}
	if r.imports[name].domain == "" {
		return
	}
	parent := n.Parent()
	_, defaultImport := r.importRefs[n.StartByte()]
	if r.kind(parent) == "import_specifier" || (r.kind(parent) == "import_clause" && defaultImport) || (r.kind(parent) == "call_expression" && sameSpan(r.field(parent, "function"), n)) {
		return
	}
	// An ESM import binding is immutable, so reading it as a value cannot change
	// what its calls reach.
	if r.imports[name].domain == "js-export" && r.jsValueRead(n) {
		return
	}
	if r.typeScript != nil && r.tsHeritageRead(n) {
		return
	}
	// Treat any other use as a possible shadowing binding. Conservative but
	// scope-safe for parameters, destructuring, local declarations and catches.
	r.blocked[name] = true
}

// jsValueRead lists positions that can never declare or assign a binding.
// Any other position stays unclassified.
func (r *treeResolver) jsValueRead(n *ts.Node) bool {
	return r.jsValueReadAt(n, n.Parent(), r.jsLiteralIsValue)
}

func (t treeSource) jsValueReadAt(n, parent *ts.Node, literalIsValue func(*ts.Node) bool) bool {
	switch t.kind(parent) {
	case "new_expression":
		return sameSpan(t.field(parent, "constructor"), n)
	case "arguments", "return_statement", "binary_expression", "ternary_expression", "jsx_expression":
		return true
	case "variable_declarator":
		return sameSpan(t.field(parent, "value"), n)
	case "assignment_expression":
		return sameSpan(t.field(parent, "right"), n)
	case "member_expression":
		return sameSpan(t.field(parent, "object"), n)
	case "array":
		return literalIsValue(parent)
	case "pair":
		return sameSpan(t.field(parent, "value"), n) && literalIsValue(parent)
	}
	return false
}

// jsLiteralIsValue reports whether the outermost enclosing literal is used as a
// value. Destructuring targets can parse as literals, so its position decides.
func (r *treeResolver) jsLiteralIsValue(n *ts.Node) bool {
	for {
		parent := n.Parent()
		switch r.kind(parent) {
		case "object", "array", "pair":
			n = parent
		case "arguments", "return_statement":
			return true
		case "variable_declarator":
			return sameSpan(r.field(parent, "value"), n)
		case "assignment_expression":
			return sameSpan(r.field(parent, "right"), n)
		default:
			return false
		}
	}
}

func sameSpan(a, b *ts.Node) bool {
	return a != nil && b != nil && a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte()
}

func (r *treeResolver) finish(refs []Reference) {
	for i := range refs {
		// Escaped spellings, eval and with leave receivers and bases unproven.
		if r.dynamic && refs[i].ts != nil && refs[i].ts.kind != tsTypeUse {
			refs[i].ts = &tsUse{kind: refs[i].ts.kind}
		}
		if refs[i].Kind != "call" {
			continue
		}
		// A shadowed import also hides the class read through it.
		root, _, _ := strings.Cut(refs[i].Name, ".")
		if r.dynamic || r.blocked[root] {
			refs[i].jsClass = declarationKey{}
			if refs[i].jsUse == jsConstructUse {
				refs[i].key = declarationKey{}
			}
		}
		if r.dynamic || r.blocked[refs[i].Name] {
			refs[i].key = declarationKey{}
		}
	}
}

func (t treeSource) jsDirectFunctionExport(n *ts.Node, kind string) bool {
	if kind != "function" || path.Ext(t.path) == ".cjs" {
		return false
	}
	statement := n.Parent()
	switch t.kind(n) {
	case "function_declaration":
	case "variable_declarator":
		if t.kind(statement) != "lexical_declaration" || t.direct(statement, "const") == nil ||
			t.kind(t.field(n, "name")) != "identifier" {
			return false
		}
		statement = statement.Parent()
	default:
		return false
	}
	return t.kind(statement) == "export_statement" && t.kind(statement.Parent()) == "program" &&
		t.direct(statement, "default") == nil
}

func (r treeSource) jsImportModule(n *ts.Node) string {
	if path.Ext(r.path) == ".cjs" {
		return ""
	}
	return r.jsRelativeModulePath(r.field(n, "source"), false)
}

func (r treeSource) jsRelativeModulePath(source *ts.Node, commonJS bool) string {
	if source == nil || source.EndByte()-source.StartByte() > 4096 {
		return ""
	}
	raw := source.Text(r.source)
	if len(raw) < 3 || raw[0] != raw[len(raw)-1] || (raw[0] != '\'' && raw[0] != '"') {
		return ""
	}
	module := raw[1 : len(raw)-1]
	if (!strings.HasPrefix(module, "./") && !strings.HasPrefix(module, "../")) || strings.ContainsAny(module, "\\?#%") {
		return ""
	}
	// Check the raw final segment, before Join removes directory syntax.
	var pending, directory string
	typeScript := !commonJS && tsSourceFile(r.path)
	switch extension := path.Ext(module); {
	case typeScript && tsSourceFile(module):
	case typeScript && (extension == ".js" || extension == ".jsx" || extension == ".mjs" || extension == ".cjs"):
		pending = tsPendingSpecifier
	default:
		switch extension {
		case ".cjs":
			if !commonJS {
				return ""
			}
		case ".js", ".mjs", ".jsx":
			if commonJS {
				return ""
			}
		default:
			// Bundlers complete these from .js and .jsx importers. Native ESM,
			// which .mjs always uses, and require do not get that here.
			if ext := path.Ext(r.path); commonJS || (ext != ".js" && ext != ".jsx" && ext != ".ts" && ext != ".tsx") {
				return ""
			}
			pending = jsPendingSpecifier
			if typeScript {
				pending = tsPendingSpecifier
			}
			// A final slash or dot segment names a directory, never a file.
			if last := module[strings.LastIndexByte(module, '/')+1:]; last == "" || last == "." || last == ".." {
				directory = "/"
			}
		}
	}
	module = path.Join(path.Dir(r.path), module)
	if !fs.ValidPath(module) {
		return ""
	}
	return pending + module + directory
}

func (r *treeResolver) bindImports(n *ts.Node) {
	module := r.jsImportModule(n)
	if module == "" || r.typeOnly(n) {
		return
	}
	attributed := r.direct(n, "import_attribute") != nil
	clause := r.direct(n, "import_clause")
	if id := r.direct(clause, "identifier"); id != nil {
		r.recordJSImport(id, id, module, "default", attributed)
	}
	list := r.direct(clause, "named_imports")
	for i := 0; list != nil && i < list.ChildCount(); i++ {
		spec := list.Child(i)
		if r.kind(spec) != "import_specifier" || r.typeOnly(spec) {
			continue
		}
		id, remote := r.jsNamedImportBinding(spec)
		r.recordJSImport(spec, id, module, remote, attributed)
	}
}

func (t treeSource) jsNamedImportBinding(spec *ts.Node) (*ts.Node, string) {
	source := t.field(spec, "name")
	id := t.field(spec, "alias")
	if id == nil {
		id = source
	}
	return id, t.jsModuleExportName(source)
}

func (r *treeResolver) recordJSImport(binding, id *ts.Node, module, remote string, attributed bool) {
	local := r.identifier(id)
	if remote == "" || local == "" || strings.ContainsRune(remote, '\\') || strings.ContainsRune(local, '\\') {
		return
	}
	if r.imports == nil {
		r.imports, r.blocked = make(map[string]declarationKey), make(map[string]bool)
		r.importRefs = make(map[uint32]Reference)
	}
	if remote == "default" {
		if r.jsDefaultImports == nil {
			r.jsDefaultImports = make(map[string]uint32)
		}
		// Named-list defaults are import specifiers themselves; do not
		// mistake their own occurrence for an unindexed competing alias.
		r.jsDefaultImports[local] = binding.StartByte()
	}
	var key declarationKey
	if !attributed {
		key = declarationKey{"js-export", module, remote}
	}
	_, exists := r.imports[local]
	if exists || attributed {
		r.blocked[local] = true
	}
	if !exists {
		r.imports[local] = key
	}
	r.importRefs[binding.StartByte()] = Reference{Location: r.location(id), Name: local, Kind: "import", key: key}
}
