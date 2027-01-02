# feat(codeintel): resolve namespace re-exports and CommonJS

Destinations through namespace re-exports and static CommonJS member and destructured calls. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `f4c40a9` feat(codeintel): resolve JavaScript namespace re-export calls
- `025b2a9` feat(codeintel): resolve mixed JavaScript wildcard exports
- `c685a28` feat(codeintel): resolve static CommonJS member calls
- `ccb0230` feat(codeintel): resolve destructured CommonJS calls

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 6 of 15 |
| Head | `codeintel/pr-06-js-commonjs` |
| Base | `codeintel/pr-05-js-reexports` |
| Depends on | PR 5 |
| Follow-up | PR 7: js-merges |
| Review budget | 1330 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-05-js-reexports` (PR 5) |
| Ends with | Destinations through namespace re-exports and static CommonJS member and destructured calls. |

### Chain Overview

```text
codeintel/integration
             └── PR 5: js-reexports
                └── 📍 PR 6: js-commonjs
                   └── PR 7: js-merges
```

### Scope
- Includes: Destinations through namespace re-exports and static CommonJS member and destructured calls.
- Excludes: Wildcard and alias merges.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `ccb0230`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
