package mcp

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/hardening"
	"oramcp/backend/models"
	"oramcp/backend/sshbridge"
	"oramcp/backend/storage"
)

// fakeFiles is an SSH executor that also implements the SFTP file operations.
// Remote paths are canonicalized as "/home/ops/<path>" for relative inputs.
type fakeFiles struct {
	fakeSSH
	calls     []string
	localPath string
}

func canon(p string) string {
	if strings.HasPrefix(p, "/") {
		return path.Clean(p)
	}
	return path.Join("/home/ops", p)
}

func (f *fakeFiles) run(op sshbridge.FileOp, guard sshbridge.FileGuard, paths ...string) error {
	for _, p := range paths {
		if guard != nil {
			if err := guard(op, canon(p)); err != nil {
				return err
			}
		}
	}
	f.calls = append(f.calls, string(op)+" "+strings.Join(paths, " "))
	return nil
}

func (f *fakeFiles) ListDir(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, p string, _ int, g sshbridge.FileGuard) (sshbridge.DirListing, error) {
	if err := f.run(sshbridge.OpList, g, p); err != nil {
		return sshbridge.DirListing{}, err
	}
	return sshbridge.DirListing{Path: canon(p), Entries: []sshbridge.RemoteFile{{Name: "app.log", Path: canon(p) + "/app.log", Size: 12}}}, nil
}

func (f *fakeFiles) Stat(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, p string, g sshbridge.FileGuard) (sshbridge.RemoteFile, error) {
	return sshbridge.RemoteFile{Path: canon(p)}, f.run(sshbridge.OpStat, g, p)
}

func (f *fakeFiles) WriteFile(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, p string, data []byte, _ bool, g sshbridge.FileGuard) (sshbridge.RemoteFile, error) {
	return sshbridge.RemoteFile{Path: canon(p), Size: int64(len(data))}, f.run(sshbridge.OpWrite, g, p)
}

func (f *fakeFiles) Mkdir(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, p string, _ bool, g sshbridge.FileGuard) (sshbridge.RemoteFile, error) {
	return sshbridge.RemoteFile{Path: canon(p), IsDir: true}, f.run(sshbridge.OpMkdir, g, p)
}

func (f *fakeFiles) Rename(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, from, to string, _ bool, g sshbridge.FileGuard) (sshbridge.RemoteFile, error) {
	return sshbridge.RemoteFile{Path: canon(to)}, f.run(sshbridge.OpRename, g, from, to)
}

func (f *fakeFiles) Remove(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, p string, _ bool, g sshbridge.FileGuard) error {
	return f.run(sshbridge.OpDelete, g, p)
}

func (f *fakeFiles) Download(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, remote, local string, _ int64, _ bool, g sshbridge.FileGuard) (int64, error) {
	f.localPath = local
	if err := f.run(sshbridge.OpDownload, g, remote); err != nil {
		return 0, err
	}
	return 5, os.WriteFile(local, []byte("hello"), 0o600)
}

func (f *fakeFiles) Upload(_ context.Context, _ models.SSHProfile, _ sshbridge.Credentials, local, remote string, _ int64, _ bool, g sshbridge.FileGuard) (sshbridge.RemoteFile, error) {
	f.localPath = local
	return sshbridge.RemoteFile{Path: canon(remote)}, f.run(sshbridge.OpUpload, g, remote)
}

type fileFixture struct {
	server  *MCPServer
	files   *fakeFiles
	cfg     *storage.ConfigManager
	project string
}

