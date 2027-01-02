# feat(codeintel): resolve TypeScript destinations

TypeScript call and type destinations, including typed receivers. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `14f2c90` feat(codeintel): resolve TypeScript call destinations from source
- `ac564da` feat(codeintel): resolve TypeScript type uses and typed receivers
- `77a648e` fix(codeintel): abstain on narrowed TypeScript receivers and keep imported values used as types

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 10 of 15 |
| Head | `codeintel/pr-10-typescript` |
| Base | `codeintel/pr-09-go` |
| Depends on | PR 9 |
| Follow-up | PR 11: python |
| Review budget | 2058 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-09-go` (PR 9) |
| Ends with | TypeScript call and type destinations, including typed receivers. |

### Chain Overview

```text
codeintel/integration
                         └── PR 9: go
                            └── 📍 PR 10: typescript
                               └── PR 11: python
```

### Scope
- Includes: TypeScript call and type destinations, including typed receivers.
- Excludes: Python and later languages.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `77a648e`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
