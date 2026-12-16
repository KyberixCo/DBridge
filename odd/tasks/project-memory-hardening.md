# Project Memory & Hardening Rules

Objective: add an Engram-inspired per-project memory (SQLite) and a centrally managed hardening-rules repository to the DBridge MCP server, with desktop UI management.
Branch: `feat/project-memory-hardening` · Delivery: ask-on-risk · Test runner: `go test ./backend/...` (frontend: `npm run build` in `frontend/`).

## Specs

- **S1 — Project memory store.** User: "Memoria de proyecto: Dentro de una carpeta o repositorio se genera una base de conocimientos gestionada con sqlite destinada a que exista conocimiento comun entre sesiones de agentes. Usa como base Engram de gentle-ai, encontrarás en deep_research_engram.md una investigacion sobre como opera. toma eso como base."
  - DB at `<project-root>/.dbridge/memory.db`; on creation also write `<project-root>/.dbridge/.gitignore` containing `memory.db*`.
  - Engine `modernc.org/sqlite` (pure Go, no CGO). DSN pragmas: WAL, `busy_timeout(5000)`, `synchronous(NORMAL)`, `foreign_keys(1)`, `_txlock=immediate`. In-process writes serialized with a mutex.
  - Project resolution (`ResolveProject(path)`): empty path → `os.Getwd()`; make absolute + clean; walk up to the nearest ancestor (inclusive) containing `.dbridge/` or `.git` (dir or file) → root; none → the path itself. Refuse (error) when root is the user home dir or a filesystem root. Name = lowercase basename of root, NFC/trim.
  - Engram primitives (see `deep_research_engram.md`): sessions; observations with `type` ∈ {decision, architecture, bugfix, pattern, config, discovery, learning, session_summary}; `scope` ∈ {project, personal} (default project); `topic_key` upsert (same scope+topic_key updates the live observation, increments `revision_count`, stores the previous title/content in `observation_versions`); exact dedupe via normalized hash of scope+type+title+content within a 15-minute window (increments `duplicate_count`, updates `last_seen_at`, no new row); `<private>...</private>` redacted to `[REDACTED]` before persistence; content limited to 32 KiB UTF-8-safe; soft delete + restore + hard delete; pinning; user prompts table; FTS5 (`tokenize='trigram remove_diacritics 1'`) over title, content, type, topic_key kept in sync by triggers; user query sanitized (each term quoted), terms shorter than 3 runes fall back to `LIKE`.
  - Conflict surfacing: after a create/upsert, find ≤5 lexical candidates in the same DB (not deleted, not itself) that share topic_key, or share ≥2 significant title terms (len ≥3 runes, stopwords removed), or whose titles reduce to the same single significant term; persist each as a `pending` relation. A failure in candidate detection never rolls back the save; result reports `CandidateStatus: "incomplete"`. Judgments ∈ {related, compatible, scoped, conflicts_with, supersedes, not_conflict}.
  - Sessions: `StartSession` (empty id → generated); `EndSession(id, summary)` atomically sets `ended_at` + `summary` and saves a `session_summary` observation in one transaction; an ended session cannot be restarted or ended again (error).
  - Context: markdown digest of pinned + most recent observations (and recent session summaries), default budget 16 KiB, max 64 KiB, `Compact` drops content previews; output never exceeds the budget and never splits a UTF-8 rune.
  - Registry of known project roots at `~/.oramcp/memory-projects.json` (atomic write), updated whenever the manager opens a project.
- **S2 — Hardening rules repository.** User: "Hardening: Funciona como un repositorio de reglas, las reglas pueden ser globales, por workspace o por repositorio/carpeta, asi que requiere tambien un completo manejo de ellos, su funcion es que el agente pueda preguntar cuales son las reglas de base con la que debe operar, asi puede consultar y recordar entre sesiones reglas base de proyecto, esto puede complementar lo que hace la memoria de proyecto, con la diferencia que en la aplicacion se gestionan estas reglas, y como lo he mencionado, pueden ser reglas muy genericas para todos los proyectos como pueden ser especificas."
  - Central SQLite at `~/.oramcp/hardening.db` (same engine/pragmas as S1).
  - Workspace = named folder group (user decision, L2): `Workspace{ID, Name, Description, Roots []string}`; name unique (case-insensitive), ≥1 root, roots absolute+clean.
  - `Rule{ID, Key, Scope, WorkspaceID, Path, Title, Content, Category, Severity, Priority, Enabled, Tags}`; `Scope` ∈ {global, workspace, path}; workspace rules require an existing WorkspaceID; path rules require an absolute Path; `Severity` ∈ {must, should, info} (default should); deleting a workspace deletes its rules.
  - Effective rules for a path: enabled global rules + rules of every workspace with a root that is an ancestor-or-equal of the path + path rules whose Path is ancestor-or-equal of the path. Precedence global < workspace < path (shallower path < deeper path). A rule with a non-empty `Key` replaces every less specific rule with the same Key (recorded in `Overrides`). Order: scope precedence, then priority desc, then title. Path comparison is case-insensitive on Windows.
  - Markdown rendering of the effective set for agents; JSON export/import (merge or replace).