func newFileFixture(t *testing.T, mutate func(*models.SSHPolicy)) fileFixture {
	t.Helper()
	s, _, cfg, _ := sshTestServer(t)
	files := &fakeFiles{}
	s.SetSSHExecutor(files)

	p, ok := cfg.GetSSHProfile("web")
	if !ok {
		t.Fatal("profile web missing")
	}
	if mutate != nil {
		mutate(&p.Policy)
	}
	if _, err := cfg.SaveSSHProfile(p); err != nil {
		t.Fatalf("save policy: %v", err)
	}
	if saved, _ := cfg.GetSSHProfile("web"); !saved.MCPEnabled || saved.HostKeyFingerprint == "" {
		t.Fatalf("saving the policy must keep trust and MCP access: %+v", saved)
	}

	project := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(filepath.Join(project, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Simulate a stdio server started by the IDE inside the project.
	s.getwd = func() (string, error) { return project, nil }
	return fileFixture{server: s, files: files, cfg: cfg, project: project}
}

func TestSSHFileToolsListedWithPermissions(t *testing.T) {
	f := newFileFixture(t, nil)
	names := map[string]bool{}
	for _, tool := range f.server.getToolsList() {
		names[tool.Name] = true
	}
	for _, want := range []string{"ssh_list_dir", "ssh_stat", "ssh_write_file", "ssh_mkdir", "ssh_rename", "ssh_delete", "ssh_download", "ssh_upload", "ssh_exec", "ssh_read_file"} {
		if !names[want] {
			t.Errorf("missing tool %s", want)
		}
	}
	hosts, _ := call(t, f.server, "ssh_list_hosts", nil)
	for _, want := range []string{`"fileWrite": false`, `"fileTransfer": false`} {
		if !strings.Contains(hosts, want) {
			t.Errorf("ssh_list_hosts missing %s: %s", want, hosts)
		}
	}
}

func TestSSHFileToolsHiddenWithoutFileSupport(t *testing.T) {
	s, _, _, _ := sshTestServer(t) // plain executor without SFTP support
	for _, tool := range s.getToolsList() {
		if isSSHFileTool(tool.Name) {
			t.Fatalf("file tool %s offered by an executor without SFTP", tool.Name)
		}
	}
}

func TestSSHFileToolsDefaultPolicyAllowsReadsOnly(t *testing.T) {
	f := newFileFixture(t, nil)
	if text, isErr := call(t, f.server, "ssh_list_dir", map[string]interface{}{"path": "logs"}); isErr || !strings.Contains(text, "app.log") {
		t.Fatalf("list should be allowed by default: %s", text)
	}
	for _, tc := range []struct {
		tool string
		args map[string]interface{}
		want string
	}{
		{"ssh_write_file", map[string]interface{}{"path": "a.txt", "content": "x"}, "file writes are disabled"},
		{"ssh_mkdir", map[string]interface{}{"path": "d"}, "file writes are disabled"},
		{"ssh_rename", map[string]interface{}{"from": "a", "to": "b"}, "file writes are disabled"},
		{"ssh_delete", map[string]interface{}{"path": "a"}, "file writes are disabled"},
		{"ssh_download", map[string]interface{}{"remote_path": "a", "local_path": "a", "project_path": f.project}, "file transfers are disabled"},
	} {
		text, isErr := call(t, f.server, tc.tool, tc.args)
		if !isErr || !strings.Contains(text, "SECURITY BLOCKED") || !strings.Contains(text, tc.want) {
			t.Errorf("%s: expected block %q, got %s", tc.tool, tc.want, text)
		}
	}
	if len(f.files.calls) != 1 {
		t.Fatalf("blocked tools must not reach the host: %v", f.files.calls)
	}
}

func TestSSHFileToolsRemoteRootsUseCanonicalPaths(t *testing.T) {
	f := newFileFixture(t, func(p *models.SSHPolicy) {
		p.AllowFileWrite = true
		p.RemoteRoots = []string{"/home/ops/app"}
	})
	if text, isErr := call(t, f.server, "ssh_write_file", map[string]interface{}{"path": "app/config.yml", "content": "a: 1"}); isErr {
		t.Fatalf("write inside root: %s", text)
	}
	text, isErr := call(t, f.server, "ssh_write_file", map[string]interface{}{"path": "app/../other.yml", "content": "a: 1"})
	if !isErr || !strings.Contains(text, "SECURITY BLOCKED") {
		t.Fatalf("write escaping the root must be blocked: %s", text)
	}
	text, isErr = call(t, f.server, "ssh_rename", map[string]interface{}{"from": "app/a", "to": "/tmp/a"})
	if !isErr || !strings.Contains(text, "SECURITY BLOCKED") {
		t.Fatalf("rename out of the root must be blocked: %s", text)
	}
	text, isErr = call(t, f.server, "ssh_delete", map[string]interface{}{"path": "app", "recursive": true})
	if !isErr || !strings.Contains(text, "full mode") {
		t.Fatalf("recursive delete outside full mode must be blocked: %s", text)
	}
}

func TestSSHFileTransfersStayInsideProject(t *testing.T) {
	f := newFileFixture(t, func(p *models.SSHPolicy) {
		p.AllowFileWrite = true
		p.AllowFileTransfer = true
	})
	text, isErr := call(t, f.server, "ssh_download", map[string]interface{}{"remote_path": "app.log", "local_path": "logs.txt", "project_path": f.project})
	if isErr {
		t.Fatalf("download into project: %s", text)
	}
	if data, err := os.ReadFile(filepath.Join(f.project, "logs.txt")); err != nil || string(data) != "hello" {
		t.Fatalf("downloaded file missing: %v %q", err, data)
	}

	outside := filepath.Join(filepath.Dir(f.project), "outside.txt")
	for _, args := range []map[string]interface{}{
		{"remote_path": "a", "local_path": outside, "project_path": f.project},
		{"remote_path": "a", "local_path": "../outside.txt", "project_path": f.project},
	} {
		text, isErr = call(t, f.server, "ssh_download", args)
		if !isErr || !strings.Contains(text, "outside your project") {
			t.Fatalf("download outside project must be blocked: %s", text)
		}
	}

	secret := filepath.Join(f.project, ".env")
	if err := os.WriteFile(secret, []byte("TOKEN=x"), 0o600); err != nil {
		t.Fatal(err)
	}
	text, isErr = call(t, f.server, "ssh_upload", map[string]interface{}{"local_path": ".env", "remote_path": "env", "project_path": f.project})
	if !isErr || !strings.Contains(text, "credential") {
		t.Fatalf("uploading a secret file must be blocked: %s", text)
	}

	link := filepath.Join(f.project, "link.txt")
	if err := os.Symlink(outside, link); err == nil {
		_ = os.WriteFile(outside, []byte("x"), 0o600)
		text, isErr = call(t, f.server, "ssh_upload", map[string]interface{}{"local_path": "link.txt", "remote_path": "x", "project_path": f.project})
		if !isErr || !strings.Contains(text, "outside your project") {
			t.Fatalf("symlink escaping the project must be blocked: %s", text)
		}
	}

	if err := os.WriteFile(filepath.Join(f.project, "build.tar"), []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, isErr = call(t, f.server, "ssh_upload", map[string]interface{}{"local_path": "build.tar", "remote_path": "build.tar", "project_path": f.project}); isErr {
		t.Fatalf("upload from project: %s", text)
	}
}

func TestSSHTransfersRejectAgentChosenProjectOutsideTrustedRoots(t *testing.T) {
	f := newFileFixture(t, func(p *models.SSHPolicy) {
		p.AllowFileWrite = true
		p.AllowFileTransfer = true
	})
	other := filepath.Join(t.TempDir(), "documents")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "taxes.pdf"), []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	upload := map[string]interface{}{"local_path": "taxes.pdf", "remote_path": "x", "project_path": other}
	text, isErr := call(t, f.server, "ssh_upload", upload)
	if !isErr || !strings.Contains(text, "SECURITY BLOCKED") {
		t.Fatalf("agent-chosen project outside trusted roots must be blocked: %s", text)
	}
	text, isErr = call(t, f.server, "ssh_download", map[string]interface{}{"remote_path": "a", "local_path": "dropped.sh", "project_path": other})
	if !isErr {
		t.Fatalf("download into untrusted folder must be blocked: %s", text)
	}
	if _, err := os.Stat(filepath.Join(other, "dropped.sh")); !os.IsNotExist(err) {
		t.Fatal("blocked download must not create files")
	}

	// The operator trusts the folder by adding it to a hardening workspace.
	hard, err := hardening.Open(filepath.Join(t.TempDir(), "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer hard.Close()
	if _, err := hard.SaveWorkspace(hardening.Workspace{Name: "docs", Roots: []string{other}}); err != nil {
		t.Fatal(err)
	}
	f.server.AttachKnowledge(nil, hard)
	if text, isErr = call(t, f.server, "ssh_upload", upload); isErr {
		t.Fatalf("folder under an operator workspace root must be allowed: %s", text)
	}
}

func TestSSHDownloadRefusesGitInternals(t *testing.T) {
	f := newFileFixture(t, func(p *models.SSHPolicy) { p.AllowFileTransfer = true })
	if err := os.MkdirAll(filepath.Join(f.project, ".git", "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	text, isErr := call(t, f.server, "ssh_download", map[string]interface{}{"remote_path": "a", "local_path": ".git/hooks/pre-commit", "project_path": f.project})
	if !isErr || !strings.Contains(text, ".git") {
		t.Fatalf("writing into .git must be blocked: %s", text)
	}
}
