# feat(codeintel): follow Go struct fields to method destinations

Resolves Go method calls made through struct fields (`x.a.b.M()`), which previously had no destination and cut call paths, and raises the Oracle parse budget.

## Behavior changes

- A call through a chain of struct fields (up to 8) gets a destination when the source proves a single declaration.
- The Oracle parse budget goes from 1 s to 5 s, so a cold grammar no longer gives up on a file.

## Commits

- `c8f6c56` feat(codeintel): follow Go struct fields to method destinations
- `fac8a21` fix(codeintel): allow for a cold Oracle grammar before giving up on a file

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 17 of 17 |
| Head | `codeintel/pr-17-go-fields` |
| Base | `codeintel/pr-16-graph-tools` |
| Depends on | #34 |
| Follow-up | Merge the tracker PR into `main` |
| Review budget | 277 / 400 |
| Starts at | `codeintel/pr-16-graph-tools` (#34) |
| Ends with | Go field-chain destinations. |

### Chain Overview

```text
codeintel/integration
 └── ... #33 plsql
      └── #34 graph tools
           └── 📍 this PR: Go struct fields
```

### Scope
- Includes: Go field-chain resolution, the Oracle parse budget, their tests and docs.
- Excludes: calls inside package-level function literals.

## Verification

On a clean export of the head commit:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`
- `GOPROXY=off go vet -tags gotreesitter_no_copyleft ./backend/codeintel ./backend/mcp`

The built macOS application was exercised as an MCP client: the path `callCodeTool -> refresh -> reload` is found.

Known gaps: one earlier tagged run of `backend/codeintel` failed once and was not reproduced. Under `-race`, four large-input tests exceed their time limits; no data race was reported. No independent review. The Windows build was cross-compiled, not run.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
