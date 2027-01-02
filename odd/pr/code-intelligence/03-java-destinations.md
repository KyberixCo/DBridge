# feat(codeintel): resolve Java destinations

Java call, type and field destinations, plus the first static JavaScript targets. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `c9659ce` feat(codeintel): resolve static Java and JavaScript targets
- `bbd644d` fix(codeintel): ignore comments in Java qualified names
- `7937612` feat(codeintel): resolve same-file JavaScript calls
- `6a11cd0` feat(codeintel): resolve Java static calls across files
- `bd46762` feat(codeintel): resolve Java static calls within a package
- `a422da9` feat(codeintel): resolve explicit Java constructor calls
- `cdd37a1` feat(codeintel): resolve direct Java type references
- `2a9b026` feat(codeintel): resolve explicit Java instance field references
- `00ed207` feat(codeintel): resolve explicit Java instance method calls
- `8b934a3` test(codeintel): verify Java navigation refresh over MCP

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 3 of 15 |
| Head | `codeintel/pr-03-java-destinations` |
| Base | `codeintel/pr-02-mcp-tools` |
| Depends on | PR 2 |
| Follow-up | PR 4: js-imports |
| Review budget | 1654 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-02-mcp-tools` (PR 2) |
| Ends with | Java call, type and field destinations, plus the first static JavaScript targets. |

### Chain Overview

```text
codeintel/integration
    └── PR 2: mcp-tools
       └── 📍 PR 3: java-destinations
          └── PR 4: js-imports
```

### Scope
- Includes: Java call, type and field destinations, plus the first static JavaScript targets.
- Excludes: JavaScript module resolution.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `8b934a3`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
