# feat(codeintel): resolve Bash destinations

Bash function destinations. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `f490f3a` feat(codeintel): resolve Bash function destinations from source
- `c56788a` fix(codeintel): abstain on wrapped, hidden and directory-changing Bash commands

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 12 of 15 |
| Head | `codeintel/pr-12-bash` |
| Base | `codeintel/pr-11-python` |
| Depends on | PR 11 |
| Follow-up | PR 13: powershell |
| Review budget | 1327 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-11-python` (PR 11) |
| Ends with | Bash function destinations. |

### Chain Overview

```text
codeintel/integration
                               └── PR 11: python
                                  └── 📍 PR 12: bash
                                     └── PR 13: powershell
```

### Scope
- Includes: Bash function destinations.
- Excludes: PowerShell, SQL and PL/SQL.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `c56788a`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
