# Code intelligence PR chain

Strategy: feature-branch-chain. Tracker branch `codeintel/integration` starts at `main`. Published as KyberixCo/DBridge pull requests #19 onwards (PR N is #18+N).

| PR | Head | Base | Lines | Description |
|----|------|------|-------|-------------|
| 1 | `codeintel/pr-01-engine` | `codeintel/integration` | 1581 | [01-engine.md](01-engine.md) |
| 2 | `codeintel/pr-02-mcp-tools` | `codeintel/pr-01-engine` | 724 | [02-mcp-tools.md](02-mcp-tools.md) |
| 3 | `codeintel/pr-03-java-destinations` | `codeintel/pr-02-mcp-tools` | 1654 | [03-java-destinations.md](03-java-destinations.md) |
| 4 | `codeintel/pr-04-js-imports` | `codeintel/pr-03-java-destinations` | 1047 | [04-js-imports.md](04-js-imports.md) |
| 5 | `codeintel/pr-05-js-reexports` | `codeintel/pr-04-js-imports` | 1499 | [05-js-reexports.md](05-js-reexports.md) |
| 6 | `codeintel/pr-06-js-commonjs` | `codeintel/pr-05-js-reexports` | 1330 | [06-js-commonjs.md](06-js-commonjs.md) |
| 7 | `codeintel/pr-07-js-merges` | `codeintel/pr-06-js-commonjs` | 2289 | [07-js-merges.md](07-js-merges.md) |
| 8 | `codeintel/pr-08-js-members` | `codeintel/pr-07-js-merges` | 1438 | [08-js-members.md](08-js-members.md) |
| 9 | `codeintel/pr-09-go` | `codeintel/pr-08-js-members` | 1556 | [09-go.md](09-go.md) |
| 10 | `codeintel/pr-10-typescript` | `codeintel/pr-09-go` | 2058 | [10-typescript.md](10-typescript.md) |
| 11 | `codeintel/pr-11-python` | `codeintel/pr-10-typescript` | 2245 | [11-python.md](11-python.md) |
| 12 | `codeintel/pr-12-bash` | `codeintel/pr-11-python` | 1327 | [12-bash.md](12-bash.md) |
| 13 | `codeintel/pr-13-powershell` | `codeintel/pr-12-bash` | 1615 | [13-powershell.md](13-powershell.md) |
| 14 | `codeintel/pr-14-sql` | `codeintel/pr-13-powershell` | 1642 | [14-sql.md](14-sql.md) |
| 15 | `codeintel/pr-15-plsql` | `codeintel/pr-14-sql` | 1231 | [15-plsql.md](15-plsql.md) |
| 16 | `codeintel/pr-16-graph-tools` | `codeintel/pr-15-plsql` | 1133 | [16-graph-tools.md](16-graph-tools.md) |
| 17 | `codeintel/pr-17-go-fields` | `codeintel/pr-16-graph-tools` | 277 | [17-go-fields.md](17-go-fields.md) |

## Order

1. Push `codeintel/integration` and the `codeintel/pr-*` branches.
2. Open PR 1 into `codeintel/integration`, then each later PR into the previous branch.
3. Merge in order with merge commits, retargeting the next PR to `codeintel/integration` after each merge.
4. Open the tracker PR (`codeintel/integration` into `main`) as a draft once PR 1 is merged: GitHub cannot open it while the branch has no commits of its own.
