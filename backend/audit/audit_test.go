package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"oramcp/backend/models"
)

func TestPersistentChainDetectsTampering(t *testing.T) {
	dir := t.TempDir()
	a := NewAuditManager(10)
	if err := a.EnablePersistence(dir); err != nil {
		t.Fatal(err)
	}
	b := NewAuditManager(10) // a second process writing to the same file
	_ = b.EnablePersistence(dir)
	for i := 0; i < 3; i++ {
		a.Record(models.AuditLogEntry{ToolName: "ssh_exec", Query: "ls", Allowed: true})
		b.Record(models.AuditLogEntry{ToolName: "oracle_query", Query: "select 1 from dual", Allowed: true})
	}
	if v := Verify(dir); !v.OK || v.Entries != 6 || v.Sessions != 2 {
		t.Fatalf("fresh log failed verification: %+v", v)
	}
	if got := a.GetEntries(); len(got) != 6 || got[0].ToolName != "oracle_query" {
		t.Fatalf("entries from other processes not visible: %d", len(got))
	}

	files, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	data, _ := os.ReadFile(files[0])
	modified := strings.Replace(string(data), `"query":"ls"`, `"query":"rm"`, 1)
	_ = os.WriteFile(files[0], []byte(modified), 0600)
	if v := Verify(dir); v.OK {
		t.Fatal("modification not detected")
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	_ = os.WriteFile(files[0], []byte(strings.Join(append(lines[:1], lines[2:]...), "\n")+"\n"), 0600)
	if v := Verify(dir); v.OK {
		t.Fatal("deletion not detected")
	}
	if info, _ := os.Stat(files[0]); info.Mode().Perm()&0077 != 0 && os.PathSeparator == '/' {
		t.Fatalf("audit file permissions too open: %v", info.Mode())
	}
}

func TestClearOnlyHidesEntries(t *testing.T) {
	dir := t.TempDir()
	a := NewAuditManager(10)
	_ = a.EnablePersistence(dir)
	a.Record(models.AuditLogEntry{ToolName: "x"})
	time.Sleep(2 * time.Millisecond)
	a.Clear()
	if len(a.GetEntries()) != 0 {
		t.Fatal("clear did not hide entries")
	}
	if v := Verify(dir); v.Entries != 1 {
		t.Fatal("clear deleted persisted evidence")
	}
}

func TestRedact(t *testing.T) {
	for in, want := range map[string]string{
		"ALTER USER bob IDENTIFIED BY s3cr3t":         "ALTER USER bob IDENTIFIED BY ***",
		"mysql --password=hunter2 -e 'select 1'":      "mysql --password=*** -e 'select 1'",
		"curl -H 'Authorization: Bearer abc.def' x":   "curl -H 'Authorization: Bearer *** x",
		"export API_KEY=xyz && run":                   "export API_KEY=*** && run",
		"git clone https://user:pat123@github.com/r":  "git clone https://user:***@github.com/r",
		"grep password /etc/app.conf":                 "grep password /etc/app.conf",
	} {
		if got := Redact(in); got != want {
			t.Errorf("Redact(%q) = %q, want %q", in, got, want)
		}
	}
}
