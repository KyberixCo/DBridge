# feat(codeintel): resolve SQL destinations

SQL table, view and function destinations, and PostgreSQL function indexing. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `ca1e97b` feat(codeintel): resolve SQL table, view and function destinations from source
- `29b5dea` fix(codeintel): abstain on more SQL object changes, bound parsing and index PostgreSQL functions

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 14 of 15 |
| Head | `codeintel/pr-14-sql` |
| Base | `codeintel/pr-13-powershell` |
| Depends on | PR 13 |
| Follow-up | PR 15: plsql |
| Review budget | 1642 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-13-powershell` (PR 13) |
| Ends with | SQL table, view and function destinations, and PostgreSQL function indexing. |

### Chain Overview

```text
codeintel/integration
                                     └── PR 13: powershell
                                        └── 📍 PR 14: sql
                                           └── PR 15: plsql
```

### Scope
- Includes: SQL table, view and function destinations, and PostgreSQL function indexing.
- Excludes: PL/SQL.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `29b5dea`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
