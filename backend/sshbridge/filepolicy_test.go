package sshbridge

import (
	"testing"

	"oramcp/backend/models"
)

func filePolicy(mut func(*models.SSHPolicy)) models.SSHPolicy {
	p := models.DefaultSSHPolicy()
	if mut != nil {
		mut(&p)
	}
	return p
}

func TestAuthorizeFileOpFlags(t *testing.T) {
	all := []FileOp{OpList, OpStat, OpRead, OpWrite, OpMkdir, OpRename, OpDelete, OpDownload, OpUpload}
	tests := []struct {
		name  string
		mut   func(*models.SSHPolicy)
		allow map[FileOp]bool
	}{
		{"defaults allow read only", nil,
			map[FileOp]bool{OpList: true, OpStat: true, OpRead: true}},
		{"read disabled", func(p *models.SSHPolicy) { p.AllowFileRead = false }, map[FileOp]bool{}},
		{"write enabled", func(p *models.SSHPolicy) { p.AllowFileWrite = true },
			map[FileOp]bool{OpList: true, OpStat: true, OpRead: true, OpWrite: true, OpMkdir: true, OpRename: true, OpDelete: true}},
		{"transfer only", func(p *models.SSHPolicy) { p.AllowFileTransfer = true },
			map[FileOp]bool{OpList: true, OpStat: true, OpRead: true, OpDownload: true}},
		{"write and transfer", func(p *models.SSHPolicy) { p.AllowFileWrite, p.AllowFileTransfer = true, true },
			map[FileOp]bool{OpList: true, OpStat: true, OpRead: true, OpWrite: true, OpMkdir: true, OpRename: true, OpDelete: true, OpDownload: true, OpUpload: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := filePolicy(tt.mut)
			for _, op := range all {
				ok, reason := AuthorizeFileOp(op, "/srv/app/file.txt", policy)
				if ok != tt.allow[op] || reason == "" {
					t.Errorf("%s: got %v (%s), want %v", op, ok, reason, tt.allow[op])
				}
			}
		})
	}
}

func TestAuthorizeFileOpSensitivePaths(t *testing.T) {
	paths := []string{"/home/u/.ssh/id_rsa", "/etc/shadow", "/app/.env", "/home/u/.aws/credentials", "/etc/ssl/private/x.pem"}
	for _, p := range paths {
		if ok, _ := AuthorizeFileOp(OpRead, p, filePolicy(nil)); ok {
			t.Errorf("%s readable in read-only mode", p)
		}
		full := filePolicy(func(p *models.SSHPolicy) { p.Mode = models.SSHModeFull })
		if ok, reason := AuthorizeFileOp(OpRead, p, full); !ok {
			t.Errorf("%s refused in full mode: %s", p, reason)
		}
	}
}

func TestAuthorizeFileOpRoots(t *testing.T) {
	policy := filePolicy(func(p *models.SSHPolicy) {
		p.AllowFileWrite = true
		p.RemoteRoots = []string{"/srv/app", "/var/data/"}
	})
	tests := []struct {
		op    FileOp
		path  string
		allow bool
	}{
		{OpRead, "/srv/app", true},
		{OpRead, "/srv/app/sub/file", true},
		{OpRead, "/var/data/x", true},
		{OpRead, "/srv/application/file", false},
		{OpRead, "/srv", false},
		{OpRead, "/etc/passwd", false},
		{OpRead, "/srv/app/../etc/passwd", false},
		{OpRead, "relative/path", false},
		{OpWrite, "/srv/app", true},
		{OpDelete, "/srv/app/sub", true},
		{OpDelete, "/srv/app", false},
		{OpDelete, "/var/data", false},
	}
	for _, tt := range tests {
		ok, reason := AuthorizeFileOp(tt.op, tt.path, policy)
		if ok != tt.allow || reason == "" {
			t.Errorf("%s %s: got %v (%s), want %v", tt.op, tt.path, ok, reason, tt.allow)
		}
	}
	// A nested root is still protected from deletion.
	nested := filePolicy(func(p *models.SSHPolicy) {
		p.AllowFileWrite = true
		p.RemoteRoots = []string{"/srv", "/srv/app"}
	})
	if ok, _ := AuthorizeFileOp(OpDelete, "/srv/app", nested); ok {
		t.Error("nested root deletable")
	}
}

func TestPolicyGuardReturnsReason(t *testing.T) {
	guard := PolicyGuard(filePolicy(nil))
	if err := guard(OpRead, "/srv/x"); err != nil {
		t.Fatal(err)
	}
	err := guard(OpWrite, "/srv/x")
	if err == nil || err.Error() != "file writing is disabled for this host" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFilePolicyNormalizeAndValidate(t *testing.T) {
	n := NormalizePolicy(models.SSHPolicy{RemoteRoots: []string{"/srv//app/", " /var/./data "}})
	if n.MaxTransferMB != 50 || n.TransferTimeoutSeconds != 300 {
		t.Fatalf("defaults not applied: %+v", n)
	}
	if len(n.RemoteRoots) != 2 || n.RemoteRoots[0] != "/srv/app" || n.RemoteRoots[1] != "/var/data" {
		t.Fatalf("roots not cleaned: %v", n.RemoteRoots)
	}
	n = NormalizePolicy(models.SSHPolicy{MaxTransferMB: 99999, TransferTimeoutSeconds: 1})
	if n.MaxTransferMB != 2048 || n.TransferTimeoutSeconds != 10 {
		t.Fatalf("not clamped: %+v", n)
	}
	if NormalizePolicy(models.SSHPolicy{}).RemoteRoots == nil {
		t.Fatal("remote roots should normalize to an empty slice")
	}
	for _, roots := range [][]string{{""}, {"  "}, {"relative"}, {"/ok", "../up"}} {
		if err := ValidatePolicy(models.SSHPolicy{RemoteRoots: roots}); err == nil {
			t.Errorf("roots %v accepted", roots)
		}
	}
	if err := ValidatePolicy(models.SSHPolicy{RemoteRoots: []string{"/srv/app"}}); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultPolicyFileFields(t *testing.T) {
	d := models.DefaultSSHPolicy()
	if d.AllowFileWrite || d.AllowFileTransfer || len(d.RemoteRoots) != 0 || d.MaxTransferMB != 50 || d.TransferTimeoutSeconds != 300 {
		t.Fatalf("unexpected defaults: %+v", d)
	}
}
