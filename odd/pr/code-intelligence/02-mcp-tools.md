# feat(mcp): repository-scoped code navigation tools

`code_symbols`, `code_references` and `code_calls` over MCP, reusing unchanged file analysis.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `7f4de99` feat(mcp): expose repository-scoped code navigation
- `06f80b7` feat(codeintel): reuse unchanged file analysis

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 2 of 15 |
| Head | `codeintel/pr-02-mcp-tools` |
| Base | `codeintel/pr-01-engine` |
| Depends on | PR 1 |
| Follow-up | PR 3: java-destinations |
| Review budget | 724 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-01-engine` (PR 1) |
| Ends with | `code_symbols`, `code_references` and `code_calls` over MCP, reusing unchanged file analysis. |

### Chain Overview

```text
codeintel/integration
 └── PR 1: engine
    └── 📍 PR 2: mcp-tools
       └── PR 3: java-destinations
```

### Scope
- Includes: `code_symbols`, `code_references` and `code_calls` over MCP, reusing unchanged file analysis.
- Excludes: Resolved destinations.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `06f80b7`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