- **S3 — MCP surface.** Agents can read and write memory; agents can only READ hardening rules (management happens only in the app, consistent with how agents cannot manage DB connections). Every memory/hardening tool accepts optional `project_path`; without it the server uses its process cwd, and memory tools fail with a clear message asking for `project_path` when that resolves to home, a filesystem root or a non-existent path (the HTTP/SSE desktop server always needs it). `hardening_get_rules` without `project_path` outside a project still returns the rules matching the working directory (global rules) prefixed with a WARNING, because global rules are useful even without a project (deliberate, pinned by TestHardeningGetRulesWithoutProjectWarns). `initialize` returns `instructions` telling agents to call `hardening_get_rules` and `mem_context` at session start. Every new tool call is recorded in the audit log.
  - Tools: `mem_current_project`, `mem_save`, `mem_search`, `mem_get`, `mem_context`, `mem_update`, `mem_delete` (soft), `mem_session_start`, `mem_session_end`, `mem_judge`, `mem_save_prompt`, `hardening_get_rules`.
- **S4 — Desktop management UI.** Two new tabs: MEMORY (pick/register project folder, stats, search/filter list, detail with versions + relations, create, edit, pin, soft/hard delete, restore, sessions, judge pending relations) and HARDENING (workspaces CRUD with roots, rules CRUD by scope with filters, enable toggle, effective-rules preview for a folder, export/import). EN + ES translations. AEGIS visual style of existing tabs.
- **S5 — Docs.** README.md and README.es.md document both features and the new MCP tools.

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| T1 | S1 | delegated (parallel writer, `backend/memory/`) | done | 444d2e5, fixes in follow-up |
| T2 | S2 | delegated (parallel writer, `backend/hardening/`) | done | c6ad1ae |
| T3 | S4 | delegated (parallel writer, `frontend/src/`) | done (typecheck+build; UI not clicked through) | 5617442 |
| T4 | S3 | inline (`backend/mcp/`, `app.go`, `main.go`) | done | 28f8f12 |
| T5 | S4 | inline (regenerate wailsjs bindings, integrate) | done | 5617442 |
| T6 | S5 | inline | done | b8a0112 |

Route evidence: T1–T3 are independent units with disjoint edit surfaces, each several hundred lines, launched together (Writer trigger a). Parent owns git, `go.mod`, `app.go`, `backend/mcp/`.

## Contracts

### `backend/memory` (package `memory`)

