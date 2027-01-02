# dbridge — Tactical Oracle Database MCP Bridge & SQL Studio

<p align="center">
  <img src="DBridgeIcon%20Exports/icon_512x512.png" alt="dbridge Logo" width="128" height="128" />
</p>

<p align="center">
  <strong>High-performance, secure Model Context Protocol (MCP) bridge and tactical SQL studio for Oracle Database environments.</strong>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#mcp-tools">MCP Tools</a> •
  <a href="#ai-client-setup">AI Setup</a> •
  <a href="#security--credential-storage">Security</a> •
  <a href="#installation--building">Building</a> •
  <a href="#license">License</a>
</p>

<p align="center">
  <strong>Language:</strong>
  <a href="README.md">English</a> |
  <a href="README.es.md">Español</a>
</p>

---

## Overview

**dbridge** (by **Kyberix**) is a desktop application and headless CLI server built with **Go**, **Wails v2**, **React 18**, **TypeScript**, and **Tailwind CSS**. Designed under the **Kyberix AEGIS Design System** (*Tactical Cyber-Minimalism*), it provides a military-grade bridge between local/remote Oracle Databases and AI coding assistants like Claude Desktop, Cursor, VS Code (GitHub Copilot), IntelliJ IDEA, Windsurf, and Continue.

### Why dbridge?

- **Zero Oracle Client Dependencies**: Pure Go database connectivity (`go-ora/v2`) — no CGO, no bulky Oracle Instant Client installations, no DLL/dylib headaches.
- **Enterprise-Grade Secret Security**: Passwords and credentials never sit in plaintext on disk; they are safeguarded directly inside the operating system's native vaults (**macOS Keychain** & **Windows Credential Manager**).
- **Hardened MCP Firewall**: Prevents rogue AI agent queries through a strict Read-Only mode, configurable blocked keywords, PL/SQL sandboxing, and context row limits.
- **Full Observability**: Live telemetry and audit log stream inspecting every tool invocation, latency measurement, query payload, and agent client ID.
- **Tactical SQL & PL/SQL Studio**: In-app schema browser and SQL query runner with real-time `DBMS_OUTPUT` streaming for debugging and schema verification.
- **Bilingual Experience**: Built-in English and Spanish localization with automatic system locale detection and persistent settings.

---

## Features

### 1. Pure Go Oracle Engine
- Direct TCP/TCPS connection support for **Oracle 11g, 12c, 19c, 21c, and 23ai**.
- Supports both modern `SERVICE_NAME` and legacy `SID` routing.
- **Assisted Configuration Import (`tnsnames.ora` & DBeaver)**:
  - Discovers and parses `tnsnames.ora` files (from `$TNS_ADMIN`, `$ORACLE_HOME`, or file picker), auto-populating Host, Port, Service Name/SID, and TCPS protocol.
  - Automatically imports Oracle connection definitions directly from your existing **DBeaver** workspace (`data-sources.json`).
- Native SSL/TLS (TCPS) encryption and **Oracle Wallet** (`cwallet.sso`) directory support for Oracle Autonomous Cloud Databases (ATP / ADW).
- Real-time connection testing with latency benchmarking and Oracle banner identification.

### 2. Multi-Layer MCP Security Firewall
- **Read-Only Enforcement (SELECT Only)**: Automatically denies destructive DDL and DML statements (`INSERT`, `UPDATE`, `DELETE`, `DROP`, `ALTER`, `TRUNCATE`, `CREATE`, `MERGE`, etc.).
- **Comment-Stripping Lexer**: Cleans comments (`--` and `/* ... */`) and string literals before validation to defeat bypass vectors.
- **Dynamic Keyword Blacklist**: Custom blacklists configurable directly from the interface.
- **PL/SQL Guardrail**: Toggle permission for agents to invoke anonymous PL/SQL execution (`oracle_execute_plsql`).
- **Context Protection Window**: Configurable maximum row count threshold to avoid flooding LLM token context windows.
- **Interactive Policy Simulator**: Test and validate how security policies evaluate arbitrary SQL queries in real-time.

### 3. Hardened MCP Transports
- **STDIO (recommended)**: `dbridge --mcp` — launched by the IDE, no network surface.
- **Local HTTP** (default port `8085`, bound to `127.0.0.1` only):
  - `POST /mcp`: Streamable-HTTP request/response endpoint (202 for notifications).
  - `GET /sse` + `POST /message?sessionId=...`: legacy SSE transport.
  - Every endpoint requires `Authorization: Bearer <token>` (token kept in the OS keychain, rotatable from the UI). Non-loopback `Host` and foreign `Origin` headers are rejected (DNS-rebinding / drive-by protection); bodies are capped at 4 MiB; SSE session IDs are random.
