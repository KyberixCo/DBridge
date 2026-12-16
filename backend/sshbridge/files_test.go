package sshbridge

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/models"
)

type fileEnv struct {
	m      *Manager
	p      models.SSHProfile
	creds  Credentials
	root   string // remote (== local) directory served by the SFTP server
	server *testServer
}

func newFileEnv(t *testing.T) *fileEnv {
	t.Helper()
	server := startServer(t, "pw", nil)
	m := NewManager()
	t.Cleanup(m.Close)
	return &fileEnv{m: m, p: profileFor(server, models.SSHAuthPassword), creds: Credentials{Password: "pw"}, root: server.sftpRoot, server: server}
}

func (e *fileEnv) write(t *testing.T, rel, content string) string {
	t.Helper()
	full := filepath.Join(e.root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return full
}

func readLocal(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func noTemps(t *testing.T, dir string) {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".dbridge-") {
			t.Errorf("leftover temp file %s in %s", e.Name(), dir)
		}
	}
}

func TestListDirOrderingAndTruncation(t *testing.T) {
	e := newFileEnv(t)
	e.write(t, "b.txt", "b")
	e.write(t, "a.txt", "aa")
	e.write(t, "zdir/inner", "x")
	e.write(t, "adir/inner", "x")
	if err := os.Symlink("a.txt", filepath.Join(e.root, "link")); err != nil {
		t.Fatal(err)
	}
	got, err := e.m.ListDir(context.Background(), e.p, e.creds, ".", 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != e.root {
		t.Fatalf("relative path not resolved against remote home: %s vs %s", got.Path, e.root)
	}
	var names []string
	for _, en := range got.Entries {
		names = append(names, en.Name)
	}
	if strings.Join(names, ",") != "adir,zdir,a.txt,b.txt,link" || got.Truncated {
		t.Fatalf("unexpected order %v truncated=%v", names, got.Truncated)
	}
	for _, en := range got.Entries {
		if en.Name == "link" && (!en.IsLink || en.LinkTarget != "a.txt") {
			t.Fatalf("link not reported: %+v", en)
		}
		if en.Path != filepath.Join(e.root, en.Name) {
			t.Fatalf("bad path %s", en.Path)
		}
	}
	got, err = e.m.ListDir(context.Background(), e.p, e.creds, e.root, 3, nil)
	if err != nil || len(got.Entries) != 3 || !got.Truncated {
		t.Fatalf("truncation failed: %+v %v", got, err)
	}
	if _, err := e.m.ListDir(context.Background(), e.p, e.creds, filepath.Join(e.root, "missing"), 0, nil); err == nil {
		t.Fatal("missing directory listed")
	}
}

func TestStat(t *testing.T) {
	e := newFileEnv(t)
	full := e.write(t, "f.txt", "hello")
	rf, err := e.m.Stat(context.Background(), e.p, e.creds, full, nil)
	if err != nil || rf.Size != 5 || rf.IsDir || rf.Name != "f.txt" || rf.Path != full {
		t.Fatalf("%+v %v", rf, err)
	}
	rf, err = e.m.Stat(context.Background(), e.p, e.creds, e.root, nil)
	if err != nil || !rf.IsDir {
		t.Fatalf("%+v %v", rf, err)
	}
}

func TestReadFileTruncation(t *testing.T) {
	e := newFileEnv(t)
	full := e.write(t, "f.txt", "0123456789")
	data, trunc, err := e.m.ReadFile(context.Background(), e.p, e.creds, full, 4, nil)
	if err != nil || string(data) != "0123" || !trunc {
		t.Fatalf("%q %v %v", data, trunc, err)
	}
	data, trunc, err = e.m.ReadFile(context.Background(), e.p, e.creds, full, 10, nil)
	if err != nil || string(data) != "0123456789" || trunc {
		t.Fatalf("%q %v %v", data, trunc, err)
	}
	data, trunc, err = e.m.ReadFile(context.Background(), e.p, e.creds, "f.txt", 0, nil)
	if err != nil || string(data) != "0123456789" || trunc {
		t.Fatalf("default cap: %q %v %v", data, trunc, err)
	}
}

func TestWriteFile(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	target := filepath.Join(e.root, "out.txt")
	rf, err := e.m.WriteFile(ctx, e.p, e.creds, target, []byte("one"), false, nil)
	if err != nil || rf.Size != 3 || readLocal(t, target) != "one" {
		t.Fatalf("%+v %v", rf, err)
	}
	if _, err := e.m.WriteFile(ctx, e.p, e.creds, target, []byte("two"), false, nil); !errors.Is(err, ErrFileExists) {
		t.Fatalf("overwrite not refused: %v", err)
	}
	if readLocal(t, target) != "one" {
		t.Fatal("refused write changed the file")
	}
	if _, err := e.m.WriteFile(ctx, e.p, e.creds, target, []byte("two"), true, nil); err != nil || readLocal(t, target) != "two" {
		t.Fatalf("overwrite failed: %v", err)
	}
	noTemps(t, e.root)
	if _, err := e.m.WriteFile(ctx, e.p, e.creds, filepath.Join(e.root, "nodir", "x"), []byte("x"), false, nil); err == nil {
		t.Fatal("write into missing directory succeeded")
	}
}

func TestMkdirParents(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	deep := filepath.Join(e.root, "a", "b", "c")
	if _, err := e.m.Mkdir(ctx, e.p, e.creds, deep, false, nil); err == nil {
		t.Fatal("mkdir without parents created nested dirs")
	}
	rf, err := e.m.Mkdir(ctx, e.p, e.creds, deep, true, nil)
	if err != nil || !rf.IsDir || !exists(deep) {
		t.Fatalf("%+v %v", rf, err)
	}
	if _, err := e.m.Mkdir(ctx, e.p, e.creds, filepath.Join(e.root, "single"), false, nil); err != nil {
		t.Fatal(err)
	}
}

func TestRename(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	src := e.write(t, "src.txt", "S")
	dst := e.write(t, "dst.txt", "D")
	if _, err := e.m.Rename(ctx, e.p, e.creds, src, dst, false, nil); !errors.Is(err, ErrFileExists) {
		t.Fatalf("clobber not refused: %v", err)
	}
	if readLocal(t, dst) != "D" || !exists(src) {
		t.Fatal("refused rename changed state")
	}
	rf, err := e.m.Rename(ctx, e.p, e.creds, src, dst, true, nil)
	if err != nil || rf.Path != dst || readLocal(t, dst) != "S" || exists(src) {
		t.Fatalf("%+v %v", rf, err)
	}
	moved := filepath.Join(e.root, "moved.txt")
	if _, err := e.m.Rename(ctx, e.p, e.creds, dst, moved, false, nil); err != nil || !exists(moved) {
		t.Fatalf("plain rename: %v", err)
	}
	if _, err := e.m.Rename(ctx, e.p, e.creds, filepath.Join(e.root, "ghost"), filepath.Join(e.root, "x"), false, nil); err == nil {
		t.Fatal("renamed a missing file")
	}
}

func TestRemove(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	f := e.write(t, "f.txt", "x")
	if err := e.m.Remove(ctx, e.p, e.creds, f, false, nil); err != nil || exists(f) {
		t.Fatalf("file not removed: %v", err)
	}
	empty := filepath.Join(e.root, "empty")
	_ = os.Mkdir(empty, 0o755)
	if err := e.m.Remove(ctx, e.p, e.creds, empty, false, nil); err != nil || exists(empty) {
		t.Fatalf("empty dir not removed: %v", err)
	}
	e.write(t, "tree/a/b/file", "x")
	e.write(t, "tree/top", "x")
	tree := filepath.Join(e.root, "tree")
	if err := e.m.Remove(ctx, e.p, e.creds, tree, false, nil); err == nil || !exists(tree) {
		t.Fatalf("non-empty dir removed without recursive: %v", err)
	}
	if err := e.m.Remove(ctx, e.p, e.creds, tree, true, nil); err != nil || exists(tree) {
		t.Fatalf("recursive remove failed: %v", err)
	}
}

func TestRemoveRecursiveDoesNotFollowSymlinks(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	outside := t.TempDir()
	keep := filepath.Join(outside, "keep.txt")
	_ = os.WriteFile(keep, []byte("precious"), 0o644)
	e.write(t, "tree/file", "x")
	if err := os.Symlink(outside, filepath.Join(e.root, "tree", "escape")); err != nil {
		t.Fatal(err)
	}
	if err := e.m.Remove(ctx, e.p, e.creds, filepath.Join(e.root, "tree"), true, nil); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(e.root, "tree")) {
		t.Fatal("tree still present")
	}
	if readLocal(t, keep) != "precious" {
		t.Fatal("symlink target was deleted")
	}
	// Removing the link itself leaves its target.
	link := filepath.Join(e.root, "lnk")
	_ = os.Symlink(outside, link)
	if err := e.m.Remove(ctx, e.p, e.creds, link, false, nil); err != nil || exists(link) || !exists(keep) {
		t.Fatalf("link removal wrong: %v", err)
	}
}

