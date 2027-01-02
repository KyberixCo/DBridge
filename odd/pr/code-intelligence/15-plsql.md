# feat(codeintel): resolve PL/SQL destinations

PL/SQL procedure, function and package member destinations. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `1c4d020` feat(codeintel): resolve PL/SQL subprogram destinations from source
- `ad385a3` fix(codeintel): honor PL/SQL spec names and resolve parameterless calls

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 15 of 15 |
| Head | `codeintel/pr-15-plsql` |
| Base | `codeintel/pr-14-sql` |
| Depends on | PR 14 |
| Follow-up | Merge the tracker PR into `main` |
| Review budget | 1231 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-14-sql` (PR 14) |
| Ends with | PL/SQL procedure, function and package member destinations. |

### Chain Overview

```text
codeintel/integration
                                        └── PR 14: sql
                                           └── 📍 PR 15: plsql
```

### Scope
- Includes: PL/SQL procedure, function and package member destinations.
- Excludes: Windows runtime and NSIS installer verification.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `ad385a3`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
