# feat(codeintel): resolve JavaScript imports and const functions

Destinations for namespace imports, default exports and const functions. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `1445b2f` feat(codeintel): resolve JavaScript namespace import calls
- `5a827ab` feat(codeintel): resolve JavaScript exported const functions
- `ac3c59e` feat(codeintel): resolve named JavaScript default exports
- `a49bc04` feat(codeintel): resolve local JavaScript const calls
- `be84133` feat(codeintel): resolve grouped JavaScript function initializers

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 4 of 15 |
| Head | `codeintel/pr-04-js-imports` |
| Base | `codeintel/pr-03-java-destinations` |
| Depends on | PR 3 |
| Follow-up | PR 5: js-reexports |
| Review budget | 1047 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-03-java-destinations` (PR 3) |
| Ends with | Destinations for namespace imports, default exports and const functions. |

### Chain Overview

```text
codeintel/integration
       └── PR 3: java-destinations
          └── 📍 PR 4: js-imports
             └── PR 5: js-reexports
```

### Scope
- Includes: Destinations for namespace imports, default exports and const functions.
- Excludes: Re-exports and CommonJS.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `be84133`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