- Protocol negotiation: `2025-06-18`, `2025-03-26`, `2024-11-05`.

### 4. IDE & Agent Discovery (1-click)
The **MCP** dialog detects installed clients and registers dbridge (entry name `dbridge`; legacy `dbridge-oracle` entries are migrated):

| Client | File |
| :--- | :--- |
| VS Code / Insiders · GitHub Copilot | user `mcp.json` (`servers`) or workspace `.vscode/mcp.json` |
| IntelliJ / JetBrains · GitHub Copilot | `~/.config/github-copilot/intellij/mcp.json` (Windows: `%LOCALAPPDATA%\github-copilot\intellij\mcp.json`) |
| IntelliJ / JetBrains · Junie | `~/.junie/mcp/mcp.json` |
| OpenAI Codex (CLI + IDE extensions) | `~/.codex/config.toml` (`[mcp_servers.dbridge]`, honours `CODEX_HOME`) |
| GitHub Copilot CLI | `~/.copilot/mcp-config.json` |
| Claude Desktop, Cursor, Windsurf | their `mcpServers` files |

Files are merged (other servers untouched), written atomically, and the original is kept once as `*.dbridge.bak`. HTTP configs that embed the token are written with mode `0600`; workspace files never contain the token (VS Code prompts for it via `${input:dbridge-token}`). JetBrains AI Assistant is configured in its settings UI with the JSON shown in the dialog.

### 5. Persistent, Tamper-Evident Audit
- **Activity → MCP sessions** traces JSON-RPC over stdio, HTTP and SSE with method, tool, declared client, project, target, outcome and duration. Stdio and SSE have local correlation IDs; stateless HTTP calls are not grouped by client address.
- Expand an exchange to inspect its sanitized request and response. Credentials, opaque SQL rows, SSH output and private memory text are omitted rather than recorded verbatim.
- Desktop and stdio share a private local SQLite store in the configuration directory. **Settings → MCP trace retention** defaults to 30 days. Cleanup affects only the new trace store. **Verify integrity** checks the retained hash chain; this is not a signed or externally anchored record.
- **Legacy audit** still shows operator activity and historical JSONL logs. Clearing that view does not delete the original files.

### 6. SQL & PL/SQL Studio
- Interactive schema tree (Tables, Views, Stored Procedures, and Packages).
- Column definitions, Oracle data types, nullability, and primary key indicators.
- Tabular data grid with execution telemetry and CSV export.
- Retro CRT-style PL/SQL console capturing `DBMS_OUTPUT.PUT_LINE` output in real time.

---

### 7. Projects & Contexts
- A **project** groups several repositories (root folders) with the DB connections and SSH hosts that belong to it, an optional default DB connection, its hardening rules and its own memory layer. A folder can belong to only one project.
- The **global context** always exists. Connections and SSH hosts marked **Global** are visible from every context; the others are visible only inside the projects that link them. Resources created before projects existed are migrated as global, so nothing an agent could already see disappears.
- dbridge resolves the agent's context from `project_path` (or the stdio working directory): repository → the project containing it → global. Agents see global resources plus those linked to that project; `oracle_switch_connection` changes the DB only for that context and server session.
- **PROJECTS** page: repositories, linked resources, default DB, project memory, project rules and one-click agent setup for the project folder. A context selector at the top of the sidebar scopes the rest of the app.

### 8. Layered Project Memory (Engram-inspired)
- Memory is layered and inherited: **repo** (`<repo>/.dbridge/memory.db`), **project** (`~/.oramcp/memory/projects/<id>.db`) and **global** (`~/.oramcp/memory/global.db`). `mem_search` and `mem_context` aggregate every layer of the agent's context, closest first; a `topic_key` in a closer layer hides the same key in farther layers. SQLite, pure Go, no CGO. A `.dbridge/.gitignore` keeps the repository database out of Git.
- Agents write to the repo layer by default and may write to the project layer. Writes to the **global** layer are stored as **proposals** that the operator approves or rejects in the app; agents cannot update or delete global memories. The operator can promote a memory one layer up (repo → project → global).
- The project is resolved from `project_path` (or the stdio process working directory): the nearest folder containing `.dbridge/` or `.git`. The home directory and filesystem roots are refused.
- Agent-curated memories (`decision`, `architecture`, `bugfix`, `pattern`, `config`, `discovery`, `learning`) with accent-insensitive FTS5 search, `topic_key` upserts with version history, exact-duplicate deduplication, `<private>...</private>` redaction, conflict candidates judged by the agent, sessions with atomic summaries, and a size-bounded context digest (16 KiB by default).
- **MEMORY** page: inherited view with layer badges, per-layer browsing and editing, proposals inbox, promotion, sessions and relation judging.

