# feat(codeintel): local source snapshots and indexing

A local, offline source index covering the supported languages.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `31cb9f9` feat(codeintel): build local Go source snapshots
- `390d6fa` feat(codeintel): index Java and JavaScript source
- `4a8cdb7` feat(codeintel): index six additional source languages

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 1 of 15 |
| Head | `codeintel/pr-01-engine` |
| Base | `codeintel/integration` |
| Depends on | None |
| Follow-up | PR 2: mcp-tools |
| Review budget | 1581 / 400 (`size:exception`) |
| Starts at | `codeintel/integration` (same commit as `main`) |
| Ends with | A local, offline source index covering the supported languages. |

### Chain Overview

```text
codeintel/integration
 └── 📍 PR 1: engine
    └── PR 2: mcp-tools
```

### Scope
- Includes: A local, offline source index covering the supported languages.
- Excludes: MCP tools and resolved destinations.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `4a8cdb7`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
