# Local source index

The index powers the optional [STDIO code tools](../../README.md#local-code-navigation-over-stdio).
It extracts source positions, declarations and syntactic calls without running
repository code or requiring language runtimes.

| Language | Files | Extracted declarations |
| --- | --- | --- |
| Go | `.go` | Functions, methods, package-level types and values |
| Java | `.java` | Classes, interfaces, enums, records, constructors, methods and named variables |
| JavaScript | `.js`, `.mjs`, `.cjs`, `.jsx` | Classes, functions, methods, named variables and variable-bound functions |
| TypeScript | `.ts`, `.mts`, `.cts`, `.tsx` | JavaScript declaration kinds, interfaces, enums and type aliases |
| Bash | `.sh`, `.bash` | Functions and statically named command invocations |
| PowerShell | `.ps1`, `.psm1` | Functions and statically named command invocations |
| Python | `.py`, `.pyi` | Classes and functions |
| SQL | `.sql` | Tables, views, function calls and directly named sources in `FROM` |
| Oracle PL/SQL | `.plsql`, `.pls`, `.pks`, `.pkb`, `.prc`, `.fnc`, `.trg` | Packages, procedures, functions, triggers and named calls |

Reference and call entries may include a `target` declaration with its
relative path, 1-based line and byte column, name, language and kind.

- **Go:** a package is a directory plus its package clause, and a destination
  needs one declaration with that name; duplicates, for example one per build
  tag, stay unresolved. Build constraints are compared, not evaluated: a
  declaration in a file with a `//go:build` or `+build` line, or a GOOS or
  GOARCH filename suffix, is a destination only for uses in a file with the same
  constraint as written, even when another spelling is equivalent. It still
  counts as a declaration of that name. Methods declared through an alias
  receiver count as methods of the aliased type. `f()` targets a top-level function of the same package
  when `f` is not locally bound. `alias.F()` targets an exported function of a
  package in the caller's own module, found through the nearest `go.mod`; the
  default import name comes from the package clause. `x.M()` targets the method
  declared on the named type of `x`, when `x` is a receiver, parameter, result,
  `var x T`, `x := T{}` or `x := &T{}`, or is bound by `:=` to a result of a
  package-level function, here or in an imported package of the module, or of a
  method of such a variable (up to four such steps), whose signature writes that
  type. `x.a.b.M()` follows
  named struct fields, up to eight, from such an `x`; embedded and promoted
  members stay unresolved, as do unexported fields of another package. Named type uses are listed as `type`
  references and target the type declaration under the same rules. A file with a
  dot import gets no destinations for unqualified names. Test files are visible
  only to tests of their directory. Files with parse errors have no
  destinations, neither from them nor to them, and an omitted Go file disables
  destinations into its directory.
  These stay unresolved: `replace`, `go.work`, vendor, `testdata` imports,
  external modules and other modules of the repository; package-level variables
  as receivers; interface, type-parameter, alias-typed, promoted and embedded
  methods; types inferred from calls on a field, interface or other expression,
  function values or conversions,
  `var x = T{}` or `var x = f()`, range and type switch
  variables; method expressions, function values, conversions and other receiver
  expressions such as `list[0].M()`. No Go toolchain, module download or
  `go/packages` is used.
- **Python:** destinations exist only for `.py` files; `.pyi` stubs are never
  destinations. `f()` targets the single top-level `def` of the module when no
  enclosing scope binds `f` otherwise. `from m import f [as g]`,
  `import m [as n]`, their relative forms and `from x import f` re-exports in a
  package `__init__.py` are followed, to `m.f()` and `f()` calls, from module
  level or a function's own imports. Absolute imports name exactly one module
  under the repository root or `src/`; standard-library names are never followed
  through an absolute import, nor is a script's import that a sibling file would
  shadow. A binding must be unique, unconditional and undecorated, and module
  level code must run it before the call. A submodule is reached through an
  attribute only after an `import` of it, and a name that is both a package
  attribute and a submodule is unresolved.
  `C()` targets a module-level class, and `C.m()`, `self.m()` and `cls.m()` the
  method declared in that class body; `staticmethod` and `classmethod` methods
  count, and `self` calls inside a `property` are followed. `self` and `cls` must
  be the first parameter of an undecorated (or `property`) and a `classmethod`
  method respectively, never rebound. `x.m()` is followed when `x` is a
  parameter or variable annotated with a plain or dotted class name, or bound
  exactly once, unconditionally, by `x = C()`. Plain and dotted annotations are
  listed as `type` references and target the class they name. No runtime
  dispatch is claimed.
  These stay unresolved: inherited methods; classes that are decorated,
  conditional, nested, local or redefined; classes with keyword arguments such as
  `metaclass`, computed or generic bases, or a base that is neither a plain
  builtin exception or `object` nor a repository class without those traits;
  `C()` and `x = C()` when the class or a base defines `__new__`; methods of a
  class with `__getattr__`, `__getattribute__`, computed `setattr`, or a base
  defining `__init_subclass__`; methods assigned or `setattr` through `self`,
  `cls` or any other object, reassigned in the class body, duplicated,
  conditional or otherwise decorated, including properties themselves;
  `Optional`, union, generic and string annotations, annotated parameters with a
  default, `*args` and `**kwargs`; receivers tested with `isinstance`,
  `issubclass`, `type()`, `__class__` or `match`; longer receivers such as
  `self.a.m()`, variables imported from another module, and forward references to
  a class defined later.
  Also unresolved: redefinition or reassignment, `global` and `nonlocal`
  rebinding, and third-party modules. A function or method name assigned or
  `setattr` on any receiver other than the enclosing method's `self` or `cls`,
  anywhere in the repository, has no destination. A file that uses `exec`,
  `eval`, `globals`, `locals`, `vars`, `__dict__`, `__path__`, `sys.modules`,
  assigns `__class__` or has a star import, or that has syntax errors, gets no
  destinations from it or into it; nor does an import reach into a module that
  defines `__getattr__`. `sys.path` changes, packaging path configuration and
  patching done at run time by other means are not detected.
  `__setattr__`, `__delattr__` and names assigned from them or from `setattr`
  patch like `setattr`. Assigning any `__new__` anywhere leaves every `C()`
  unresolved. A builtin name that the module defines or imports after the
  calling code has no destination. Helpers that receive the object or the name
  as parameters, such as `def inst(o, n): setattr(o, n, g)`, and `setattr`
  passed as a value are **not** followed: a destination can be reported for an
  attribute they replace. The same holds for `setattr` with a computed name
  through an alias of an instance.
- **Bash:** a command targets the only function of that name among the files
  that can share a shell with the caller: its file, every indexed file that
  sources it, and all that those source. The definition must be a top-level
  statement, and in effect at the call: earlier in the file or loaded by an
  earlier top-level `source` or `.`; for a call inside a function body, defined
  or loaded before that outermost function, or before the first top-level command
  that could run one (a function of the repository, a computed command name,
  `trap`, `mapfile`, `readarray`, `time`, `coproc` or a `source` whose files do
  so). Sourced paths are literal relative paths, taken from the sourcing file's
  directory or the repository root when only one of them has a file, or are
  rooted at `$(dirname "$0")`, `$(dirname "${BASH_SOURCE[0]}")` or
  `${BASH_SOURCE%/*}`.
  These stay unresolved: a name defined twice in those files, even by the
  overriding file; conditional, loop, `&&`/`||`, subshell, pipeline, background,
  nested and compound definitions; calls before the definition; `unset -f` or
  `unset` of the name; builtins and keywords; external commands, names with `/`,
  and commands passed to `command`, `builtin`, `exec`, `env`, `sudo` or `xargs`.
  A whole group of files gets no destinations when one of them uses `eval`,
  `alias`, a computed `unset`, code in a `trap` handler, `command` or `builtin`
  `command`,
  `builtin`, `time` or `coproc` running `eval`, `alias`, `unset`, `source`,
  `enable`, a brace group or a computed word, an ANSI-C quoted command word, a
  line continuation that may split a word, redefines `cd`, `trap`, `source` and the
  like, has a syntax error, or sources a path that cannot be identified
  (variable, absolute, missing, extensionless, hidden, `vendor` or
  `node_modules`, `$0` in a file that is itself sourced, a literal relative path
  when a file sharing the shell may run `cd`, `pushd` or `popd`, or a `$0` or
  `BASH_SOURCE` path that such a change may precede), or when more than 256 files are involved. A call
  inside a function body is also unresolved when any file with such an
  unidentified source defines the name. An unquoted heredoc that runs commands counts as a command that could run a
  function. Not detected: redefinition by scripts
  outside the index (including extensionless ones), by an `eval`, `source`
  or `cd` run through a variable, or by functions exported in the environment; `PATH`
  lookup of a sourced name without `/`; and a changed working directory set by a
  caller.
- **PowerShell:** names compare without case. A command targets the only
  function or filter of that name among the files that can share a session with
  the caller: its file, every script that dot-sources it (a `.psm1` has its own
  scope, so its importers do not count), and all that those load. The definition
  must be a top-level statement and in effect at the call, under the same order
  rules as Bash. Loads are top-level `.` of a `.ps1` or `Import-Module`/`ipmo`
  of a `.psm1`, with a path rooted at `$PSScriptRoot`, or starting with `.\`,
  `./`, `..\` or `../` and taken from the script's directory or the repository
  root when only one of them has a file. The path must match the file's spelling
  exactly, with no other file differing only in case. A module passes on all its
  functions and those it dot-sources, or the literal names of
  `Export-ModuleMember`.
  These stay unresolved: calls inside a script block, unless it is run by `&` or
  `.`, or is an argument of `ForEach-Object`, `Where-Object` or `Invoke-Command`
  without `-Parallel`, a computer, a session or other unlisted parameters (so
  blocks for jobs, `pwsh -Command`, event actions, `.GetNewClosure()` and blocks
  held in variables abstain); every file with a `--%` that ends its line;
  a name defined twice in those files; conditional, loop,
  `try`, script block and nested definitions; workflows and calls inside them or
  inside class methods; calls before the definition; a name that any indexed
  file makes an alias (`Set-Alias`, `New-Alias`, `sal`, `nal`, `[Alias()]`) or
  defines with a scope qualifier (`function global:f`); built-in aliases and
  keywords; `&` and `.` with strings, variables or expressions; nested modules;
  a module export that is computed, conditional or a partial wildcard;
  `Import-Module` with `-Prefix`, `-Function` or other filtering parameters,
  by module name, of a manifest, or of several modules; `using module` and
  `#requires -Modules`; and module functions when a file sharing the session
  also imports a module by name or another indexed file defines the same name. A whole group of files gets no destinations
  when one of them uses `Invoke-Expression`/`iex`, `Import-Alias`, `New-Module`,
  `Remove-Module`, the `function:` or `alias:` drives (including
  `$function:f =`), script blocks built from text, `$ExecutionContext` or
  session state, assigns `$PSScriptRoot`, computes an alias name, has a syntax
  error, or loads a path that cannot be identified (variable, `Join-Path`,
  absolute, bare, missing, hidden, `vendor`, or a literal relative path when a
  connected file changes location), or when more than 256 files are involved.
  The grammar reports errors for some valid code, which therefore gets no
  destinations: an unquoted `$PSScriptRoot/x.ps1` (forward slash), an unquoted
  `$PSScriptRoot\x.psm1` argument, named blocks such as `process` and `end` on
  one line, a `switch` with `default` after another clause, `.ForEach({ })`,
  and command names that begin with `class` or `enum`.
  Quoting the path avoids the first two. Not detected:
  redefinition by scripts or modules outside the index, profiles, aliases from
  external modules, a function or alias drive named through a variable, and code
  run through a computed command.
- **Java:** exact non-static imports of indexed top-level types and
  no-argument, unqualified or `this` calls to a unique private method in
  the same top-level class, when that class has no explicit superclass
  or implemented interfaces. An explicit no-argument `this.run()` can
  also identify a unique non-private instance declaration in that class
  when its receiver and spelling are unambiguous. The destination is the
  source declaration, not the implementation selected at runtime.
  A no-argument call such as `Tools.run()` can
  also target a unique public static method on an indexed public class
  identified by an explicit import or in the caller's named package.
  Comments alone do not count as arguments or parameters. Qualified
  calls require classes without explicit inheritance and no potential
  shadowing, overloads, static or wildcard imports. Simple `new Widget()`
  expressions are indexed as calls and can resolve to an explicit,
  unique public no-argument constructor on an eligible non-abstract
  class. Implicit or overloaded constructors, explicit constructor type
  arguments, and anonymous allocations have no target. Simple named field,
  interface constant, parameter, local variable and method return types
  are indexed as type references. Uses in supported top-level class
  scopes can resolve to a unique indexed public top-level type.
  Java identifier-ignorable characters also disable these type targets.
  Explicit `this.field` references can resolve to a unique instance field
  in the same top-level class without explicit inheritance. Java Unicode
  escapes or identifier-ignorable characters in the file disable field
  targets without removing the occurrences.
  These cross-file rules abstain if the snapshot contains a Java module
  descriptor, Java Unicode escape spellings, or an omitted
  Java file. DBridge analyzes the indexed source only: it does not load
  a classpath, generate sources, run a build, or infer runtime dispatch.
- **JavaScript:** named imports (including aliases) from explicit relative
  `.js`, `.mjs` or `.jsx` paths to directly exported named functions, and
  their direct identifier calls when no possible shadowing is detected.
  In `.js` and `.jsx` importers, ESM specifiers without a recognized
  extension, including directory ones such as `./pkg`, follow the bundler
  convention: they resolve only when exactly one `.js`, `.mjs` or `.jsx` file
  or `index` file matches and no other file (exact name, `.cjs`, `.json`,
  TypeScript, native addon or `package.json`) could be chosen instead. `.mjs`
  importers require extensions, as do `require` calls.
  Reading an imported binding as a value (an argument, property value,
  assigned value, returned value, member object or JSX expression) keeps the
  destination; other non-call uses are still treated as possible shadowing.
  Direct exports include top-level `export const` bindings initialized by
  an arrow function or a function expression when the module proves a
  unique binding without indirect exports. Single-expression parentheses
  around a function initializer also work for local and exported bindings;
  sequences and conditional expressions are not resolved. Attributed named imports keep
  their syntactic references but have no resolved target. A relative
  default import, including `import {default as name}`, can resolve a
  uniquely declared named `export default function`. Anonymous default
  functions and default expressions have no target.
  Direct identifier calls to top-level function declarations and local
  `const` function bindings in the same JavaScript file can resolve without
  an import. Mutable and nested variable bindings are not resolved. Local
  resolution abstains on possible shadowing, escaped bindings, `with`, or `eval`.
  Direct `api.send()` calls through `import * as api from "./module.js"`
  can also resolve a unique directly exported named function when the
  namespace binding is unambiguous and the import has no attributes.
  Explicit re-exports such as `export {send as deliver} from "./io.mjs"`
  can be followed through modules to the original function, including modules
  with direct declarations whose outward names are known. A direct export and
  a re-export with the same outward name leave that name unresolved. Duplicate
  aliases and cycles do not get a re-export target. A sole bare
  `export * from "./module.mjs"` can forward named exports through a chain
  of such modules, but never forwards `default`. Bare relative wildcards can
  coexist with explicit exports whose names are known. Explicit names take
  precedence even if they have no function target. The wildcard occurrence
  has no single target. `export * as api from "./module.mjs"` also
  coexists with disjoint named and wildcard exports. Plain calls such as
  `api.io.send()` can follow nested namespace exports through unshadowed
  named or namespace imports. Explicit relative aliases and unreserved
  names from wildcard exports can forward those namespaces.
  Every intermediate member must identify a proven namespace; ordinary
  objects, computed members, and optional chains do not qualify.
  A module with several bare wildcards can resolve a named export when its
  reachable branches prove exactly one origin. Unknown branches and distinct
  competing origins, including nonfunctions, leave the name unresolved.
  An explicit slot in a branch stops wildcard lookup there. An explicit alias
  is followed to its binding, including through further wildcard merges, and
  branches agree when they reach the same function declaration or the same
  module namespace. An unproven alias, or an alias cycle, keeps the merged
  name unresolved. A local list such as `export {send as deliver}` can
  also target a unique top-level function declaration, a top-level `const`
  function binding, or a supported explicit relative named/default import.
  Export references use the outward name and do not create duplicate
  declaration symbols.
  In `.cjs` files, a top-level `const api = require("./module.cjs")` can
  resolve direct `api.member()` calls to a uniquely declared module-level
  function assigned with `exports.member = name` or
  `module.exports.member = name`. A single `module.exports = {send, flush: work}`
  object literal can also export declared functions using plain shorthand
  or renamed fields. Mixed writes, computed fields, spreads, and methods
  in the export object are not resolved. Plain destructured const bindings such
  as `const {send: deliver} = require("./module.cjs")` also resolve direct
  `deliver()` calls. Other uses of the same module object or unclassified
  require paths make this capture uncertain. Default values, rest, nested or computed patterns
  are not resolved. Dynamic or shadowed bindings, mutable
  export objects, and extensionless requires are not resolved.
  Package imports and optional, computed or dynamic namespace calls
  are not resolved. A target identifies the static binding, not a guarantee of
  the runtime function value.

  `new Widget()` and `new api.Widget()` are indexed as calls whose target is
  the class declaration: an unshadowed top-level class in the same file, or one
  reached through the ESM imports and re-exports above, including a named
  `export default class Widget`. Anonymous `export default class {}` has no
  target. `Widget.make()` targets the single `static` method declared in that
  class body, and `this.run()` the single method of the same staticness in the
  enclosing class, from a method body or arrow functions inside it. Inherited
  methods are not looked up, and no runtime dispatch is claimed. A class or
  method has no target when its binding is shadowed or reassigned, the class or
  a member is decorated, a computed, string or numeric member name exists, a
  method is duplicated or shares its name with a field or accessor, or the
  declaring file (for `this`, `prototype` and the class name) or the calling
  file may assign the member, including through `Object.assign` and similar
  helpers. Replacements made through another alias or from a third file are not
  detected. `.cjs` classes are not resolved.

  Resolution is source-only and needs no Node, linter or language server.
  These stay unresolved: methods on an instance held in a variable or on an
  object literal, inherited and `super` methods, calls through a callback
  parameter or a dynamic `import()`, package specifiers, bundler path
  aliases, a bare `.` or `..` specifier, anonymous default classes and
  CommonJS classes.
- **TypeScript:** `.ts`, `.tsx`, `.mts` and `.cts` files follow the JavaScript
  ESM rules above for local functions, named, default and namespace imports,
  re-exports and wildcards, `new`, static methods and `this.method()`.
  Specifiers must be relative and name exactly one
  TypeScript source: an explicit TypeScript extension; `.js`, `.jsx`, `.mjs`
  or `.cjs` standing for the source that emits it; or, from `.ts` and `.tsx`
  files, an extensionless or directory specifier. A competing JavaScript or
  declaration file leaves it unresolved. `tsconfig` paths and `baseUrl`,
  packages and imports between JavaScript and TypeScript are not followed.
  Named type uses (annotations, `extends`, `implements`) are listed as `type`
  references and target the unique top-level interface, type alias, class or
  enum in the file, or one reached through relative imports, `import * as`
  names, named re-exports and wildcards, including type-only ones. A class
  base is also a value read, so type-only paths do not count for it.
  `x.method()` targets the method declared on the class that `x` states: a
  bare or `namespace.Class` annotation on a parameter, `const` or `let`; a
  `const x = new C()`; or `this.field.method()` with a parameter property or
  annotated field. Inherited methods are not looked up.
  Also unresolved: overloads, names merged by a namespace, enum or same-named
  class and interface, `declare` and `.d.ts` declarations, calls and type uses
  inside namespaces and ambient modules, type-only imports and exports used as
  values, calls through `export type *`, `export =`, `import x = require()`,
  abstract classes, and files with syntax errors. A type name also bound by a
  type parameter, `infer`, a mapped key or a nested declaration has no target
  anywhere in that file. A receiver has no target when its type is a union,
  intersection, array, generic, interface or inferred; the parameter is
  optional; the call uses `?.`; the variable is reassigned, shadowed or passed
  to an unclassified position; or the file assigns a member with the method's
  name. A receiver or `this.field` tested with `instanceof`, or whose
  `constructor` is read, anywhere in the outermost enclosing function has no
  target there, and neither has `this` in a method that declares a `this:`
  parameter. Narrowing by type predicates, `in` or discriminant properties is
  not detected, nor is declaration merging from another file.

SQL destinations apply to `.sql` files. A directly named `FROM` source gets the
single `CREATE TABLE` or `CREATE VIEW` of that name among all SQL and PL/SQL
files, and a function call gets the single `CREATE FUNCTION` of its name; such
functions are also listed as symbols. Unquoted names ignore case, quoted names
are exact, and both sides must be quoted alike. A qualified name matches only
the same qualifiers; an unqualified name needs one declaration in any schema.
These stay unresolved:

- views, functions and inherited or partition tables once any statement drops
  with `CASCADE`; temporary schemas (`temp`, `pg_temp`, `tempdb`) count as
  temporary;
- more than one declaration of the name, including `OR REPLACE`, materialized or
  virtual tables, synonyms, `SELECT INTO`, procedures and SQL held in literals;
  a qualified name also when an unqualified declaration shares it;
- names that any file drops, renames or redefines with `ALTER`; `DROP SCHEMA`,
  `DROP DATABASE`, `DROP USER ... CASCADE`, `sp_rename`, a dynamic `DROP`,
  `ALTER` or `RENAME` whose text is concatenated or formatted, or an omitted SQL file (too large or not a
  regular file) disables every SQL destination;
- CTE and alias names in the same statement, temporary objects from another file
  or used before their declaration, database links and built-in function names;
- everything in a file that uses `search_path`, `SET SCHEMA`, `USE`, `ATTACH`,
  `DETACH`, `ALTER SESSION`, computed object names, `#`, backslashes outside
  literals, `\'`, `/*!` or nested comments, or unterminated literals, and its
  declarations are no destination for other files (`pg_dump` output sets
  `search_path`, so it gets none);
- PL/SQL files, including `.sql` files routed to the Oracle parser, which follow
  the rules below instead.

The SQL grammar records only some `FROM` sources (joins and many subqueries are
missing) and rejects some statements; only recorded occurrences get destinations.
A computed name in a `CREATE` disables only its own file, so objects that dynamic
SQL creates elsewhere are unknown, as are those created by non-SQL sources.
Dynamic SQL built in variables before it is executed is not followed. Drops and
renames written after `--` without a space count, because MySQL may run them.
A `.sql` file starting like a PL/SQL unit that the Oracle parser rejects is read
as PostgreSQL when it has `AS $$` or `LANGUAGE sql|plpgsql`.

PL/SQL destinations apply to calls written in files the Oracle parser accepts.
A standalone call gets the single `CREATE PROCEDURE` or `CREATE FUNCTION` of its
name. `pkg.member` and `schema.pkg.member` get the member of the package body, or
of the specification when the repository has no body; from outside the package a
member must be in the specification when there is one. An unqualified call in a
package gets a member of that package first, and reaches a standalone only when
both its specification and body are parsed. Names follow the SQL quoting rules.
Uniqueness counts every SQL and PL/SQL file, parsed or not. These stay
unresolved:

- overloads, specification and body parameters that are not written alike,
  repeated packages or standalones, and private members used before they are
  declared;
- names that the calling statement or the package specification also uses other
  than as a call: variables, parameters, collections, records, types, cursors,
  columns, aliases and local or nested subprograms. This applies to the whole
  statement, so a sibling's variable also hides the name;
- built-in names, `DBMS_`, `UTL_` and `APEX_` packages, `SYS` and `STANDARD`,
  synonyms, object types and calls inside type bodies, database links, bind
  variables and SQL held in literals;
- a qualifier that is both a schema and a package, or a schema other than the one
  declared;
- dropped or renamed names; a `DROP` completed at run time disables every
  destination;
- files with conditional compilation, `CURRENT_SCHEMA` or any construct listed
  above that changes how SQL files read, such as hints (`/*+`) or `#`; wrapped
  and rejected files are no destination, and they still count as declarations.
  The pinned grammar rejects some valid code, such as `END package.member`.

Unresolved references retain their source location and have no `target`.
Queries use exact, case-sensitive spelling. The index retains no source text.

The non-Go adapters use embedded Go parsers and grammars. A `.sql` file
that begins with an obvious procedural Oracle header is routed to the Oracle
parser; use a dedicated extension for mixed or prefixed Oracle scripts. See
[third-party notices](../../THIRD_PARTY_NOTICES.md).

Build with `-tags gotreesitter_no_copyleft` to enable the non-Go adapters.
The documented Wails build and the desktop build scripts supply this tag.
Untagged builds deliberately omit the optional grammar runtime and index only Go.

Run the parser fixtures with
`go test -tags gotreesitter_no_copyleft ./backend/codeintel`.
Per-file parser limits, oversized sources and Oracle syntax errors are reported
through `SkippedSources` without discarding healthy files.

Each STDIO process keeps one in-memory cache for its approved worktree.
Queries still walk and read supported files, so edits with unchanged size
or timestamps are detected. Only changed or new files and previous omissions
need parsing again; deleted files disappear from the refreshed results.
