# feat(codeintel): resolve PowerShell destinations

PowerShell function destinations. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `3a7f430` feat(codeintel): resolve PowerShell function destinations from source
- `a41f72d` fix(codeintel): abstain inside PowerShell blocks that may run elsewhere

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 13 of 15 |
| Head | `codeintel/pr-13-powershell` |
| Base | `codeintel/pr-12-bash` |
| Depends on | PR 12 |
| Follow-up | PR 14: sql |
| Review budget | 1615 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-12-bash` (PR 12) |
| Ends with | PowerShell function destinations. |

### Chain Overview

```text
codeintel/integration
                                  └── PR 12: bash
                                     └── 📍 PR 13: powershell
                                        └── PR 14: sql
```

### Scope
- Includes: PowerShell function destinations.
- Excludes: SQL and PL/SQL.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `a41f72d`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