func TestDownload(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	remote := e.write(t, "r.bin", "payload")
	local := filepath.Join(t.TempDir(), "got.bin")
	n, err := e.m.Download(ctx, e.p, e.creds, remote, local, 0, false, nil)
	if err != nil || n != 7 || readLocal(t, local) != "payload" {
		t.Fatalf("%d %v", n, err)
	}
	if info, _ := os.Stat(local); info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode())
	}
	if _, err := e.m.Download(ctx, e.p, e.creds, remote, local, 0, false, nil); !errors.Is(err, ErrFileExists) {
		t.Fatalf("overwrite not refused: %v", err)
	}
	_ = os.WriteFile(remote, []byte("newer"), 0o644)
	if _, err := e.m.Download(ctx, e.p, e.creds, remote, local, 0, true, nil); err != nil || readLocal(t, local) != "newer" {
		t.Fatalf("overwrite download: %v", err)
	}
	noTemps(t, filepath.Dir(local))
	if _, err := e.m.Download(ctx, e.p, e.creds, e.root, filepath.Join(filepath.Dir(local), "dir"), 0, false, nil); err == nil {
		t.Fatal("downloaded a directory")
	}
}

func TestDownloadSizeCapCleansTemp(t *testing.T) {
	e := newFileEnv(t)
	remote := e.write(t, "big", strings.Repeat("x", 100))
	dir := t.TempDir()
	local := filepath.Join(dir, "big")
	if _, err := e.m.Download(context.Background(), e.p, e.creds, remote, local, 10, false, nil); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("size cap not enforced: %v", err)
	}
	if exists(local) {
		t.Fatal("partial file left behind")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("temp files left: %v", entries)
	}
}