```go
type Project struct{ Root, Name, DBPath string }
type ProjectInfo struct{ Root, Name, DBPath string; LastOpenedAt time.Time; Exists bool }
func ResolveProject(path string) (Project, error)
type Manager struct{ /* caches *Store per root */ }
func NewManager(registryPath string) *Manager // "" → ~/.oramcp/memory-projects.json
func (m *Manager) Open(path string) (*Store, Project, error)
func (m *Manager) Projects() ([]ProjectInfo, error) // most recent first
func (m *Manager) Forget(root string) error           // registry only, never deletes the DB
func (m *Manager) CloseAll()

func Open(dbPath string) (*Store, error) // creates dir + .gitignore + schema
func (s *Store) Close() error

type Observation struct{ ID int64; SessionID, Type, Title, Content, Scope, TopicKey string; RevisionCount, DuplicateCount int; Pinned bool; CreatedAt, UpdatedAt, LastSeenAt time.Time; DeletedAt *time.Time }
type Version struct{ Version int; Title, Content string; CreatedAt time.Time }
type Relation struct{ ID string; SourceID, TargetID int64; SourceTitle, TargetTitle, Relation, Status, Reasoning string; Confidence float64; CreatedAt time.Time; JudgedAt *time.Time }
type ObservationDetail struct{ Observation Observation; Versions []Version; Relations []Relation }
type Session struct{ ID, Directory, Summary string; StartedAt time.Time; EndedAt *time.Time; Observations int }
type Candidate struct{ RelationID string; ObservationID int64; Title, Type, TopicKey string }
type SaveInput struct{ SessionID, Type, Title, Content, Scope, TopicKey string }
type SaveResult struct{ Observation Observation; Action string /* created|updated|deduplicated */; Candidates []Candidate; CandidateStatus string /* ok|incomplete */ }
type UpdateInput struct{ Title, Content, Type, TopicKey string } // empty = unchanged; title/content change creates a version
type SearchInput struct{ Query, Type, Scope string; Limit int } // Limit default 10, max 50
type SearchHit struct{ ID int64; Type, Title, TopicKey, Scope, Preview string; Pinned bool; UpdatedAt time.Time; Relations []Relation }
type ListInput struct{ Query, Type, Scope string; IncludeDeleted bool; Limit, Offset int } // Limit default 50, max 500
type ContextInput struct{ MaxBytes int; Compact bool }
type Stats struct{ Observations, Deleted, Sessions, OpenSessions, PendingRelations, Prompts int; ByType map[string]int }

func (s *Store) Save(in SaveInput) (SaveResult, error)
func (s *Store) Search(in SearchInput) ([]SearchHit, error)
func (s *Store) List(in ListInput) ([]Observation, error)
func (s *Store) Get(id int64) (ObservationDetail, error)
func (s *Store) Context(in ContextInput) (string, error)
func (s *Store) Update(id int64, in UpdateInput) (Observation, error)
func (s *Store) Delete(id int64, hard bool) error
func (s *Store) Restore(id int64) error
func (s *Store) SetPinned(id int64, pinned bool) error
func (s *Store) StartSession(id, directory string) (Session, error)
func (s *Store) EndSession(id, summary string) (Session, error)
func (s *Store) Sessions(limit int) ([]Session, error)
func (s *Store) Relations(status string, limit int) ([]Relation, error) // status "" = all
func (s *Store) Judge(relationID, relation, reasoning string, confidence float64) error
func (s *Store) SavePrompt(sessionID, content string) (int64, error)
func (s *Store) Stats() (Stats, error)
```

JSON tags: lowerCamelCase of each field (`id`, `sessionId`, `topicKey`, `revisionCount`, ...).

### `backend/hardening` (package `hardening`)

```go
type Workspace struct{ ID, Name, Description string; Roots []string; CreatedAt, UpdatedAt time.Time }
type Rule struct{ ID, Key, Scope, WorkspaceID, Path, Title, Content, Category, Severity string; Priority int; Enabled bool; Tags []string; CreatedAt, UpdatedAt time.Time }
type RuleFilter struct{ Scope, WorkspaceID, Path, Query string; IncludeDisabled bool }
type EffectiveRule struct{ Rule Rule; Source string /* "global" | "workspace:<name>" | "path:<path>" */; Overrides []string }
type Effective struct{ Path string; Workspaces []Workspace; Rules []EffectiveRule; GeneratedAt time.Time }
type ImportResult struct{ Workspaces, Rules int; Path string }

func DefaultPath() string // ~/.oramcp/hardening.db
func Open(dbPath string) (*Store, error)
func (s *Store) Close() error
func (s *Store) ListWorkspaces() ([]Workspace, error)
func (s *Store) GetWorkspace(id string) (Workspace, error)
func (s *Store) SaveWorkspace(ws Workspace) (Workspace, error) // empty ID → create
func (s *Store) DeleteWorkspace(id string) error
func (s *Store) ListRules(f RuleFilter) ([]Rule, error)
func (s *Store) GetRule(id string) (Rule, error)
func (s *Store) SaveRule(r Rule) (Rule, error)                // empty ID → create (Enabled as given)
func (s *Store) DeleteRule(id string) error
func (s *Store) SetRuleEnabled(id string, enabled bool) error
func (s *Store) Effective(path string) (Effective, error)
func RenderMarkdown(e Effective) string
func (s *Store) ExportJSON() ([]byte, error)
func (s *Store) ImportJSON(data []byte, replace bool) (ImportResult, error)
```

JSON tags: lowerCamelCase (`workspaceId`, `generatedAt`, ...).

### Wails bindings (`app.go`, consumed by the frontend)

