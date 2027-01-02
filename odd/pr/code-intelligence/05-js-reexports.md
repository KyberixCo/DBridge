# feat(codeintel): resolve JavaScript re-exports

Destinations through explicit, mixed, list and wildcard re-exports. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `5a18e01` feat(codeintel): resolve explicit JavaScript re-exports
- `1b80a8f` feat(codeintel): resolve mixed JavaScript module exports
- `37a6919` feat(codeintel): resolve JavaScript local export lists
- `cccf066` feat(codeintel): resolve standalone JavaScript wildcard exports
- `1620b64` feat(codeintel): resolve named-list JavaScript default imports

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 5 of 15 |
| Head | `codeintel/pr-05-js-reexports` |
| Base | `codeintel/pr-04-js-imports` |
| Depends on | PR 4 |
| Follow-up | PR 6: js-commonjs |
| Review budget | 1499 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-04-js-imports` (PR 4) |
| Ends with | Destinations through explicit, mixed, list and wildcard re-exports. |

### Chain Overview

```text
codeintel/integration
          └── PR 4: js-imports
             └── 📍 PR 5: js-reexports
                └── PR 6: js-commonjs
```

### Scope
- Includes: Destinations through explicit, mixed, list and wildcard re-exports.
- Excludes: Namespace re-exports and CommonJS.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `1620b64`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