func TestUpload(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	local := filepath.Join(t.TempDir(), "up.txt")
	_ = os.WriteFile(local, []byte("uploaded"), 0o644)
	target := filepath.Join(e.root, "dest.txt")
	rf, err := e.m.Upload(ctx, e.p, e.creds, local, target, 0, false, nil)
	if err != nil || rf.Size != 8 || readLocal(t, target) != "uploaded" {
		t.Fatalf("%+v %v", rf, err)
	}
	if _, err := e.m.Upload(ctx, e.p, e.creds, local, target, 0, false, nil); !errors.Is(err, ErrFileExists) {
		t.Fatalf("overwrite not refused: %v", err)
	}
	_ = os.WriteFile(local, []byte("v2"), 0o644)
	if _, err := e.m.Upload(ctx, e.p, e.creds, local, target, 0, true, nil); err != nil || readLocal(t, target) != "v2" {
		t.Fatalf("overwrite upload: %v", err)
	}
	noTemps(t, e.root)
	if _, err := e.m.Upload(ctx, e.p, e.creds, filepath.Join(t.TempDir(), "nope"), target, 0, true, nil); err == nil {
		t.Fatal("uploaded a missing file")
	}
}

func TestUploadSizeCap(t *testing.T) {
	e := newFileEnv(t)
	local := filepath.Join(t.TempDir(), "big")
	_ = os.WriteFile(local, bytes.Repeat([]byte("x"), 100), 0o644)
	target := filepath.Join(e.root, "big")
	if _, err := e.m.Upload(context.Background(), e.p, e.creds, local, target, 10, false, nil); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("size cap not enforced: %v", err)
	}
	if exists(target) {
		t.Fatal("remote file created")
	}
	noTemps(t, e.root)
}

