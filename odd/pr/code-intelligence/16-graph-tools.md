# feat(mcp): explore code, find callers and assess change impact

Adds `code_explore`, `code_callers` and `code_impact`, lets `code_symbols` return declaration source, and leaves Git-ignored files out of the index.

## Behavior changes

- Source text now reaches the MCP client, only from the pinned `--code-root`, only from files that still match the indexed content, up to 16 KB of source per declaration and 64 KB per response.
- Untracked files that Git ignores are no longer indexed, including those ignored by nested repositories and submodules.
- A query fails if the ignore rules cannot be read.
- `code_impact` follows proven calls only; an empty result does not prove a change is safe.
- Tool descriptions for every language were corrected separately in PR 15.

## Commits

- `20d9055` feat(codeintel): read declaration source and follow callers, impact and call paths
- `8d60666` feat(mcp): explore code, find callers, assess impact and return source
- `1c83edf` perf(mcp): leave Git-ignored files out of the code index
- `7d867e7` fix(mcp): keep ignored sources hidden and return whole declarations

## Chain Context

| Field | Value |
|-------|-------|
| Chain | Local code intelligence |
| Tracker PR | `codeintel/integration` into `main` (draft, do not merge until the chain is complete) |
| Position | 16 of 16 |
| Head | `codeintel/pr-16-graph-tools` |
| Base | `codeintel/pr-15-plsql` |
| Depends on | #33 |
| Follow-up | Merge the tracker PR into `main` |
| Review budget | 1133 / 400 (`size:exception`) |
| Starts at | `codeintel/pr-15-plsql` (#33) |
| Ends with | Code graph queries over MCP. |

### Chain Overview

```text
codeintel/integration
 └── ... #32 sql
      └── #33 plsql
           └── 📍 this PR: graph tools
```

### Scope
- Includes: the graph queries, source in responses, ignore rules.
- Excludes: a persisted index and more languages.

## Size exception

The queries, their tools and the fixes from independent verification belong together; splitting them would separate the security fixes from the feature that needs them.

## Verification

- `GOPROXY=off go test -tags gotreesitter_no_copyleft ./backend/...`
- `GOPROXY=off go test ./backend/codeintel`
- Independent review of source exposure and ignore handling, with a recheck of the fixes.

Known gap: a Go call inside a package-level function literal has no calling declaration. The repository has no CI workflows. The application build and a real MCP client were not exercised.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