### 9. Hardening Rules Repository
- Central rules store at `~/.oramcp/hardening.db`, managed **only** from the app. Agents can read rules but never change them.
- Three scopes: **global** (every project), **workspace** (a named group of root folders; applies to any repository under one of its roots) and **path** (a repository or folder and everything below it).
- Severity (`must`, `should`, `info`), priority, category, tags and enable toggle. A more specific rule replaces generic rules that share its `key` (e.g. a repository `tests` rule overrides the global `tests` rule).
- Workspaces are the projects described above. **RULES** page: global and path rule management, effective-rules preview for any folder, JSON export/import (merge or replace).

### 10. Agent Harness (mandatory contract for IDE agents)
- From a project's **Connect agent** tab, **Install** writes the DBridge contract into the instruction files GitHub Copilot (VS Code and IntelliJ) loads by itself: the mandatory session-start protocol (`hardening_get_rules`, `mem_context`), the methodology, an explicit exemption for tasks outside the codebase, and a snapshot of the MUST rules.
- Two levels, so rules are injected whether you open a multi-repo master folder or a single repository: every project root gets the workspace contract plus `.github/instructions/dbridge-repo-*.instructions.md` files (`applyTo` each repository, holding only the rules that repository adds), and every repository below a root gets its own contract.
- Files: `.github/copilot-instructions.md` (default), `AGENTS.md` (optional). Content lives between `<!-- dbridge:harness:begin … -->` / `<!-- dbridge:harness:end -->` markers; your own text is never touched. Each file shows *up to date*, *outdated*, *missing* or *edited by hand*; sync keeps hand-edited blocks unless you force it, and uninstall removes only DBridge content.
- Auto-sync rewrites the files when rules, the project or the harness settings change. *Keep out of git* lists written files in `.git/info/exclude`. Untagged entries, including legacy DBridge exclusions, are left in place; review and remove any obsolete legacy patterns manually.
- **Role agents** (optional): `.github/agents/dbridge-{orchestrator,explorer,implementer,verifier,reviewer}.agent.md` at both levels. The orchestrator delegates only for a named reason; explorer and reviewer are read-only. Each role has its own ordered model list (the name shown in Copilot's model picker; empty uses the chat's model) and reasoning effort, so cheap models handle reading and capable ones the decisions.
  DBridge protects the entire generated agent, including its YAML header. It never replaces an unmanaged file at the same path. If an older agent's header cannot be verified, review the file before using Force Sync or removing it manually.
- **VS Code hook** (optional, off by default): `.github/hooks/dbridge-advisory.json` at both levels, a VS Code Copilot harness hook (not the deprecated Local harness) that runs `dbridge hook` at session start. `dbridge hook` is advisory: it returns only `additionalContext` reminding the agent of the contract and session-start calls, never a permission decision, and DBridge never changes IDE settings.
- **Session-start compliance**: Activity and the project Connect agent tab show, per recorded MCP session, whether `hardening_get_rules` and `mem_context` both completed successfully before the first other MCP tool call (*observed*, *not observed*, or *insufficient evidence* when the session start is missing from retained traces). It is derived only from DBridge MCP traces and does not observe other IDE actions.
- Rule export files may include an optional `check`: `{"kind":"forbidden_path","glob":"**/generated/*.go"}`, `{"kind":"forbidden_diff","regex":"DEBUG"}`, or `{"kind":"command","argv":["formatter","--check"]}`. An omitted or null check is prompt-only. These are check definitions; importing a command never grants permission to execute it.
- `dbridge check [--staged] [--path <dir>]` checks effective rules against tracked changes. The default compares the working tree with HEAD; `--staged` checks the index, including the first commit. Path globs match changed destinations, not deletions. Regex checks inspect added text, not binary paths or unchanged renames. Exit codes: `0` no MUST violations, `1` MUST violation, `2` incomplete check. SHOULD violations are advisory.
- Use `dbridge check --path <dir> --approve-command <rule-id>` from an interactive terminal to approve the exact command for that repository and rule version; `--revoke-command <rule-id>` removes approval. Command checks invoke an executable directly rather than through a shell. Unapproved or timed-out commands fail with exit `2`. Staged commands run in a temporary tree of regular files materialized from the index (no symlinks, submodules, untracked dependencies or Git metadata); other approved commands run in the worktree. Approve only trusted commands: this is not an OS sandbox.
- In Projects → Connect agent → Git pre-commit, install or remove the optional hook for each repository separately. It runs `dbridge check --staged` and stops the commit when the check returns nonzero. Existing and edited hooks, custom `core.hooksPath`, and shared worktree hooks are left alone. To integrate manually, add `dbridge check --staged || exit $?` to a shell hook after ensuring `dbridge` is on its PATH.
- MCP: the server instructions state the contract is mandatory, and the `dbridge_start` prompt returns the protocol with the rules of a path.