func TestGuardRejectionLeavesFilesUntouched(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	f := e.write(t, "keep.txt", "original")
	other := filepath.Join(e.root, "other.txt")
	deny := func(FileOp, string) error { return errors.New("denied by test") }
	local := filepath.Join(t.TempDir(), "l")
	_ = os.WriteFile(local, []byte("x"), 0o644)

	if _, err := e.m.WriteFile(ctx, e.p, e.creds, f, []byte("hacked"), true, deny); err == nil || err.Error() != "denied by test" {
		t.Fatalf("write not guarded: %v", err)
	}
	if err := e.m.Remove(ctx, e.p, e.creds, f, true, deny); err == nil {
		t.Fatal("remove not guarded")
	}
	if _, err := e.m.Rename(ctx, e.p, e.creds, f, other, true, deny); err == nil || exists(other) {
		t.Fatal("rename not guarded")
	}
	if _, err := e.m.Mkdir(ctx, e.p, e.creds, other, true, deny); err == nil || exists(other) {
		t.Fatal("mkdir not guarded")
	}
	if _, err := e.m.Upload(ctx, e.p, e.creds, local, other, 0, true, deny); err == nil || exists(other) {
		t.Fatal("upload not guarded")
	}
	if _, err := e.m.Download(ctx, e.p, e.creds, f, filepath.Join(filepath.Dir(local), "d"), 0, true, deny); err == nil || exists(filepath.Join(filepath.Dir(local), "d")) {
		t.Fatal("download not guarded")
	}
	if _, _, err := e.m.ReadFile(ctx, e.p, e.creds, f, 0, deny); err == nil {
		t.Fatal("read not guarded")
	}
	if _, err := e.m.ListDir(ctx, e.p, e.creds, e.root, 0, deny); err == nil {
		t.Fatal("list not guarded")
	}
	if _, err := e.m.Stat(ctx, e.p, e.creds, f, deny); err == nil {
		t.Fatal("stat not guarded")
	}
	if readLocal(t, f) != "original" {
		t.Fatal("file was modified despite guard")
	}
	noTemps(t, e.root)
}

func TestGuardReceivesOpAndCanonicalPaths(t *testing.T) {
	e := newFileEnv(t)
	e.write(t, "a.txt", "x")
	type call struct {
		op FileOp
		p  string
	}
	var calls []call
	guard := func(op FileOp, p string) error { calls = append(calls, call{op, p}); return nil }
	if _, err := e.m.Rename(context.Background(), e.p, e.creds, "sub/../a.txt", "./b.txt", false, guard); err != nil {
		t.Fatal(err)
	}
	want := []call{{OpRename, filepath.Join(e.root, "a.txt")}, {OpRename, filepath.Join(e.root, "b.txt")}}
	if len(calls) != 2 || calls[0] != want[0] || calls[1] != want[1] {
		t.Fatalf("unexpected guard calls %v", calls)
	}
}

