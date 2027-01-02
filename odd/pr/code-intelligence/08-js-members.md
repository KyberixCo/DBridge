# feat(codeintel): resolve JavaScript member calls

Constructor, static and `this` method destinations, with the JavaScript MCP gate and documented limits. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `f75c5f4` feat(codeintel): resolve JavaScript constructors, static and this method calls
- `628bd12` fix(codeintel): abstain on indirect JavaScript member writes and bound literal walks
- `7b3318a` fix(codeintel): treat computed and call-style JavaScript writes as member replacement
- `b5a4440` test(codeintel): accept JavaScript source navigation over MCP and document limits

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 8 of 15 |
| Head | `codeintel/pr-08-js-members` |
| Base | `codeintel/pr-07-js-merges` |
| Depends on | PR 7 |
| Follow-up | PR 9: go |
| Review budget | 1438 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-07-js-merges` (PR 7) |
| Ends with | Constructor, static and `this` method destinations, with the JavaScript MCP gate and documented limits. |

### Chain Overview

```text
codeintel/integration
                   └── PR 7: js-merges
                      └── 📍 PR 8: js-members
                         └── PR 9: go
```

### Scope
- Includes: Constructor, static and `this` method destinations, with the JavaScript MCP gate and documented limits.
- Excludes: Other languages' destinations.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `b5a4440`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
