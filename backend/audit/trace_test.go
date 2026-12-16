package audit

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"oramcp/backend/models"
)

func openTestTraces(t *testing.T, dir string) *TraceStore {
	t.Helper()
	s, err := OpenTraceStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func recordTestTrace(t *testing.T, s *TraceStore, entry models.TraceEntry) {
	t.Helper()
	if err := s.RecordTrace(entry); err != nil {
		t.Fatal(err)
	}
}

func TestTraceProcessWriter(t *testing.T) {
	dir := os.Getenv("DBRIDGE_TRACE_TEST_DIR")
	if dir == "" {
		return
	}
	s := openTestTraces(t, dir)
	for range 25 {
		recordTestTrace(t, s, models.TraceEntry{
			Agent: "Editor Équipe", Project: "DATA%_Store", Tool: "execute_query",
			Outcome: "success", Request: "[omitted]", Response: "[omitted]", SessionID: "stdio",
		})
	}
}

func TestTraceSharedFilteringPagination(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a separate process to exercise SQLite writer coordination")
	}
	dir := t.TempDir()
	s := openTestTraces(t, dir)
	var output bytes.Buffer
	child := exec.Command(os.Args[0], "-test.run=^TestTraceProcessWriter$")
	child.Env = append(os.Environ(), "DBRIDGE_TRACE_TEST_DIR="+dir)
	child.Stdout, child.Stderr = &output, &output
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	})
	for range 30 {
		recordTestTrace(t, s, models.TraceEntry{
			Agent: "EDITOR ÉQUIPE", Project: "data%_store", Tool: "Execute_Query",
			Outcome: "success", Request: "[omitted]", Response: "[omitted]", SessionID: "desktop",
		})
	}
	if err := child.Wait(); err != nil {
		t.Fatalf("writer: %v: %s", err, output.String())
	}
	recordTestTrace(t, s, models.TraceEntry{
		Agent: "Editor Équipe", Project: "dataXYstore", Tool: "execute_query", Outcome: "success",
	})
	filter := models.TraceFilter{Agent: "Équipe", Project: "%_", Tool: "UTE_query", Outcome: "success"}
	filter.From = time.Now().Add(-time.Hour).UnixMilli()
	filter.Until = time.Now().Add(time.Hour).UnixMilli()
	wantID := int64(55)
	for _, wantLen := range []int{50, 5, 0} {
		entries, err := s.List(filter)
		if err != nil || len(entries) != wantLen {
			t.Fatalf("List before %d: %d entries, want %d; %v", filter.BeforeID, len(entries), wantLen, err)
		}
		for _, e := range entries {
			if e.ID != wantID || e.Request != "" || e.Response != "" {
				t.Fatalf("unexpected entry ID or payload: %+v, want ID %d and no payload", e, wantID)
			}
			filter.BeforeID = e.ID
			wantID--
		}
	}
	detail, err := s.Detail(55)
	if err != nil || detail.Request != "[omitted]" || detail.Response != "[omitted]" {
		t.Fatalf("Detail: %+v, %v", detail, err)
	}
	v, err := s.Verify()
	if err != nil || !v.OK || v.Entries != 56 || v.Sessions != 2 {
		t.Fatalf("Verify: %+v, %v", v, err)
	}
	if out, err := s.List(models.TraceFilter{Outcome: "SUCCESS"}); err != nil || len(out) != 0 {
		t.Fatalf("Outcome must match exactly: %+v, %v", out, err)
	}
}