func TestSymlinkEscapeIsCaughtByRootGuard(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	outside := t.TempDir()
	secret := filepath.Join(outside, "notes.txt")
	_ = os.WriteFile(secret, []byte("outside"), 0o644)
	jail := filepath.Join(e.root, "jail")
	_ = os.Mkdir(jail, 0o755)
	if err := os.Symlink(outside, filepath.Join(jail, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(jail, "filelink")); err != nil {
		t.Fatal(err)
	}
	policy := models.DefaultSSHPolicy()
	policy.AllowFileWrite = true
	policy.RemoteRoots = []string{jail}
	guard := PolicyGuard(policy)

	if _, _, err := e.m.ReadFile(ctx, e.p, e.creds, filepath.Join(jail, "escape", "notes.txt"), 0, guard); err == nil || !strings.Contains(err.Error(), "outside the allowed remote roots") {
		t.Fatalf("escape via directory link not caught: %v", err)
	}
	if _, _, err := e.m.ReadFile(ctx, e.p, e.creds, filepath.Join(jail, "filelink"), 0, guard); err == nil {
		t.Fatal("escape via file link not caught")
	}
	if _, err := e.m.WriteFile(ctx, e.p, e.creds, filepath.Join(jail, "escape", "new.txt"), []byte("x"), true, guard); err == nil || exists(filepath.Join(outside, "new.txt")) {
		t.Fatal("write escaped the root")
	}
	// A real file inside the root still works, and the link itself may be deleted.
	_ = os.WriteFile(filepath.Join(jail, "ok.txt"), []byte("fine"), 0o644)
	if data, _, err := e.m.ReadFile(ctx, e.p, e.creds, filepath.Join(jail, "ok.txt"), 0, guard); err != nil || string(data) != "fine" {
		t.Fatalf("%q %v", data, err)
	}
	if err := e.m.Remove(ctx, e.p, e.creds, filepath.Join(jail, "escape"), false, guard); err != nil || !exists(secret) || exists(filepath.Join(jail, "escape")) {
		t.Fatalf("link removal: %v", err)
	}
}

func TestPolicyGuardBlocksWritesByDefault(t *testing.T) {
	e := newFileEnv(t)
	f := e.write(t, "f.txt", "x")
	guard := PolicyGuard(e.p.Policy)
	if _, _, err := e.m.ReadFile(context.Background(), e.p, e.creds, f, 0, guard); err != nil {
		t.Fatalf("default policy should allow reads: %v", err)
	}
	if err := e.m.Remove(context.Background(), e.p, e.creds, f, false, guard); err == nil || !exists(f) {
		t.Fatal("delete allowed by default policy")
	}
}

func TestFileOpsShareRateLimitAndPool(t *testing.T) {
	e := newFileEnv(t)
	e.p.Policy.MaxCommandsPerMinute = 3
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if _, err := e.m.ListDir(ctx, e.p, e.creds, e.root, 0, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.m.Exec(ctx, e.p, e.creds, "echo x"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.Stat(ctx, e.p, e.creds, e.root, nil); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("rate limit not applied to file ops: %v", err)
	}
	if n := e.server.connections.Load(); n != 1 {
		t.Fatalf("expected one pooled connection, got %d", n)
	}
}

func TestFileOpsReconnectOnStaleTransport(t *testing.T) {
	e := newFileEnv(t)
	ctx := context.Background()
	if _, err := e.m.ListDir(ctx, e.p, e.creds, e.root, 0, nil); err != nil {
		t.Fatal(err)
	}
	e.server.dropAll()
	if _, err := e.m.Stat(ctx, e.p, e.creds, e.root, nil); err != nil {
		t.Fatalf("did not reconnect: %v", err)
	}
}

func TestFileOpsRejectUntrustedHost(t *testing.T) {
	e := newFileEnv(t)
	e.p.HostKeyFingerprint = ""
	if _, err := e.m.ListDir(context.Background(), e.p, e.creds, e.root, 0, nil); !errors.Is(err, ErrHostKeyNotTrusted) {
		t.Fatalf("untrusted host accepted: %v", err)
	}
}