## MCP Tools

dbridge exposes the following Model Context Protocol tools to connected AI models:

| Tool Name | Description | Parameters |
| :--- | :--- | :--- |
| `oracle_query` | Executes a sanitized SQL query against the active database. | `query` (string, required), `max_rows` (number, optional) |
| `oracle_execute_plsql` | Executes an anonymous PL/SQL block and captures `DBMS_OUTPUT`. | `block` (string, required) |
| `oracle_list_tables` | Lists all tables, views, and packages in the current database schema. | *none* |
| `oracle_describe_table`| Fetches table metadata: column names, types, nullable status, and PKs. | `table_name` (string, required) |
| `oracle_list_connections` | Lists the connections visible in the agent's context and the one in use: `{context, connections}`. | *none* |
| `oracle_switch_connection` | Switches the database used in the agent's context for this server session (only among visible connections). | `connection_id` (string, required) |
| `ssh_list_hosts` | Lists SSH hosts the operator exposed to MCP and their policy (no credentials). | *none* |
| `ssh_exec` | Runs one non-interactive command on an enabled host; returns exit code, stdout, stderr. | `command` (string, required), `host` (string, optional if one host) |
| `ssh_read_file` | Reads the beginning of a remote text file. | `path` (string, required), `max_bytes`, `host` |
| `ssh_list_dir` / `ssh_stat` | Lists a remote directory / returns metadata over SFTP. | `path` (required), `max_entries`, `host` |
| `ssh_write_file` | Atomically writes text (≤1 MiB) to a remote file. | `path`, `content` (required), `overwrite`, `host` |
| `ssh_mkdir` / `ssh_rename` / `ssh_delete` | Creates directories, moves paths, deletes files or empty dirs (recursive only in `full` mode). | `path` / `from`, `to`; `parents`, `overwrite`, `recursive`, `host` |
| `ssh_download` / `ssh_upload` | Transfers a file between the remote host and the agent's local project (never outside it, never credential files). | `remote_path`, `local_path` (required), `overwrite`, `project_path`, `host` |

Every `oracle_*` and `ssh_*` tool also accepts an optional `project_path` that selects the context (global + project resources). A connection or host outside the context is reported as not found. A `dbridge://capabilities` resource describes the tools, Oracle policy and enabled SSH hosts.

## SSH Bridge

Add machines in the **SSH** tab. An agent can then operate on them through MCP **without ever knowing the credentials**: dbridge authenticates on its behalf.