func TestTraceRetentionAndAnchors(t *testing.T) {
	dir := t.TempDir()
	s, peer := openTestTraces(t, dir), openTestTraces(t, dir)
	now := time.Date(2026, 12, 16, 22, 0, 0, 0, time.UTC)
	at := now
	s.now, peer.now = func() time.Time { return at }, func() time.Time { return at }
	legacy := filepath.Join(dir, "audit-2026-12.jsonl")
	if err := os.WriteFile(legacy, []byte("legacy evidence"), 0600); err != nil {
		t.Fatal(err)
	}
	if days, err := s.RetentionDays(); err != nil || days != 30 {
		t.Fatalf("default retention: %d, %v", days, err)
	}
	for _, days := range []int{0, 3651} {
		if err := s.SetRetentionDays(days); err == nil {
			t.Fatalf("invalid retention accepted: %d", days)
		}
	}
	const expiringPayload = "uniquely identifiable sanitized request whose retention test expires"
	for _, hoursAgo := range []int{24 * 29, 24 * 10, 24 * 30, 0} {
		request := "sanitized request"
		if hoursAgo == 24*30 {
			request = expiringPayload
		}
		recordTestTrace(t, s, models.TraceEntry{
			Timestamp: now.Add(-time.Duration(hoursAgo) * time.Hour).UnixMilli(),
			Request:   request, Response: "sanitized response",
		})
	}
	dbPath := filepath.Join(dir, "mcp-traces", traceDBName)
	if data, err := os.ReadFile(dbPath); err != nil || !bytes.Contains(data, []byte(expiringPayload)) {
		t.Fatalf("trace payload was not persisted before expiry: %v", err)
	}
	entries, err := peer.List(models.TraceFilter{From: now.Add(-30 * 24 * time.Hour).UnixMilli(), Until: now.UnixMilli()})
	if err != nil || len(entries) != 3 {
		t.Fatalf("half-open time interval: %+v, %v", entries, err)
	}
	at = now.Add(time.Millisecond)
	if _, err := peer.Detail(3); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expired detail before pruning: %v", err)
	}
	if entries, err = peer.List(models.TraceFilter{}); err != nil || len(entries) != 3 {
		t.Fatalf("expired list before pruning: %+v, %v", entries, err)
	}
	if err := s.SetRetentionDays(15); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(dbPath); err != nil || bytes.Contains(data, []byte(expiringPayload)) {
		t.Fatalf("pruning retained the expired payload in the database file: %v", err)
	}
	if days, err := peer.RetentionDays(); err != nil || days != 15 {
		t.Fatalf("retention not shared: %d, %v", days, err)
	}
	v, err := peer.Verify()
	if err != nil || !v.OK || v.Entries != 2 {
		t.Fatalf("Verify after out-of-order expiry: %+v, %v", v, err)
	}
	if err := s.SetRetentionDays(3650); err != nil {
		t.Fatal(err)
	}
	if entries, err = peer.List(models.TraceFilter{}); err != nil || len(entries) != 2 || entries[0].ID != 4 || entries[1].ID != 2 {
		t.Fatalf("extending retention resurrected expired data: %+v, %v", entries, err)
	}
	at = now.Add(3651 * 24 * time.Hour)
	if err := peer.Prune(); err != nil {
		t.Fatal(err)
	}
	if v, err = s.Verify(); err != nil || !v.OK || v.Entries != 0 {
		t.Fatalf("Verify after pruning all: %+v, %v", v, err)
	}
	recordTestTrace(t, s, models.TraceEntry{Timestamp: at.UnixMilli()})
	if e, err := peer.Detail(5); err != nil || e.ID != 5 {
		t.Fatalf("sequence must survive all-entry pruning: %+v, %v", e, err)
	}
	if v, err := s.Verify(); err != nil || !v.OK || v.Entries != 1 {
		t.Fatalf("Verify after appending to a pruned chain: %+v, %v", v, err)
	}
	if data, err := os.ReadFile(legacy); err != nil || string(data) != "legacy evidence" {
		t.Fatalf("legacy history changed: %q, %v", data, err)
	}
}

func TestTraceIntegrity(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"metadata modified", "UPDATE trace_entries SET agent = 'altered' WHERE id = 2"},
		{"payload modified", "UPDATE trace_entries SET request = 'altered' WHERE id = 2"},
		{"summary bytes modified", "UPDATE trace_entries SET summary = CAST(summary || ' ' AS BLOB) WHERE id = 2"},
		{"interior row missing", "DELETE FROM trace_entries WHERE id = 1"},
		{"last row missing", "DELETE FROM trace_entries WHERE id = 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestTraces(t, t.TempDir())
			now := time.Now()
			s.now = func() time.Time { return now }
			recordTestTrace(t, s, models.TraceEntry{Request: "[omitted]"})
			recordTestTrace(t, s, models.TraceEntry{Request: "[omitted]"})
			if _, err := s.db.Exec(tc.mutation); err != nil {
				t.Fatal(err)
			}
			v, err := s.Verify()
			if err != nil || v.OK || len(v.Problems) == 0 {
				t.Fatalf("tampering went undetected: %+v, %v", v, err)
			}
			now = now.Add(31 * 24 * time.Hour)
			if err := s.Prune(); err == nil {
				t.Fatal("pruning destroyed evidence of damaged integrity")
			}
		})
	}
}
