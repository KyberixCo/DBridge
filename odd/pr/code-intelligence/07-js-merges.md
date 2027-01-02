# feat(codeintel): resolve JavaScript wildcard and alias merges

CommonJS object exports, namespace and wildcard merges, and extensionless or directory imports. A destination is reported only when source alone proves a unique declaration; no toolchain or interpreter runs.

Known limits are documented in `backend/codeintel/README.md`.

## Commits

- `36a05d3` feat(codeintel): resolve CommonJS object exports
- `73c477c` feat(codeintel): resolve multiple JavaScript wildcard exports
- `a2dbc5f` feat(codeintel): prioritize explicit JavaScript exports across wildcards
- `fbd1bef` feat(codeintel): resolve mixed and nested JavaScript namespaces
- `2b34e15` feat(codeintel): follow JavaScript namespace aliases
- `3e6667c` feat(codeintel): merge JavaScript namespace wildcard exports
- `6f1a8bd` feat(codeintel): follow explicit JavaScript aliases inside wildcard merges
- `fa16449` fix(codeintel): memoize failed JavaScript merge proofs
- `3b58da7` feat(codeintel): keep JavaScript call targets when imports are read as values
- `79adf6a` feat(codeintel): resolve extensionless and directory JavaScript imports
- `95637f9` fix(codeintel): treat final dot segments in JavaScript specifiers as directories

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 7 of 15 |
| Head | `codeintel/pr-07-js-merges` |
| Base | `codeintel/pr-06-js-commonjs` |
| Depends on | PR 6 |
| Follow-up | PR 8: js-members |
| Review budget | 2289 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-06-js-commonjs` (PR 6) |
| Ends with | CommonJS object exports, namespace and wildcard merges, and extensionless or directory imports. |

### Chain Overview

```text
codeintel/integration
                └── PR 6: js-commonjs
                   └── 📍 PR 7: js-merges
                      └── PR 8: js-members
```

### Scope
- Includes: CommonJS object exports, namespace and wildcard merges, and extensionless or directory imports.
- Excludes: Constructor, static and `this` method calls.

## Size exception

This slice keeps one deliverable behavior with its tests and docs. Meeting 400 lines would require splitting existing commits and separating code from the tests that verify it.

## Verification

Run on a clean export of `95637f9`, both passing:

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`

The repository has no CI workflows. A full application build was not run for this slice.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
