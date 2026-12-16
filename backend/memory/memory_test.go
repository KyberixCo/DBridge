package memory

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newStore(t *testing.T) (*Store, *fakeClock) {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), ".dbridge", "memory.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	clk := &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	s.now = clk.Now
	return s, clk
}

func mustSave(t *testing.T, s *Store, in SaveInput) SaveResult {
	t.Helper()
	if in.Type == "" {
		in.Type = "decision"
	}
	r, err := s.Save(in)
	if err != nil {
		t.Fatalf("Save(%q): %v", in.Title, err)
	}
	return r
}

func TestOpenWritesGitignoreAndPersists(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".dbridge")
	path := filepath.Join(dir, "memory.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	r := mustSave(t, s, SaveInput{Title: "Persisted", Content: "survives reopen"})
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	gi, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil || !strings.Contains(string(gi), "memory.db*") {
		t.Fatalf("gitignore = %q, %v", gi, err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	d, err := s2.Get(r.Observation.ID)
	if err != nil || d.Observation.Title != "Persisted" {
		t.Fatalf("Get after reopen = %+v, %v", d, err)
	}
}

func TestSaveValidation(t *testing.T) {
	s, _ := newStore(t)
	if _, err := s.StartSession("done", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EndSession("done", "finished"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		in   SaveInput
		want string
	}{
		{"unknown type", SaveInput{Type: "nope", Title: "t", Content: "c"}, "type"},
		{"empty title", SaveInput{Type: "decision", Title: "  ", Content: "c"}, "title"},
		{"empty content", SaveInput{Type: "decision", Title: "t", Content: ""}, "content"},
		{"unknown scope", SaveInput{Type: "decision", Title: "t", Content: "c", Scope: "galaxy"}, "scope"},
		{"ended session", SaveInput{Type: "decision", Title: "t", Content: "c", SessionID: "done"}, "ended"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Save(tt.in)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestTopicKeyUpsertCreatesVersion(t *testing.T) {
	s, _ := newStore(t)
	a := mustSave(t, s, SaveInput{Title: "Auth v1", Content: "first", TopicKey: "architecture/auth"})
	b := mustSave(t, s, SaveInput{Title: "Auth v2", Content: "second", TopicKey: "Architecture/Auth"})
	if a.Action != "created" || b.Action != "updated" {
		t.Fatalf("actions = %s, %s", a.Action, b.Action)
	}
	if a.Observation.ID != b.Observation.ID || b.Observation.RevisionCount != 2 {
		t.Fatalf("observation = %+v", b.Observation)
	}
	d, err := s.Get(a.Observation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Versions) != 1 || d.Versions[0].Title != "Auth v1" || d.Versions[0].Content != "first" {
		t.Fatalf("versions = %+v", d.Versions)
	}
	if d.Observation.Title != "Auth v2" {
		t.Fatalf("title = %q", d.Observation.Title)
	}
}

func TestExactDedupeWithinWindow(t *testing.T) {
	s, clk := newStore(t)
	in := SaveInput{Title: "Same", Content: "Same body"}
	mustSave(t, s, in)
	clk.Advance(5 * time.Minute)
	r := mustSave(t, s, SaveInput{Title: " same ", Content: "same   body", Type: "decision"})
	if r.Action != "deduplicated" || r.Observation.DuplicateCount != 1 {
		t.Fatalf("result = %+v", r)
	}
	list, _ := s.List(ListInput{})
	if len(list) != 1 {
		t.Fatalf("rows = %d, want 1", len(list))
	}
	clk.Advance(20 * time.Minute)
	if r := mustSave(t, s, in); r.Action != "created" {
		t.Fatalf("outside window action = %s", r.Action)
	}
}

func TestPrivateRedactionNeverReachesDB(t *testing.T) {
	s, _ := newStore(t)
	r := mustSave(t, s, SaveInput{
		Title:   "Creds <private>TITLESECRET</private>",
		Content: "token <PRIVATE>sk-SECRET123</PRIVATE> end <private>unclosed-SECRET999",
	})
	d, _ := s.Get(r.Observation.ID)
	if strings.Contains(d.Observation.Content, "SECRET") || strings.Contains(d.Observation.Title, "SECRET") {
		t.Fatalf("secret persisted: %+v", d.Observation)
	}
	if !strings.Contains(d.Observation.Content, "[REDACTED]") {
		t.Fatalf("content = %q", d.Observation.Content)
	}
	for _, q := range []string{"SECRET123", "TITLESECRET", "SECRET999"} {
		hits, err := s.Search(SearchInput{Query: q})
		if err != nil || len(hits) != 0 {
			t.Fatalf("search %q = %v, %v", q, hits, err)
		}
		var n int
		s.db.QueryRow(`SELECT count(*) FROM observations_fts WHERE observations_fts MATCH ?`, `"`+strings.ToLower(q)+`"`).Scan(&n)
		if n != 0 {
			t.Fatalf("FTS holds %q", q)
		}
	}
	if _, err := s.SavePrompt("", "my <private>pw-SECRET</private>"); err != nil {
		t.Fatal(err)
	}
	var c string
	s.db.QueryRow(`SELECT content FROM prompts`).Scan(&c)
	if strings.Contains(c, "SECRET") {
		t.Fatalf("prompt = %q", c)
	}
}

func TestContentTruncationIsUTF8Safe(t *testing.T) {
	s, _ := newStore(t)
	for _, unit := range []string{"ñ", "€", "😀"} {
		r := mustSave(t, s, SaveInput{Title: "big " + unit, Content: strings.Repeat(unit, 40000)})
		c := r.Observation.Content
		if len(c) > 32*1024 || len(c) < 32*1024-4 || !utf8.ValidString(c) {
			t.Fatalf("%s: len=%d valid=%v", unit, len(c), utf8.ValidString(c))
		}
	}
}

func TestSearch(t *testing.T) {
	s, _ := newStore(t)
	mustSave(t, s, SaveInput{Title: "Autenticación de usuarios", Content: "Usamos JWT"})
	mustSave(t, s, SaveInput{Title: "Go DB pool", Content: "max conns 10", Type: "config"})
	mustSave(t, s, SaveInput{Title: "Cache", Content: "redis", Scope: "personal", Type: "pattern"})
	tests := []struct {
		name  string
		in    SearchInput
		wantN int
	}{
		{"accent insensitive", SearchInput{Query: "autenticacion"}, 1},
		{"accent in query", SearchInput{Query: "AUTENTICACIÓN"}, 1},
		{"short term LIKE fallback", SearchInput{Query: "db"}, 1},
		{"mixed short and long", SearchInput{Query: "db pool"}, 1},
		{"content match", SearchInput{Query: "redis"}, 1},
		{"type filter", SearchInput{Query: "pool", Type: "decision"}, 0},
		{"scope filter", SearchInput{Query: "redis", Scope: "personal"}, 1},
		{"special chars", SearchInput{Query: `"foo" OR (bar*) NEAR/2 ^ - : '`}, 0},
		{"punctuation only", SearchInput{Query: `"()*`}, 0},
		{"unmatched quote", SearchInput{Query: `"autenticacion`}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hits, err := s.Search(tt.in)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
			if len(hits) != tt.wantN {
				t.Fatalf("hits = %d, want %d (%+v)", len(hits), tt.wantN, hits)
			}
		})
	}
	if _, err := s.Search(SearchInput{Query: ""}); err == nil {
		t.Fatal("empty query must error")
	}
	if _, err := s.Search(SearchInput{Query: "x", Type: "bogus"}); err == nil {
		t.Fatal("bad type filter must error")
	}
}

func TestConflictCandidatesAndJudge(t *testing.T) {
	s, _ := newStore(t)
	a := mustSave(t, s, SaveInput{Title: "Authentication flow with JWT tokens", Content: "a"})
	b := mustSave(t, s, SaveInput{Title: "JWT tokens authentication refresh", Content: "b"})
	mustSave(t, s, SaveInput{Title: "Completely unrelated gardening", Content: "c"})
	if b.CandidateStatus != "ok" || len(b.Candidates) != 1 || b.Candidates[0].ObservationID != a.Observation.ID {
		t.Fatalf("candidates = %+v (%s)", b.Candidates, b.CandidateStatus)
	}
	pending, err := s.Relations("pending", 10)
	if err != nil || len(pending) != 1 || pending[0].Status != "pending" || pending[0].SourceTitle == "" {
		t.Fatalf("pending = %+v, %v", pending, err)
	}
	if pending[0].ID != b.Candidates[0].RelationID {
		t.Fatal("relation id mismatch")
	}
	if err := s.Judge(pending[0].ID, "bogus", "", 0.5); err == nil {
		t.Fatal("unknown relation must error")
	}
	if err := s.Judge("missing", "related", "", 0.5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if err := s.Judge(pending[0].ID, "supersedes", "newer", 0.9); err != nil {
		t.Fatal(err)
	}
	judged, _ := s.Relations("judged", 10)
	if len(judged) != 1 || judged[0].Relation != "supersedes" || judged[0].JudgedAt == nil || judged[0].Reasoning != "newer" {
		t.Fatalf("judged = %+v", judged)
	}
	if p, _ := s.Relations("pending", 10); len(p) != 0 {
		t.Fatal("still pending")
	}
	d, _ := s.Get(a.Observation.ID)
	if len(d.Relations) != 1 {
		t.Fatalf("detail relations = %+v", d.Relations)
	}
}

func TestSameTopicKeyAcrossScopesIsCandidate(t *testing.T) {
	s, _ := newStore(t)
	mustSave(t, s, SaveInput{Title: "alpha", Content: "x", TopicKey: "k/one"})
	r := mustSave(t, s, SaveInput{Title: "beta", Content: "y", TopicKey: "k/one", Scope: "personal"})
	if len(r.Candidates) != 1 {
		t.Fatalf("candidates = %+v", r.Candidates)
	}
}

func TestCandidateFailureDoesNotRollbackSave(t *testing.T) {
	s, _ := newStore(t)
	s.failCandidates = true
	r := mustSave(t, s, SaveInput{Title: "Still saved", Content: "yes"})
	if r.CandidateStatus != "incomplete" || r.Action != "created" {
		t.Fatalf("result = %+v", r)
	}
	if _, err := s.Get(r.Observation.ID); err != nil {
		t.Fatal(err)
	}
}

func TestSessions(t *testing.T) {
	s, _ := newStore(t)
	sess, err := s.StartSession("", "/work")
	if err != nil || sess.ID == "" || sess.Directory != "/work" {
		t.Fatalf("start = %+v, %v", sess, err)
	}
	mustSave(t, s, SaveInput{Title: "In session", Content: "c", SessionID: sess.ID})
	if again, err := s.StartSession(sess.ID, ""); err != nil || again.ID != sess.ID {
		t.Fatalf("idempotent start = %+v, %v", again, err)
	}
	if _, err := s.EndSession(sess.ID, "  "); err == nil {
		t.Fatal("empty summary must error")
	}
	if got, _ := s.Sessions(10); got[0].EndedAt != nil {
		t.Fatal("failed end must leave session open")
	}
	ended, err := s.EndSession(sess.ID, "did things")
	if err != nil || ended.EndedAt == nil || ended.Summary != "did things" || ended.Observations != 2 {
		t.Fatalf("end = %+v, %v", ended, err)
	}
	sum, _ := s.List(ListInput{Type: "session_summary"})
	if len(sum) != 1 || sum[0].SessionID != sess.ID || !strings.Contains(sum[0].Content, "did things") {
		t.Fatalf("summary obs = %+v", sum)
	}
	if _, err := s.EndSession(sess.ID, "again"); err == nil {
		t.Fatal("double end must error")
	}
	if _, err := s.StartSession(sess.ID, ""); err == nil {
		t.Fatal("restart ended must error")
	}
	if _, err := s.EndSession("ghost", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestContextBudget(t *testing.T) {
	s, _ := newStore(t)
	for i := 0; i < 120; i++ {
		mustSave(t, s, SaveInput{
			Title:   "Observation número " + strings.Repeat("ñ", 3) + string(rune('a'+i%26)) + string(rune('a'+i/26)),
			Content: strings.Repeat("contenido€ ", 300),
		})
	}
	pin := mustSave(t, s, SaveInput{Title: "PINNED-ONE", Content: "important"})
	if err := s.SetPinned(pin.Observation.ID, true); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		in      ContextInput
		maxLen  int
		minLen  int
		compact bool
	}{
		{"default 16KiB", ContextInput{}, 16 * 1024, 100, false},
		{"explicit small", ContextInput{MaxBytes: 777}, 777, 10, false},
		{"tiny", ContextInput{MaxBytes: 5}, 5, 1, false},
		{"clamped to 64KiB", ContextInput{MaxBytes: 1 << 22}, 64 * 1024, 100, false},
		{"compact", ContextInput{Compact: true}, 16 * 1024, 100, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := s.Context(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if len(out) > tt.maxLen || len(out) < tt.minLen || !utf8.ValidString(out) {
				t.Fatalf("len=%d valid=%v", len(out), utf8.ValidString(out))
			}
			if tt.compact && strings.Contains(out, "contenido") {
				t.Fatal("compact must not include previews")
			}
		})
	}
	out, _ := s.Context(ContextInput{MaxBytes: 2000})
	if !strings.Contains(out, "PINNED-ONE") {
		t.Fatal("pinned must be listed first within budget")
	}
	empty, _ := newStore(t)
	if out, err := empty.Context(ContextInput{}); err != nil || out == "" {
		t.Fatalf("empty context = %q, %v", out, err)
	}
}

func TestDeleteRestoreHardDeleteAndStats(t *testing.T) {
	s, _ := newStore(t)
	a := mustSave(t, s, SaveInput{Title: "keep alive", Content: "one"})
	b := mustSave(t, s, SaveInput{Title: "drop me please", Content: "two", Type: "bugfix"})
	st, _ := s.Stats()
	if st.Observations != 2 || st.Deleted != 0 || st.ByType["bugfix"] != 1 {
		t.Fatalf("stats = %+v", st)
	}
	if err := s.Delete(b.Observation.ID, false); err != nil {
		t.Fatal(err)
	}
	if hits, _ := s.Search(SearchInput{Query: "drop"}); len(hits) != 0 {
		t.Fatal("soft deleted visible in Search")
	}
	if l, _ := s.List(ListInput{}); len(l) != 1 || l[0].ID != a.Observation.ID {
		t.Fatalf("List = %+v", l)
	}
	if l, _ := s.List(ListInput{IncludeDeleted: true}); len(l) != 2 {
		t.Fatalf("List deleted = %+v", l)
	}
	if st, _ := s.Stats(); st.Observations != 1 || st.Deleted != 1 {
		t.Fatalf("stats = %+v", st)
	}
	if err := s.Restore(b.Observation.ID); err != nil {
		t.Fatal(err)
	}
	if hits, _ := s.Search(SearchInput{Query: "drop"}); len(hits) != 1 {
		t.Fatal("restored not visible")
	}
	if err := s.Delete(b.Observation.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(b.Observation.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after hard delete: %v", err)
	}
	if hits, _ := s.Search(SearchInput{Query: "drop"}); len(hits) != 0 {
		t.Fatal("hard deleted still in FTS")
	}
	for name, err := range map[string]error{
		"delete": s.Delete(999, false), "restore": s.Restore(999), "pin": s.SetPinned(999, true),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s missing id: %v", name, err)
		}
	}
	if err := s.SetPinned(a.Observation.ID, true); err != nil {
		t.Fatal(err)
	}
	if d, _ := s.Get(a.Observation.ID); !d.Observation.Pinned {
		t.Fatal("not pinned")
	}
	if _, err := s.SavePrompt("", "hello"); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Stats(); st.Prompts != 1 {
		t.Fatalf("prompts = %d", st.Prompts)
	}
}

func TestUpdate(t *testing.T) {
	s, _ := newStore(t)
	a := mustSave(t, s, SaveInput{Title: "Heading", Content: "old body"})
	o, err := s.Update(a.Observation.ID, UpdateInput{Content: "new body"})
	if err != nil || o.Title != "Heading" || o.Content != "new body" || o.RevisionCount != 2 {
		t.Fatalf("update = %+v, %v", o, err)
	}
	if d, _ := s.Get(a.Observation.ID); len(d.Versions) != 1 || d.Versions[0].Content != "old body" {
		t.Fatalf("versions = %+v", d.Versions)
	}
	if hits, _ := s.Search(SearchInput{Query: "new body"}); len(hits) != 1 {
		t.Fatal("FTS not updated")
	}
	if hits, _ := s.Search(SearchInput{Query: "old body"}); len(hits) != 0 {
		t.Fatal("FTS has stale content")
	}
	if _, err := s.Update(a.Observation.ID, UpdateInput{Type: "nope"}); err == nil {
		t.Fatal("bad type must error")
	}
	if _, err := s.Update(999, UpdateInput{Title: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestConcurrentSaves(t *testing.T) {
	s, _ := newStore(t)
	var wg sync.WaitGroup
	errs := make(chan error, 80)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				_, err := s.Save(SaveInput{Type: "discovery", Title: strings.Repeat(string(rune('a'+g)), 5) + string(rune('a'+i)), Content: "body " + string(rune('a'+g)) + string(rune('a'+i))})
				errs <- err
			}
		}(g)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if st, _ := s.Stats(); st.Observations != 80 {
		t.Fatalf("observations = %d", st.Observations)
	}
}

func setHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func TestResolveProject(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	setHome(t, home)
	mk := func(parts ...string) string {
		p := filepath.Join(append([]string{base}, parts...)...)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	repo := mk("work", "MyRepo")
	mk("work", "MyRepo", ".git")
	sub := mk("work", "MyRepo", "pkg", "deep")
	nested := mk("work", "MyRepo", "svc")
	mk("work", "MyRepo", "svc", ".dbridge")
	nestedSub := mk("work", "MyRepo", "svc", "cmd")
	gitFile := mk("work", "wt")
	os.WriteFile(filepath.Join(gitFile, ".git"), []byte("gitdir: x"), 0o644)
	loose := mk("work", "loose", "dir")
	mk("home", "proj")
	homeMarker := filepath.Join(home, ".git")
	os.MkdirAll(homeMarker, 0o755)
	fsRoot := filepath.VolumeName(base) + string(os.PathSeparator)

	tests := []struct {
		name     string
		in       string
		wantRoot string
		wantName string
		wantErr  bool
	}{
		{"git root from subdir", sub, repo, "myrepo", false},
		{"nearest dbridge wins", nestedSub, nested, "svc", false},
		{"git file marker", gitFile, gitFile, "wt", false},
		{"no marker uses path", loose, loose, "dir", false},
		{"home marker ignored for child", filepath.Join(home, "proj"), filepath.Join(home, "proj"), "proj", false},
		{"refuses home", home, "", "", true},
		{"refuses fs root", fsRoot, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := ResolveProject(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", p)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.Root != tt.wantRoot || p.Name != tt.wantName || p.DBPath != filepath.Join(tt.wantRoot, ".dbridge", "memory.db") {
				t.Fatalf("project = %+v", p)
			}
		})
	}
	t.Run("empty path uses cwd", func(t *testing.T) {
		old, _ := os.Getwd()
		defer os.Chdir(old)
		if err := os.Chdir(sub); err != nil {
			t.Fatal(err)
		}
		p, err := ResolveProject("")
		if err != nil {
			t.Fatal(err)
		}
		want, _ := filepath.EvalSymlinks(repo)
		got, _ := filepath.EvalSymlinks(p.Root)
		if got != want {
			t.Fatalf("root = %s, want %s", got, want)
		}
	})
}

func TestManager(t *testing.T) {
	base := t.TempDir()
	setHome(t, filepath.Join(base, "home"))
	repo := filepath.Join(base, "repo")
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	os.MkdirAll(filepath.Join(repo, "x"), 0o755)
	reg := filepath.Join(base, "reg", "memory-projects.json")
	m := NewManager(reg)
	defer m.CloseAll()
	s1, p, err := m.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	s2, _, err := m.Open(filepath.Join(repo, "x"))
	if err != nil || s1 != s2 {
		t.Fatalf("store not cached: %v", err)
	}
	mustSave(t, s1, SaveInput{Title: "t", Content: "c"})
	list, err := m.Projects()
	if err != nil || len(list) != 1 || list[0].Root != p.Root || !list[0].Exists || list[0].LastOpenedAt.IsZero() {
		t.Fatalf("projects = %+v, %v", list, err)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(reg); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("registry perms = %v, %v", fi, err)
		}
	}
	if err := m.Forget(p.Root); err != nil {
		t.Fatal(err)
	}
	if list, _ := m.Projects(); len(list) != 0 {
		t.Fatalf("after forget = %+v", list)
	}
	if _, err := os.Stat(p.DBPath); err != nil {
		t.Fatal("Forget must not delete the DB")
	}
	if _, _, err := m.Open(repo); err != nil {
		t.Fatalf("reopen after forget: %v", err)
	}
}
