# Local source index

The index is an internal DBridge backend; it is not exposed by MCP yet. It
extracts source positions, declarations and syntactic calls without running
repository code or requiring language runtimes.

| Language | Files | Extracted declarations |
| --- | --- | --- |
| Go | `.go` | Functions, methods, package-level types and values |
| Java | `.java` | Classes, interfaces, enums, records, constructors, methods and named variables |
| JavaScript | `.js`, `.mjs`, `.cjs`, `.jsx` | Classes, functions, methods, named variables and variable-bound functions |

A call such as `gateway.send()` is returned as a syntactic occurrence:
its receiver and target are not type-resolved. Computed or complex receivers
may be omitted. The index does not retain full source text.

Java and JavaScript use standalone grammars linked into the Go binary. See
[third-party notices](../../THIRD_PARTY_NOTICES.md).

Build with `-tags gotreesitter_no_copyleft` to enable Java and JavaScript.
The documented Wails build and the desktop build scripts supply this tag.
Untagged builds deliberately omit the optional grammar runtime and index only Go.

Run the parser fixtures with
`go test -tags gotreesitter_no_copyleft ./backend/codeintel`.
When a parser or file size limit is reached, the snapshot still includes
healthy files and reports omitted source paths through `SkippedSources`.
