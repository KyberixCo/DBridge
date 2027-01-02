# Project Context & UI Redesign

Objective: introduce a Global + per-Project context (repos, DB connections, SSH hosts, rules, layered memory) that the MCP resolves from the agent's location, and redesign the desktop UI around it.
Branch: `feat/project-context` (from `main` 596f675) · Delivery: ask-on-risk → chain strategy `stacked-to-main` (user, 2026-12-16) · Test runner: `go test ./...` (backend), `cd frontend && npm run build` (frontend, no unit runner).

## Specs

- **S1 — Projects own repos and resources.** User: "yo puedo tener un proyecto/workspace en la que hay varios repos involucrados, servidores especificos tanto por SSH como a base de datos, asi que se podria crear un contexto especifico por proyecto."
  - A Project is the existing hardening `Workspace` (name, description, `roots` = repos) extended with `connectionIds []string`, `sshProfileIds []string` and `defaultConnectionId string` (additive columns, migrated with `ALTER TABLE ... ADD COLUMN` when missing). Links are references; one resource can be linked to several projects.
  - A root may belong to only one project: saving a workspace whose root equals, contains or is inside another workspace's root is rejected. Existing overlapping data still resolves (deepest root wins).
- **S2 — Global context.** User: "EN cuanto al gestor de memoria se puede tener un contexto global que existe por defecto y eso aplicaria para conexiones a DB y SSH globales"
  - `ConnectionProfile.global bool` and `SSHProfile.global bool`. A global resource is visible from every context.
  - Migration (assumption, preserves current behavior): on first load of a config without `contextModelVersion`, every existing connection and SSH profile is marked `global=true` and `contextModelVersion=1` is persisted. New resources default to `global=false`.
- **S3 — Context chain resolution.** User: "el mcp debe permitir que conociendo la ubicacion o el repo cargue segun su herencia todo el conocimiento de memoria"
  - From a path (`project_path` argument, else server cwd): repo = `memory.ResolveProject(path)`; project = the workspace whose root contains the repo root (deepest root wins); chain = `[repo, project, global]`, dropping missing levels. When the path cannot be resolved to a repo (home, filesystem root, inaccessible), the chain is `[global]`.
- **S4 — Layered memory with aggregation.** User: "es una memoria con agregacion, lo global lo ven todos, otros a nivel de proyecto y habrán conocimientos en la memoria unicamente para un repo."
  - Three stores: repo (existing `<repo>/.dbridge/memory.db`, unchanged), project (`~/.oramcp/memory/projects/<projectId>.db`), global (`~/.oramcp/memory/global.db`).
  - `mem_search` / `mem_context` read every layer of the chain. Results carry `layer`. Ordering: closer layer first. Same `topic_key` in a closer layer hides the farther one. `mem_context` renders one section per layer.
  - `mem_save` takes `layer` (`repo` default, `project`, `global`). Legacy `scope: personal` maps to `layer: global`. Saving to `project` without a project in the chain is an error.
  - Observation IDs are per layer: `mem_get`, `mem_update`, `mem_delete`, `mem_judge` accept `layer` (default `repo`).
  - Sessions, prompts and the default `mem_save` (repo layer) need a repository; without one they error and name `project_path`. `mem_search`/`mem_context` without a repository return global memory only.
- **S5 — Global writes are proposals.** Assumption (the user passed over the question; recommended option): agent writes to the global layer are stored as `status=proposed` and are excluded from search/context/list until the operator promotes them in the UI. Operator bindings: list proposals, approve (→ `active`), reject (delete). Operator can promote any observation one layer up (copy to target as active, soft-delete source).
- **S6 — MCP exposure filtered by context.** Derived from S1–S2.
  - Oracle tools and SSH tools accept optional `project_path`. Visible resources = global resources ∪ resources linked to the chain's project. SSH hosts still require `mcpEnabled` and a trusted host key.
  - `oracle_list_connections` lists only visible connections. Connection used by oracle tools: per-context override set by `oracle_switch_connection` (in memory, not persisted) → project `defaultConnectionId` → global active connection, each only if visible; otherwise an error naming the context. `oracle_switch_connection` no longer changes the global active connection.
  - Inspection mode (`--inspect --connection`) keeps its pinned connection unchanged.