**Credentials.** Password or private key — OpenSSH, PEM (PKCS#1/#8/SEC1) and **PuTTY `.ppk` v2/v3** (RSA, Ed25519, ECDSA; encrypted keys with Argon2id/Argon2i or v2 SHA-1 KDF, MAC verified). The key file is read by the backend (it never round-trips through the UI) and stored, chunked, in the OS keychain together with the passphrase; the original file can be deleted. Nothing secret is written to `config.json`.

**Host key pinning.** *Test* connects and aborts the handshake **before sending credentials** if the host key is not pinned, showing its SHA256 fingerprint (and whether it matches `~/.ssh/known_hosts`). You confirm it once; afterwards any different key is refused as a possible MITM. Changing host/port revokes trust and MCP access.

**Explicit exposure.** A host is hidden from MCP until you enable it (requires a pinned key and stored credentials). Disabling it takes effect on the next tool call, also in already-running IDE STDIO processes (the config is reloaded when it changes).

**Per-host policy** (enforced server-side, never by the model):

| Mode | What the agent may run |
| :--- | :--- |
| `read_only` (default) | Curated inspection commands (`ls`, `cat`, `df`, `ps`, `systemctl status`, `journalctl`, `docker ps/logs`, `kubectl get` …) with dangerous flags blocked (`tail -f`, `find -exec/-delete`, `sort -o`, `journalctl --vacuum` …). No pipes, redirection, `$()`, backticks or newlines. Credential paths (`.ssh/`, `shadow`, `*.pem`, `.env`, `.aws/` …) refused. |
| `allowlist` | Only the command prefixes you list (e.g. `systemctl restart myapp`). No shell syntax. |
| `full` | Any command, including pipes and writes. |

Denied patterns (regex, defaults block `rm -rf /`, `mkfs`, `dd of=/dev/…`, shutdown/reboot, fork bombs, `curl | sh` …) apply in every mode; an invalid pattern fails closed. Each host also has a command timeout (the remote process is killed), an output cap per stream, and a commands-per-minute rate limit.

**Session hardening and resilience.** No PTY, no stdin, no environment, agent or port forwarding; keyboard-interactive only answers a single hidden password prompt. Connections are pooled per host with keepalives, idle eviction, a bound on concurrent sessions, and a single reconnect when a stale connection cannot open a session (a command that may have started is never retried).

**File manager (SFTP).** Files are managed over SFTP on the same pinned, pooled connection. Each host's policy adds file permissions, all **off by default** except reads: `allowFileRead` (list, stat, read, download), `allowFileWrite` (write, mkdir, rename, delete, upload), `allowFileTransfer` (download/upload between the host and the agent's local project — which must be inside the folder the MCP server was started in or inside a Hardening workspace root, never a folder the agent merely names; `.git/` and credential files are refused), `remoteRoots` (confine every remote path to these directories; checked on the canonical path after resolving symlinks, so `..` and symlinks cannot escape), `maxTransferMb` (default 50) and `transferTimeoutSeconds` (default 300). Credential paths are refused unless the host is in `full` mode. Writes and uploads go to a temporary name and are renamed into place; nothing is overwritten unless requested. The desktop app exposes the same operations to the operator (not limited by the agent policy, but audited as `sftp_*`). Raw SCP is not used: SFTP provides listing, metadata, rename and delete, and is WinSCP's default protocol.

Use a dedicated least-privilege account on each host: the policy limits what dbridge forwards, the remote OS permissions are the final boundary.


### Direct STDIO and Copilot inspection mode

The same binary opens the GUI without arguments and runs MCP with `--mcp` or `stdio`. No Python or shell wrapper is required. Auto-configuration writes `type: "stdio"` and the absolute executable path. The **Inspection** checkbox adds `--inspect` (which also hides SSH tools); **Hide SSH tools** adds `--no-ssh`.

Example `.vscode/mcp.json` (replace the path and profile ID):

```json
{
  "servers": {
    "dbridge": {
      "type": "stdio",
      "command": "/absolute/path/dbridge",
      "args": ["--mcp", "--inspect", "--connection", "PROFILE_ID", "--timeout", "30s"]
    }
  }
}
```

On Windows, use the absolute path to `dbridge.exe`. `--connection` accepts an existing profile ID and requires `--inspect`. Without it, inspection pins the active profile at process startup; restart to choose another. It does not change the saved active connection. Only `oracle_list_tables`, `oracle_describe_table` and `oracle_query` are exposed; direct calls to hidden tools are also rejected.

Inspection overrides write permissions, disables PL/SQL, and rejects database links and direct routine calls outside a conservative list of built-in SQL functions. `COUNT`, `NVL` and `UPPER` are supported; custom functions, schema-qualified routines and `UTL_HTTP.REQUEST` are blocked. Some valid SQL expressions, such as CTEs with explicit column lists, must be simplified in this mode.

MCP queries in inspection or `read_only` policy run in a transaction with `SET TRANSACTION READ ONLY` and always roll back. Queries fail closed if Oracle cannot establish this mode. Also use an Oracle user with `CREATE SESSION` and only the required read grants, without DML/DDL permissions or execution grants on write/network routines. Review views and synonyms: indirectly invoked autonomous routines can bypass transaction restrictions. Consequently, `oracle_query` retains `readOnlyHint: false`, even in inspection mode.

Schema and connection inspection tools advertise read-only, idempotent behavior. SQL and PL/SQL conservatively advertise potential destructive effects and external access; switching advertises an idempotent local state change. Annotations describe behavior; they neither grant permissions nor bypass client approvals. Table resources return schema metadata only, never data rows. Server instructions direct the agent to MCP tools and identify database results as data rather than instructions.