```ts
MemoryListProjects(): Promise<memory.ProjectInfo[]>
MemorySelectProjectFolder(): Promise<string>            // "" when cancelled
MemoryOpenProject(path: string): Promise<memory.ProjectInfo>
MemoryForgetProject(root: string): Promise<void>
MemoryStats(path: string): Promise<memory.Stats>
MemoryList(path: string, filter: memory.ListInput): Promise<memory.Observation[]>
MemoryGet(path: string, id: number): Promise<memory.ObservationDetail>
MemorySave(path: string, input: memory.SaveInput): Promise<memory.SaveResult>
MemoryUpdate(path: string, id: number, input: memory.UpdateInput): Promise<memory.Observation>
MemoryDelete(path: string, id: number, hard: boolean): Promise<void>
MemoryRestore(path: string, id: number): Promise<void>
MemorySetPinned(path: string, id: number, pinned: boolean): Promise<void>
MemorySessions(path: string, limit: number): Promise<memory.Session[]>
MemoryRelations(path: string, status: string, limit: number): Promise<memory.Relation[]>
MemoryJudge(path: string, relationId: string, relation: string, reasoning: string): Promise<void>
HardeningListWorkspaces(): Promise<hardening.Workspace[]>
HardeningSaveWorkspace(ws: hardening.Workspace): Promise<hardening.Workspace>
HardeningDeleteWorkspace(id: string): Promise<void>
HardeningListRules(filter: hardening.RuleFilter): Promise<hardening.Rule[]>
HardeningSaveRule(rule: hardening.Rule): Promise<hardening.Rule>
HardeningDeleteRule(id: string): Promise<void>
HardeningSetRuleEnabled(id: string, enabled: boolean): Promise<void>
HardeningPreview(path: string): Promise<hardening.Effective>
HardeningSelectFolder(): Promise<string>                 // "" when cancelled
HardeningExport(): Promise<string>                       // written path, "" when cancelled
HardeningImport(replace: boolean): Promise<hardening.ImportResult>
```

## Log

- **L1 (2026-12-16, user, verbatim):** "esta aplicacion esta orientada a ser un MCP que ayude a un agente con herramientas para el desarrollo, en este momento gestiona conexiones de bases de datos y funciona como un puente SSH sin que el agente tenga la capacidad de gestionar conexiones, eso lo hace mas seguro. Ahora quiero implementar dos utilidades mas: * Memoria de proyecto: Dentro de una carpeta o repositorio se genera una base de conocimientos gestionada con sqlite destinada a que exista conocimiento comun entre sesiones de agentes. Usa como base Engram de gentle-ai, encontrarás en deep_research_engram.md una investigacion sobre como opera. toma eso como base. * Hardening: Funciona como un repositorio de reglas, las reglas pueden ser globales, por workspace o por repositorio/carpeta, asi que requiere tambien un completo manejo de ellos, su funcion es que el agente pueda preguntar cuales son las reglas de base con la que debe operar, asi puede consultar y recordar entre sesiones reglas base de proyecto, esto puede complementar lo que hace la memoria de proyecto, con la diferencia que en la aplicacion se gestionan estas reglas, y como lo he mencionado, pueden ser reglas muy genericas para todos los proyectos como pueden ser especificas."
- **L2 (2026-12-16, user decision):** workspace = "Named folder group" (named entity holding one or more root folders; a repo inherits its rules if it lives under any root).
- **L3:** Evidence: no SSH code exists in the repo (grep over .go/.tsx empty); current MCP surface is Oracle-only. `modernc.org/sqlite v1.64.0` added (SQLite 3.54.1); FTS5 `trigram remove_diacritics 1` verified matching "autenticacion" against "autenticación". `go build ./...` at root fails pre-existing without `frontend/dist`; backend checks use `go build ./backend/... && go test ./backend/...`.
- **L4:** T1–T3 delegated in parallel; T4–T6 inline. `go test ./backend/...` green, `npm run build` green, `go build .` green, stdio end-to-end (initialize → mem_save → mem_search → hardening_get_rules) OK. `wails generate module` replaced hand-written bindings (only ordering differed).
- **L5:** Independent verifier (risk items 4 concurrency, 5 dependency): no concurrency/SQL-injection blockers (two Store instances on one file, 320 concurrent saves, double EndSession → exactly one). Fixed: B1 nested `<private>` leaked text (now depth-tracked, tolerant tags); N1 hardening DSN not URL-escaped; N3 audit summary unredacted + rune split; N5 ResolveProject accepted non-existent paths; N7 unknown mem_* tool created `.dbridge`. RED observed for each, then GREEN. N2: `go 1.26.0` in go.mod is required by modernc.org/sqlite v1.64.0 (GoVersion 1.26.0). Open notes: N4 registry lost updates across processes (entries may drop, no corruption); N6 same-level key collision resolved by priority then recency. Engram mirror pending (auto-mode classifier could not review mem_save).
