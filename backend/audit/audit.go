package audit

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"oramcp/backend/models"
)

type EventListener func(entry models.AuditLogEntry)

// AuditManager keeps recent MCP interactions in memory and, when persistence is
// enabled, appends every entry to a hash-chained JSONL file shared by all dbridge
// processes (desktop UI, STDIO sessions launched by IDEs).
type AuditManager struct {
	mu        sync.RWMutex
	maxLogs   int
	entries   []models.AuditLogEntry
	listeners []EventListener
	clearedAt time.Time

	sinkMu  sync.Mutex
	dir     string
	session string
	seq     int64
	prev    string
}

// NewAuditManager creates an audit manager with a maximum history size.
func NewAuditManager(maxLogs int) *AuditManager {
	if maxLogs <= 0 {
		maxLogs = 500
	}
	return &AuditManager{
		maxLogs:   maxLogs,
		entries:   make([]models.AuditLogEntry, 0, maxLogs),
		listeners: make([]EventListener, 0),
		session:   newSessionID(),
	}
}

func newSessionID() string {
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	return fmt.Sprintf("%s-%d-%s", time.Now().UTC().Format("20060102T150405"), os.Getpid(), hex.EncodeToString(raw))
}

// EnablePersistence appends future entries to dir/audit-YYYY-MM.jsonl (mode 0600).
func (am *AuditManager) EnablePersistence(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	am.sinkMu.Lock()
	am.dir = dir
	am.sinkMu.Unlock()
	return nil
}

// Dir returns the persistence directory, or "" when disabled.
func (am *AuditManager) Dir() string {
	am.sinkMu.Lock()
	defer am.sinkMu.Unlock()
	return am.dir
}

// SessionID identifies this process' hash chain.
func (am *AuditManager) SessionID() string { return am.session }

// AddListener registers a listener to be notified when new audit entries are recorded.
func (am *AuditManager) AddListener(listener EventListener) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.listeners = append(am.listeners, listener)
}

var redactions = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)(identified\s+by\s+)("[^"]*"|\S+)`), `${1}***`},
	{regexp.MustCompile(`(?i)\b(password|passwd|pwd|secret|token|api[_-]?key|access[_-]?key|client[_-]?secret)(\s*[=:]\s*)("[^"]*"|'[^']*'|[^\s;&|]+)`), `${1}${2}***`},
	{regexp.MustCompile(`(?i)(--password[= ])("[^"]*"|'[^']*'|\S+)`), `${1}***`},
	{regexp.MustCompile(`(?i)(authorization:\s*(bearer|basic|token)\s+)\S+`), `${1}***`},
	{regexp.MustCompile(`(?i)(://[^:/\s@]+:)[^@/\s]+@`), `${1}***@`},
}

// Redact masks common credential shapes so audit logs never become a secret store.
func Redact(text string) string {
	for _, r := range redactions {
		text = r.re.ReplaceAllString(text, r.repl)
	}
	return text
}

func entryHash(prev string, e models.AuditLogEntry) (string, error) {
	e.Hash = ""
	data, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append([]byte(prev), data...))
	return hex.EncodeToString(sum[:]), nil
}

func fileFor(dir string, t time.Time) string {
	return filepath.Join(dir, "audit-"+t.UTC().Format("2006-01")+".jsonl")
}

// Record saves an audit entry and notifies listeners.
func (am *AuditManager) Record(entry models.AuditLogEntry) {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}
	entry.Timestamp = entry.Timestamp.UTC()
	entry.Query = Redact(entry.Query)
	entry.Error = Redact(entry.Error)
	entry.SessionID = am.session
	if entry.ID == "" {
		entry.ID = fmt.Sprintf("log-%d", time.Now().UnixNano())
	}

	am.sinkMu.Lock()
	am.seq++
	entry.Seq = am.seq
	entry.PrevHash = am.prev
	if hash, err := entryHash(am.prev, entry); err == nil {
		entry.Hash = hash
		am.prev = hash
	}
	if am.dir != "" {
		if err := appendLine(fileFor(am.dir, entry.Timestamp), entry); err != nil {
			fmt.Fprintf(os.Stderr, "dbridge: could not persist audit entry: %v\n", err)
		}
	}
	am.sinkMu.Unlock()

	am.remember(entry)
}

func (am *AuditManager) remember(entry models.AuditLogEntry) {
	am.mu.Lock()
	if len(am.entries) >= am.maxLogs {
		am.entries = am.entries[1:]
	}
	am.entries = append(am.entries, entry)
	listeners := make([]EventListener, len(am.listeners))
	copy(listeners, am.listeners)
	am.mu.Unlock()

	for _, l := range listeners {
		l(entry)
	}
}

func appendLine(path string, entry models.AuditLogEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	// One write per line keeps concurrent appends from different processes intact.
	_, werr := f.Write(append(data, '\n'))
	serr := f.Sync()
	cerr := f.Close()
	if werr != nil {
		return werr
	}
	if serr != nil {
		return serr
	}
	return cerr
}

// GetEntries returns recent entries (newest first). With persistence enabled it
// includes entries written by other dbridge processes.
func (am *AuditManager) GetEntries() []models.AuditLogEntry {
	am.mu.RLock()
	clearedAt := am.clearedAt
	am.mu.RUnlock()
	if dir := am.Dir(); dir != "" {
		if entries, err := ReadRecent(dir, am.maxLogs, clearedAt); err == nil {
			return entries
		}
	}
	am.mu.RLock()
	defer am.mu.RUnlock()
	n := len(am.entries)
	res := make([]models.AuditLogEntry, 0, n)
	for i := n - 1; i >= 0; i-- {
		if am.entries[i].Timestamp.After(clearedAt) {
			res = append(res, am.entries[i])
		}
	}
	return res
}

