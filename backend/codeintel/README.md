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

A call such as `gateway.send()` is returned as a syntactic occurrence:
its receiver and target are not type-resolved. Computed or complex receivers
may be omitted. Queries use exact, case-sensitive spelling. The index does not retain full source text.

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