Tool arguments are validated on the server. `max_rows` must be a positive integer within the policy limit; its default is the smaller of 100 and that limit. A policy without a positive limit falls back to 500. Multiple SQL statements and incomplete literals/comments are rejected. Read-only validation also blocks `NEXTVAL`, `FOR UPDATE`, and PL/SQL functions in CTEs. `custom` and `full` policies retain their configured permissions for single SQL statements.

MCP operations default to a 30-second deadline; `--timeout` accepts positive durations up to `10m`. STDIO supports `notifications/cancelled`, continues reading during operations, and suppresses responses to explicitly cancelled requests. Cancellation propagates to the driver and cannot undo already committed operations in other modes. The pending queue is capped at 32 requests; input frames are capped at 10 MiB. Diagnostics go to stderr, stdout contains only JSON-RPC, and transport read/write failures are surfaced.

After replacing the executable, restart it through **MCP: List Servers** and run **MCP: Reset Cached Tools**. Check that Copilot calls MCP tools instead of running Python in the terminal. VS Code controls trust and tool approvals. Optional `sandboxEnabled` support on macOS/Linux needs access rules compatible with `.oramcp`, wallets, the system credential store and Oracle hosts; validate those dependencies before enabling it. See the [official VS Code MCP configuration reference](https://code.visualstudio.com/docs/agents/reference/mcp-configuration).

### Local code navigation over STDIO

Add `--code-root` and your repository's absolute Git worktree path to the STDIO
client arguments:

```bash
dbridge --mcp --code-root /absolute/path/to/repository
```

DBridge uses local Git at startup to validate the worktree root. This opt-in
exposes six tools:

- `code_explore`: takes a `query` of symbol names or words and returns up to 8
  declarations with source, callers, callees and the call paths among them.
- `code_symbols`: declarations; `source: true` adds their current source.
- `code_references`: syntactic occurrences.
- `code_calls`: outgoing calls from a named routine.
- `code_callers`: who calls a name, with the calling declaration.
- `code_impact`: transitive users of a declaration, `depth` 1–5 (default 3).

The last five take an exact `name`; all but `code_explore` accept a `limit`
(1–100, default 25). For example, call `code_impact` with `{"name":"Run"}`.

The client cannot change the repository or supply a file path. Each query
scans current working-tree files under the pinned root and reuses in-memory
analysis for unchanged files. Results contain relative paths and positions.
Source text is returned only by `code_explore` and by `code_symbols` with
`source`, up to 16 KB of source per declaration and 64 KB per response, and only from
files that still match the indexed content. `code_impact` follows proven calls
only and lists same-named unproven calls apart, so an empty result does not
prove that a change is safe. A match includes a `target` declaration, with its
repository-relative position, only when source alone proves a unique one. Other
matches have no `target`; the tool does not guess at dynamic dispatch. The tool
ignores symlinks, hidden paths, `vendor`, `node_modules` and untracked files
that Git ignores, such as build output. Tools are not enabled by default, in desktop HTTP, or in
`--inspect` mode. See the [supported languages](backend/codeintel/README.md).

### Project Memory & Hardening Tools

The memory and hardening tools accept an optional `project_path` (absolute path of the repository). It is **required over HTTP/SSE**, where the server cannot know the agent's working directory; over stdio it defaults to the process working directory. The `initialize` response includes instructions asking agents to call `hardening_get_rules` and `mem_context` at session start.

| Tool Name | Description | Parameters |
| :--- | :--- | :--- |
| `hardening_get_rules` | Effective baseline rules (global + workspace + folder) for the project. Read-only. | `format` (`markdown`\|`json`, optional) |
| `mem_current_project` | Returns the resolved context chain: `{path, repo, project, levels, stats}`. | *none* |
| `mem_save` | Saves a curated memory in a layer (`repo` default, `project`, or `global` as a proposal); `topic_key` upserts and keeps history; returns conflict candidates. Legacy `scope: personal` maps to `global`. | `title`, `type`, `content` (required), `layer`, `topic_key`, `scope`, `session_id` |
| `mem_search` | Accent-insensitive full-text search across every layer; each hit has `layer`. Without a repository only global memory is searched. | `query` (required), `type`, `scope`, `limit` |
| `mem_get` | Full memory with relations and optional version history. | `id` (required), `layer`, `include_history` |
| `mem_context` | Size-bounded digest with one section per layer (repo, project, global). | `max_bytes`, `compact` |
| `mem_update` | Updates a memory, versioning title/content changes. Refused on the global layer. | `id` (required), `layer`, `title`, `content`, `type`, `topic_key` |
| `mem_delete` | Soft-deletes a memory (restorable from the app). Refused on the global layer. | `id` (required), `layer` |
| `mem_session_start` / `mem_session_end` | Session lifecycle; ending stores the summary atomically. | `session_id`, `summary` |
| `mem_judge` | Records the verdict on a pending relation. Refused on the global layer. | `relation_id`, `relation` (required), `layer`, `reasoning`, `confidence` |
| `mem_save_prompt` | Stores the user request that motivated the work. | `content` (required), `session_id` |

---

## Desktop Code Explorer

**Code** in the sidebar explores one local Git repository inside the app. It is
independent of the MCP server: it needs no `--code-root` and gives agents no
access to anything.

1. Choose the repository root with the folder dialog. It is the only way to set
   or change it.
2. Check its status: last successful refresh, duration, counts and omitted files.
   A failed refresh keeps the last valid index and marks it as stale.
3. Search by symbol or word, or browse folders and open a file's declarations.
4. Open a declaration to see its references, callers, callees and transitive
   impact (up to three levels), and follow them.

Confirmed relations are listed apart from same-named uses with no proven
destination. An empty impact list does not prove that a change is safe. If a file
changes after you select one of its declarations, search again: the explorer does
not guess which declaration you meant. Nothing is executed, written or sent
anywhere, and the index lives in memory only.

## AI Client Setup

Open dbridge → **MCP :8085** in the top bar → **IDE & agent discovery**, pick the transport (STDIO recommended) and click **Configure** next to each detected client. Restart/reload the client (VS Code: *MCP: List Servers → Restart*); it discovers every Oracle and SSH tool through `tools/list`.

Manual STDIO entry (VS Code / Copilot JetBrains use `servers`; Claude, Cursor, Windsurf and Junie use `mcpServers`):

```json
{ "servers": { "dbridge": { "type": "stdio", "command": "/absolute/path/dbridge", "args": ["--mcp"] } } }
```

Codex (`~/.codex/config.toml`):

```toml
[mcp_servers.dbridge]
command = "/absolute/path/dbridge"
args = ["--mcp"]
startup_timeout_sec = 20
tool_timeout_sec = 120
```

HTTP (requires the desktop app running; token from the MCP dialog):

```json
{
  "inputs": [{ "type": "promptString", "id": "dbridge-token", "description": "DBridge MCP bearer token", "password": true }],
  "servers": { "dbridge": { "type": "http", "url": "http://127.0.0.1:8085/mcp", "headers": { "Authorization": "Bearer ${input:dbridge-token}" } } }
}
```

> **Breaking change:** the HTTP/SSE server now listens on `127.0.0.1` only and requires the bearer token. Re-run *Configure* for clients that used `http://localhost:8085/sse`.

---

## Security & Credential Storage

Passwords, SSH keys, passphrases and the HTTP token are never written in plaintext to configuration files; they live in the OS credential store via `go-keyring`:

- **macOS**: Keychain. **Windows**: Credential Manager (large SSH keys are split into chunks below its 2.5 KB item limit). **Linux**: Secret Service (GNOME Keyring / KWallet).

Metadata is persisted at `~/.oramcp/config.json` (`0600`), written atomically; an unreadable config is moved aside as `config.json.corrupt-<ts>` instead of being overwritten.

---

## Architecture

```
dbridge/
├── app.go                 # Wails Application Bridge & IPC Controllers
├── main.go                # Application Entrypoint & CLI Flag Dispatcher
├── backend/
│   ├── audit/             # Real-time Telemetry & In-Memory Audit Buffer
│   ├── config/            # Connection Profiles & Persistence Management
│   ├── db/                # Pure Go Oracle Engine (go-ora/v2) & PL/SQL Runner
│   ├── mcp/               # Model Context Protocol Server (SSE & Stdio)
│   ├── security/          # SQL Firewall, Tokenizer, & OS Vault Service
│   └── tests/             # Security and Unit Test Suites
├── frontend/
│   ├── src/
│   │   ├── components/    # Brutalist UI Views & Modals (Connections, Studio, etc.)
│   │   ├── i18n/          # Internationalization Engine (English / Español)
│   │   ├── App.tsx        # Main Application Container
│   │   └── main.tsx       # React 18 Mounting
└── build/                 # Wails Packaging Assets, Icons, and Binaries
```

---

## Installation & Building

### Prerequisites

- **Go**: 1.22 or higher
- **Node.js**: 18+ and npm
- **Wails CLI v2**:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### Development Mode

Run live reload for both backend Go code and React frontend:

```bash
# Clone the repository
git clone https://github.com/Kyberix/dbridge.git
cd dbridge

# Start development server with live reload
wails dev
```

For development or testing without the OS vault (for example with an isolated `HOME`, where macOS reports "keychain not found"), start with `DBRIDGE_SECRET_STORE=memory wails dev`. Secrets then live in process memory only and are lost on exit; never use it for real credentials you need to keep.

### Production Build

Package self-contained binaries:

```bash
# Build for current OS (macOS or Windows)
wails build -clean -tags gotreesitter_no_copyleft

# Output binary location:
# macOS:   build/bin/dbridge.app
# Windows: build/bin/dbridge.exe
```

### Running Test Suite

```bash
go test -v ./backend/...
```

### End-to-End Suite

`e2e_test.go` (build tag `e2e`) runs the real `App` against a disposable Oracle Free 23ai database and an OpenSSH server, both defined in `e2e/docker-compose.yml` (Docker or OrbStack). It uses an isolated `HOME` and an in-memory keychain, so your configuration and OS keychain are never touched. Agent traffic goes through the MCP HTTP transport with its bearer token. It covers: HTTP authentication, the desktop Oracle bindings (query, PL/SQL with `DBMS_OUTPUT`, schema browsing, error reporting), the agent-side read-only policy (blocked DML, multiple statements, invalid `max_rows`, disabled PL/SQL), connection visibility and switching, the MCP trace store and its hash chain, SSH host-key pinning, the operator's file manager, the agent's SSH command and file policy, revoking access, and project memory with `<private>` redaction.

```bash
docker compose -f e2e/docker-compose.yml up -d   # first run pulls ~1.5 GB
go test -tags e2e -run TestE2E -v -count=1 .
docker compose -f e2e/docker-compose.yml down -v
```

### Frontend Token Checks

The UI is skin-ready: every color must come from a token declared in `frontend/src/style.css`. Two gates enforce it:

```bash
cd frontend

# No color literals or palette classes outside the token layer, and no direct icon-library imports
npm run check:leaks

# Every color utility class resolves to a declared token
npm run check:tokens
```

### Skins

A skin changes color, iconography and fonts while keeping every feature and the layout identical. Each skin lives in `frontend/src/skins/<name>/`:

- `tokens.css` — overrides the design tokens declared in `frontend/src/style.css` (`:root` values), including geometry (`--radius-button`, `--radius-input`, `--radius-card`) and fonts (`--font-ui`, `--font-code`). If it ships font files, it declares their `@font-face` rules.
- `icons.ts` — exports the same icon names as `frontend/src/skins/default/icons.ts`, mapped to whatever glyphs the skin wants.
- `skin.json` — the build branding: `appName`, `tagline`, `logoLetter`, `brandUppercase`, `binary`, `mcpServer`, `windowTitle`, `htmlTitle`, `windowBackground`, `theme` (`dark` or `light`).

Build the UI or the full desktop app with a skin:

```bash
cd frontend
VITE_SKIN=proof npm run build

# full desktop app with the skin branding (binary name, window title, background, theme)
./scripts/build-skin.sh proof

# Windows executable with the skin branding (default or sdevtool)
./scripts/build-windows.sh sdevtool          # macOS, Linux or Git Bash
.\scripts\build-windows.ps1 -Skin sdevtool   # Windows PowerShell
```

`src/skins/default` is used when `VITE_SKIN` is unset and when `build-skin.sh` (or `build-windows.sh`/`build-windows.ps1`) gets no skin argument. `build-windows.sh` and `build-windows.ps1` write `build/bin/<binary>.exe` and accept `--arch amd64|arm64` (`-Arch amd64|arm64` in PowerShell) and `--nsis`/`-Installer` to generate the NSIS installer. The Windows build renders the custom window controls on the right side of the header. The `proof` skin exists to verify the boundary (blue palette, system typefaces, different glyphs).

---

## License

This project is licensed under the **GNU General Public License v3.0 (GPL-3.0)**.

See the [LICENSE](LICENSE) file for the complete license terms.

---

<p align="center">
  <strong>KYBERIX // ADVANCED TACTICAL SOFTWARE</strong><br />
  <em>Empowering developers and AI agents with robust, zero-compromise database connectivity.</em>
</p>