- **S7 — UI shell redesign (existing features).** User: "necesitamos unas mejoras profundas de la UI que se siente muy saturada ... redefinir como deberian ser esos flujos para tener una interfaz intuitiva y limpia"
  - Grouped left sidebar replaces the 7 numbered tabs; header reduced to brand + one status pill; pages stay mounted when switching; Overview page with first-run checklist; Databases and SSH as list → detail with creation wizards; Query Studio with its own connection selector; Policies page; Activity with type filter; Settings page replaces the MCP modal and the language button; shared primitives (PageHeader, Tabs, Collapsible "Advanced", ConfirmDialog replacing `window.confirm`, EmptyState); every string through i18n (en, es).
- **S8 — UI context.** Context selector (`Global` / projects) at the top of the sidebar; Projects page (repos, linked resources, default DB, memory layers, rules, connect agent); memory view with layer filter, inherited items marked with their origin, proposals inbox, "Promote" action; resource "Global" toggle.
- **S9 — Docs.** README.md / README.es.md describe projects, the global context, layered memory, proposals and the new tool parameters.

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| T1 | S1, S2 | inline (`backend/hardening`, `backend/models`, `backend/storage`, `app*.go`) · Risk: item 1 (persisted config/schema) | done (`go test ./...` green) | 8796eda |
| T2 | S3 | inline (new `backend/contextchain`) | done | 881f898 |
| T3 | S4, S5 | delegated, worktree (Writer trigger a: parallel with T4, disjoint files; context backstop) · Risk: items 1, 3 | done | 18d46d3 |
| T4 | S6 | delegated, worktree (parallel with T3; same Go package so isolated) · Risk: item 2 (exposure guard) | done | 96cb595 |
| T5 | S7 | delegated (Writer trigger a: independent of T1–T4, disjoint surface `frontend/src/**`, launched in parallel with T1) | done (build green, visual check of Overview, sidebar, DB wizard) | 3b34bfa, bindings a086210 |
| T6 | S8 | delegated (context backstop: parent context near limit) | verified; native consent pending | e7ead8c |
| T7 | S9 | inline | done | 88a3220 |

Forecast: ~3500 authored changed lines (> 400): delivery strategy question applies when publishing.

## Log

