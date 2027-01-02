# feat(codeintel): resolve Python destinations

Python function, class and type destinations. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `cb8fd35` feat(codeintel): resolve Python function destinations from source
- `4956905` feat(codeintel): resolve Python class destinations and type uses
- `d57d529` fix(codeintel): abstain on Python patching, late builtin rebinding and class-body lambda walrus
- `887d85c` docs(codeintel): cover computed setattr through an alias in the Python limits

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 11 of 15 |
| Head | `codeintel/pr-11-python` |
| Base | `codeintel/pr-10-typescript` |
| Depends on | PR 10 |
| Follow-up | PR 12: bash |
| Review budget | 2245 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-10-typescript` (PR 10) |
| Ends with | Python function, class and type destinations. |

### Chain Overview

```text
codeintel/integration
                            └── PR 10: typescript
                               └── 📍 PR 11: python
                                  └── PR 12: bash
```

### Scope
- Includes: Python function, class and type destinations.
- Excludes: Bash and later languages.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `887d85c`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
