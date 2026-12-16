# SSH File Manager (SFTP) for the SSH Bridge

Objective: extend the existing SSH bridge (`backend/sshbridge`, from `origin/feat/ssh-bridge`) with remote file management over SFTP, for MCP agents (policy-guarded) and for the desktop operator (unrestricted), backend only.
Branch: `feat/project-memory-hardening` (rebased onto `origin/feat/ssh-bridge`) · Delivery: ask-on-risk · Test runner: `go test ./backend/...`.

## Specs

- **S1 — Remote file operations (SFTP).** User: "Siendo ambicioso si integras un gestor de archivos por SCP seria tambien muy util. De momento enfocate en la implementacion a nivel de backend ya que el frontend de esta aplicacion requiere un rediseño debido a la adicion de los nuevos features"
  - Implemented over SFTP (`github.com/pkg/sftp v1.13.13`) on the existing pooled, host-key-pinned `*ssh.Client` (one pooled session slot per operation, the profile rate limit applies to every operation). SCP protocol fallback is out of scope (assumption: target servers provide the `sftp` subsystem, as WinSCP's default).
  - Operations: list directory, stat, read file, write file, mkdir (optionally with parents), rename (optional overwrite), remove (file or empty dir; recursive only when requested), download (remote → local file, written to a temp file then renamed, mode 0600), upload (local → remote, written to a temp name then renamed).
  - Remote paths: relative paths resolve against the remote home (SFTP working dir); every path is canonicalized to an absolute clean path; for existing paths symlinks are resolved (`RealPath`); for new paths the parent is resolved and the base name appended.
  - Metadata ops use `TimeoutSeconds`; transfers use `TransferTimeoutSeconds`. Transfers and reads stop at the byte cap.
- **S2 — Per-host file policy.** User: "la idea es que funcione como un puente asi como lo hace con la base de datos, entonces en la app selecciono una conexion, la autentico y atraves del MCP el agente interactua con la terminal remota sin conocer credenciales."
  - New `models.SSHPolicy` fields (additive, JSON lowerCamelCase): `allowFileWrite bool` (default false), `allowFileTransfer bool` (default false), `remoteRoots []string` (default empty = no root restriction), `maxTransferMb int` (default 50, clamp 1..2048), `transferTimeoutSeconds int` (default 300, clamp 10..3600). `NormalizePolicy` fills/clamps them; `ValidatePolicy` rejects relative or empty remote roots.
  - `AuthorizeFileOp(op, resolvedPath, policy)`: list/stat/read/download need `AllowFileRead`; write/mkdir/rename/delete need `AllowFileWrite`; download/upload also need `AllowFileTransfer`; credential paths (`IsSensitivePath`) refused unless mode `full`; when `RemoteRoots` is set the resolved path must be equal to or below one root (segment-based, not string prefix); deleting a root itself is refused.
  - The operator (desktop app bindings) is not subject to the policy.
- **S3 — MCP tools.** Agents never see credentials (DBridge resolves them from the OS keychain). New tools, hidden when SSH is disabled or in inspection mode, each audited like `ssh_exec` (Kind `ssh`, target, allowed/blocked reason, bytes): `ssh_list_dir`, `ssh_stat`, `ssh_write_file` (text content, ≤1 MiB), `ssh_mkdir`, `ssh_rename`, `ssh_delete` (recursive only in `full` mode), `ssh_download`, `ssh_upload`. Local paths for transfers must resolve inside the agent's project (`project_path` or process cwd, resolved like project memory) and must not be sensitive; downloads never overwrite unless `overwrite=true`. `ssh_list_hosts` reports the new file permissions. Existing tools keep their behavior.
- **S4 — Operator bindings.** Wails bindings for a future file-manager UI: `SSHFilesList`, `SSHFilesStat`, `SSHFilesReadText`, `SSHFilesWriteText`, `SSHFilesMkdir`, `SSHFilesRename`, `SSHFilesDelete`, `SSHFilesDownload` (save dialog), `SSHFilesUpload` (open dialog). No frontend work.
- **S5 — Docs.** README.md / README.es.md list the new tools and policy fields.

## Tasks

| ID | Specs | Route | Status | Commit |
| --- | --- | --- | --- | --- |
| T1 | S1, S2 | delegated (context backstop; `backend/sshbridge/files*.go`, `filepolicy*.go`, `models.SSHPolicy`) | pending | |
| T2 | S3 | inline (`backend/mcp/ssh_files.go`) | pending | |
| T3 | S4 | inline (`app_ssh_files.go`, regenerate wailsjs) | pending | |
| T4 | S5 | inline | pending | |

## Contracts (`backend/sshbridge`)

```go
type FileOp string
const (OpList FileOp = "list"; OpStat = "stat"; OpRead = "read"; OpWrite = "write"; OpMkdir = "mkdir"; OpRename = "rename"; OpDelete = "delete"; OpDownload = "download"; OpUpload = "upload")
type RemoteFile struct{ Name, Path, Mode, LinkTarget string; Size int64; IsDir, IsLink bool; ModTime time.Time } // json lowerCamelCase
type DirListing struct{ Path string; Entries []RemoteFile; Truncated bool }
// FileGuard is called with each canonical remote path before the operation touches it; a non-nil error aborts it.
type FileGuard func(op FileOp, remotePath string) error
func AuthorizeFileOp(op FileOp, remotePath string, policy models.SSHPolicy) (bool, string)
func PolicyGuard(policy models.SSHPolicy) FileGuard // wraps AuthorizeFileOp; error text = reason
func (m *Manager) ListDir(ctx context.Context, p models.SSHProfile, c Credentials, path string, max int, guard FileGuard) (DirListing, error) // dirs first, then name; max<=0 → 1000
func (m *Manager) Stat(ctx, p, c, path string, guard FileGuard) (RemoteFile, error)
func (m *Manager) ReadFile(ctx, p, c, path string, maxBytes int64, guard FileGuard) ([]byte, bool, error) // truncated flag
func (m *Manager) WriteFile(ctx, p, c, path string, data []byte, overwrite bool, guard FileGuard) (RemoteFile, error)
func (m *Manager) Mkdir(ctx, p, c, path string, parents bool, guard FileGuard) (RemoteFile, error)
func (m *Manager) Rename(ctx, p, c, from, to string, overwrite bool, guard FileGuard) (RemoteFile, error)
func (m *Manager) Remove(ctx, p, c, path string, recursive bool, guard FileGuard) error
func (m *Manager) Download(ctx, p, c, remotePath, localPath string, maxBytes int64, overwrite bool, guard FileGuard) (int64, error)
func (m *Manager) Upload(ctx, p, c, localPath, remotePath string, maxBytes int64, overwrite bool, guard FileGuard) (RemoteFile, error)
var ErrFileTooLarge, ErrFileExists error
```

`guard == nil` means unrestricted (operator). `maxBytes <= 0` means `MaxTransferMB` of the profile policy.

## Log

- **L1 (2026-12-16, user, verbatim):** "hay un detalle que me preocupa, no se que pasó con la funcion de SSH, parece que no se hizo commit, te comento, la idea es que funcione como un puente asi como lo hace con la base de datos, entonces en la app selecciono una conexion, la autentico y atraves del MCP el agente interactua con la terminal remota sin conocer credenciales. Para esto tambien es necesario contar con soporte integrado de accesos con certificados ppk como lo hace winscp. Siendo ambicioso si integras un gestor de archivos por SCP seria tambien muy util. De momento enfocate en la implementacion a nivel de backend ya que el frontend de esta aplicacion requiere un rediseño debido a la adicion de los nuevos features"
- **L2:** Evidence: SSH work was committed and pushed as `origin/feat/ssh-bridge` (`41ef0c4`, `1efb616 Hardness`, `8714eed Add SSH Bridge support`), never merged into `main`; it already provides profiles, password/OpenSSH/PEM/PuTTY PPK v2+v3 keys, keychain secrets, host-key pinning, pooled connections, rate limit, per-host command policy, audit, and `ssh_list_hosts`/`ssh_exec`/`ssh_read_file`. Its tests pass. `feat/project-memory-hardening` was rebased onto it (backup: `backup/project-memory-hardening-pre-rebase`); knowledge tools hidden in inspection mode to keep its 3-tool contract.
- **L3:** Decision: SFTP instead of raw SCP (listing/stat/rename/delete need SFTP; WinSCP default). Agent file powers off by default. Added `github.com/pkg/sftp v1.13.13` (go 1.25), which bumped `golang.org/x/crypto` to v0.54.0 and `x/text` to v0.40.0.