- **L1 (2026-12-16, user):** "necesitamos unas mejoras profundas de la UI que se siente muy saturada, para iniciar te propongo que hagas un estudio de los flujos entre los diferentes features. Luego asume el rol de un experto de UI/UX y procede a redefinir como deberian ser esos flujos para tener una interfaz intuitiva y limpia"
- **L2 (user):** "yo puedo tener un proyecto/workspace en la que hay varios repos involucrados, servidores especificos tanto por SSH como a base de datos, asi que se podria crear un contexto especifico por proyecto. EN cuanto al gestor de memoria se puede tener un contexto global que existe por defecto y eso aplicaria para conexiones a DB y SSH globales, que te parece?"
- **L3 (user):** "es una memoria con agregacion, lo global lo ven todos, otros a nivel de proyecto y habrán conocimientos en la memoria unicamente para un repo. Asi que el mcp debe permitir que conociendo la ubicacion o el repo cargue segun su herencia todo el conocimiento de memoria"
- **L4 (user):** "procede a implementar"
- **L5:** Flow study done (7 flat tabs, policy split DB/SSH, three folder concepts, audit lacks knowledge kind, tabs unmount). Pending question "can the agent write directly to Global?" was not answered; S5 adopts the recommended proposal flow as an assumption.
- **L6:** T1 RED: `storage` tests failed to compile (no `Global` field) before the change; hardening project tests written alongside the change (compile-RED by construction). Design detail: `SaveConnection`/`SaveSSHProfile` preserve the stored `global` value on edit; only `SetConnectionGlobal`/`SetSSHGlobal` change it, so forms without the flag cannot change agent visibility. Native review of 8796eda deferred: the shared tree has a parallel writer's untracked files, so `review assess` reported `unassessable`; reassess once the tree is quiet. Engram mirror pending (auto mode could not review `mem_save` because a hook rewrites its input).
- **L7:** T3/T4 writers' worktrees started at 596f675 and fast-forwarded to 881f898; commits cherry-picked (18d46d3, 96cb595). Contract changes for agents: `oracle_list_connections` returns `{context, connections}` instead of an array; `mem_current_project` returns the chain `{path, repo, project, levels, stats}`. `go test ./...` green after integration. T5 deviations: old `t.header.nav*`/`t.languageModal.*` keys unused; TacticalButton still used in Memory/Rules; SSH Policy tab now exposes file-policy fields and DB form exposes wallet path (both existed in models without UI).
- **L8:** T7 docs 88a3220. Independent verifier: S1–S6 PASS, no blockers. Fixed advisories 2 (legacy rewrite widened visibility) and 3 (unsafe imported workspace id) in 36a65e4 with probes as regression tests (RED observed first). Open follow-ups: agent-supplied `project_path` can select another project's resources (matches spec; needs a trust decision); `mem_get layer=global` returns a pending proposal; `mem_save layer=global` may suggest `mem_judge`, which is refused for global. Pending: T6 (frontend writer still running, uncommitted), native review (tree was dirty), Engram mirror, PR.
- **L9:** Resumed T6 inline after read-only mapping (user: "usa 6.2-sol"). T7 docs already committed. No frontend unit runner; verify via production build, focused local probes and Go suite. Risk: items 1, 4 (store-local IDs and stale reads). T6 forecast ~2300 lines including inherited changes.
- **L10:** e7ead8c (2358 changed lines): initial selection probe RED then GREEN, SSH visibility probe passed, production build and Go suite passed (localhost permission required). Independent verification found a race between inherited listing and context resolution; aggregate rows now display read-only snapshots. Targeted recheck passed. Native assessment escalated for async ordering; consent pending. No publication.
- **L11 (2026-12-16, user):** "usa gh y crea un PR con los cambios mas recientes de este repo" → asked for the chain strategy (budget exceeded: 10 commits, 137 files, ~15.4k changed lines; 6 of 10 commits exceed 400 lines on their own) and the user chose **Stacked PRs to main** over the recommended Feature Branch Chain with tracker, knowing the units are not independent and that the child diffs stay polluted until parents merge. No history rewrite: slice branches point at existing commit boundaries.
- **L12:** Published as 9 stacked PRs against `main`, bottom-up (`go test ./...` green at the tip before pushing):
  | # | Branch | Commit(s) | Slice budget |
  | --- | --- | --- | --- |
  | 2 | `feat/project-context-01-project-scope` | 8796eda (T1, S1+S2) | 586 |
  | 3 | `feat/project-context-02-context-chain` | 881f898 (T2, S3) | 227 |
  | 4 | `feat/project-context-03-mcp-exposure` | 96cb595 (T4, S6) | 566 |
  | 5 | `feat/project-context-04-ui-shell` | 3b34bfa (T5, S7) | 6719 |
  | 6 | `feat/project-context-05-layered-memory` | 18d46d3 (T3, S4+S5) | 1767 |
  | 7 | `feat/project-context-06-bindings-docs` | a086210 + 88a8220 (T7, S9) | 330 |
  | 8 | `feat/project-context-07-visibility-hardening` | 36a65e4 (verifier advisories 2, 3) | 558 |
  | 9 | `feat/project-context-08-ui-context` | e7ead8c (T6, S8) | 2358 |
  | 10 | `feat/mcp-audit-trace` | d2bbd7b (mcp-audit feature) | 2460 |
  Every slice over 400 lines carries a `size:exception` recommendation in its body (the label does not exist in the repo and was not created). Diffs vs `main` are cumulative until parents merge: #10 shows +11958/-3489 today. Each body names the exact commit range to review. After each parent merges, the next PR needs retarget/rebase so GitHub shows only its own slice. Not included: untracked `odd/tasks/*.md`, `.atl/`, `.claude/`, `deep_research_engram.md`. Still pending: native review consent for the escalated T6 candidate, and the open follow-ups from L8.
- **L13 (2026-12-16):** Verified after `git fetch`: the whole chain merged into `main` as `--no-ff` merge commits in order #2 → #10 (21:46–21:53Z). `origin/main` = 7ecf1ef and its tree is identical to d2bbd7b (empty `git diff d2bbd7b origin/main`), so every measurement taken on the stack tip still holds. Local `feat/project-context` (d2bbd7b, never pushed) is fully merged and now redundant. The native review for the escalated T6 candidate was never run; delivery followed ordinary repository policy.