// Clear hides current entries from the view. Persisted files are append-only
// evidence and are never deleted by the application.
func (am *AuditManager) Clear() {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.entries = make([]models.AuditLogEntry, 0, am.maxLogs)
	am.clearedAt = time.Now().UTC()
}

// Stats returns total count and blocked count.
func (am *AuditManager) Stats() (total int64, blocked int64) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	for _, e := range am.entries {
		total++
		if !e.Allowed {
			blocked++
		}
	}
	return total, blocked
}

func auditFiles(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "audit-*.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

const maxTailBytes = 16 << 20

func readEntries(path string, tailOnly bool) ([]models.AuditLogEntry, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	if tailOnly {
		if info, err := f.Stat(); err == nil && info.Size() > maxTailBytes {
			_, _ = f.Seek(info.Size()-maxTailBytes, io.SeekStart)
			_, _ = bufio.NewReader(f).ReadString('\n') // skip partial line
		}
	}
	var entries []models.AuditLogEntry
	var problems []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 16<<20)
	line := 0
	for scanner.Scan() {
		line++
		raw := bytes.TrimSpace(scanner.Bytes())
		if len(raw) == 0 {
			continue
		}
		var e models.AuditLogEntry
		if err := json.Unmarshal(raw, &e); err != nil {
			problems = append(problems, fmt.Sprintf("%s:%d: unreadable entry", filepath.Base(path), line))
			continue
		}
		entries = append(entries, e)
	}
	return entries, problems, scanner.Err()
}

// ReadRecent returns up to limit persisted entries newer than since, newest first.
func ReadRecent(dir string, limit int, since time.Time) ([]models.AuditLogEntry, error) {
	files, err := auditFiles(dir)
	if err != nil {
		return nil, err
	}
	var out []models.AuditLogEntry
	for i := len(files) - 1; i >= 0 && len(out) < limit; i-- {
		entries, _, err := readEntries(files[i], true)
		if err != nil {
			return nil, err
		}
		for j := len(entries) - 1; j >= 0 && len(out) < limit; j-- {
			if entries[j].Timestamp.After(since) {
				out = append(out, entries[j])
			}
		}
	}
	return out, nil
}

// Verify recomputes every session's hash chain across all audit files.
func Verify(dir string) models.AuditVerification {
	result := models.AuditVerification{OK: true, VerifiedAt: time.Now().UTC(), Files: []string{}, Problems: []string{}}
	files, err := auditFiles(dir)
	if err != nil {
		result.OK = false
		result.Problems = append(result.Problems, err.Error())
		return result
	}
	type chain struct {
		seq  int64
		prev string
	}
	chains := map[string]*chain{}
	for _, file := range files {
		result.Files = append(result.Files, file)
		entries, problems, err := readEntries(file, false)
		if err != nil {
			problems = append(problems, err.Error())
		}
		result.Problems = append(result.Problems, problems...)
		for _, e := range entries {
			result.Entries++
			c := chains[e.SessionID]
			if c == nil {
				c = &chain{}
				chains[e.SessionID] = c
			}
			want, _ := entryHash(e.PrevHash, e)
			switch {
			case e.SessionID == "" || e.Hash == "":
				result.Problems = append(result.Problems, fmt.Sprintf("%s: entry %s has no hash chain", filepath.Base(file), e.ID))
			case want != e.Hash:
				result.Problems = append(result.Problems, fmt.Sprintf("%s: entry %s (session %s #%d) was modified", filepath.Base(file), e.ID, e.SessionID, e.Seq))
			case e.Seq != c.seq+1 || e.PrevHash != c.prev:
				result.Problems = append(result.Problems, fmt.Sprintf("%s: session %s jumps from #%d to #%d (entries removed or reordered)", filepath.Base(file), e.SessionID, c.seq, e.Seq))
			}
			c.seq, c.prev = e.Seq, e.Hash
		}
	}
	result.Sessions = len(chains)
	result.OK = len(result.Problems) == 0
	return result
}

// Follow polls the current audit file and forwards entries written by other
// processes to listeners, so the desktop UI shows IDE (STDIO) activity live.
func (am *AuditManager) Follow(ctx context.Context, interval time.Duration) {
	dir := am.Dir()
	if dir == "" {
		return
	}
	path := fileFor(dir, time.Now())
	var offset int64
	if info, err := os.Stat(path); err == nil {
		offset = info.Size()
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if current := fileFor(dir, time.Now()); current != path {
			path, offset = current, 0
		}
		info, err := os.Stat(path)
		if err != nil || info.Size() <= offset {
			if err == nil && info.Size() < offset {
				offset = 0
			}
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		_, _ = f.Seek(offset, io.SeekStart)
		data, _ := io.ReadAll(io.LimitReader(f, maxTailBytes))
		f.Close()
		end := bytes.LastIndexByte(data, '\n')
		if end < 0 {
			continue
		}
		offset += int64(end + 1)
		for _, line := range strings.Split(string(data[:end]), "\n") {
			var e models.AuditLogEntry
			if json.Unmarshal([]byte(line), &e) == nil && e.SessionID != am.session {
				am.remember(e)
			}
		}
	}
}
