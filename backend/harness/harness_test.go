package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"oramcp/backend/hardening"
)

type fixture struct {
	store   *hardening.Store
	project hardening.Workspace
	master  string // project root (not a repository)
	api     string // repository below master
	web     string // repository below master
}

func mkdirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	base := t.TempDir()
	st, err := hardening.Open(filepath.Join(base, "hardening.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	master := filepath.Join(base, "master")
	api := filepath.Join(master, "services", "api")
	web := filepath.Join(master, "web")
	mkdirs(t, filepath.Join(api, ".git", "info"), filepath.Join(web, ".git", "info"), filepath.Join(master, "node_modules", "dep", ".git"))
	ws, err := st.SaveWorkspace(hardening.Workspace{Name: "Shop", Roots: []string{master}})
	if err != nil {
		t.Fatal(err)
	}
	mustRule := func(r hardening.Rule) {
		t.Helper()
		r.Enabled = true
		if _, err := st.SaveRule(r); err != nil {
			t.Fatal(err)
		}
	}
	mustRule(hardening.Rule{Scope: hardening.ScopeGlobal, Title: "No secrets in code", Content: "Never commit credentials.", Severity: hardening.SeverityMust})
	mustRule(hardening.Rule{Scope: hardening.ScopeWorkspace, WorkspaceID: ws.ID, Title: "Use conventional commits", Content: "feat/fix/chore.", Severity: hardening.SeverityShould})
	mustRule(hardening.Rule{Scope: hardening.ScopePath, Path: api, Title: "API handlers validate input", Content: "Validate every request body.", Severity: hardening.SeverityMust})
	return fixture{store: st, project: ws, master: master, api: api, web: web}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func byPath(fs []FileStatus) map[string]FileStatus {
	m := map[string]FileStatus{}
	for _, f := range fs {
		m[f.Path] = f
	}
	return m
}

func TestSyncWritesWorkspaceAndRepoLevels(t *testing.T) {
	f := newFixture(t)
	res, err := Sync(f.project, f.store, DefaultSettings(), false)
	if err != nil {
		t.Fatal(err)
	}
	got := byPath(res)
	rootFile := filepath.Join(f.master, ".github", "copilot-instructions.md")
	apiFile := filepath.Join(f.api, ".github", "copilot-instructions.md")
	webFile := filepath.Join(f.web, ".github", "copilot-instructions.md")
	apiRules := filepath.Join(f.master, ".github", "instructions", "dbridge-repo-services-api.instructions.md")
	for _, p := range []string{rootFile, apiFile, webFile, apiRules} {
		if got[p].Action != ActionWritten {
			t.Fatalf("%s: action %q, want written (all: %+v)", p, got[p].Action, res)
		}
	}
	if _, ok := got[filepath.Join(f.master, ".github", "instructions", "dbridge-repo-web.instructions.md")]; ok {
		t.Fatal("web has no extra rules; no repository instructions file expected")
	}
	if _, ok := got[filepath.Join(f.master, "node_modules", "dep", ".github", "copilot-instructions.md")]; ok {
		t.Fatal("repositories inside node_modules must be skipped")
	}

	root := read(t, rootFile)
	for _, want := range []string{"governed by DBridge", "mandatory", "hardening_get_rules", "DBridge exemption", "`services/api`", "`web`", "No secrets in code"} {
		if !strings.Contains(root, want) {
			t.Errorf("workspace contract lacks %q:\n%s", want, root)
		}
	}
	if strings.Contains(root, "API handlers validate input") {
		t.Error("path rule of a repository must not appear in the workspace snapshot")
	}
	if !strings.Contains(read(t, apiFile), "API handlers validate input") {
		t.Error("repo-level contract must embed the repository's MUST rules")
	}
	rules := read(t, apiRules)
	if !strings.HasPrefix(rules, "---\napplyTo: \"services/api/**\"\n---\n") || !strings.Contains(rules, "API handlers validate input") || strings.Contains(rules, "No secrets in code") {
		t.Errorf("repository instructions must target its folder and hold only its extra rules:\n%s", rules)
	}
	if ex := read(t, filepath.Join(f.api, ".git", "info", "exclude")); !strings.Contains(ex, "/.github/copilot-instructions.md\n") {
		t.Errorf("local-only must exclude the written file, exclude=%q", ex)
	}

	again, _ := Sync(f.project, f.store, DefaultSettings(), false)
	for _, r := range again {
		if r.Action != ActionNone || r.Status != StatusCurrent {
			t.Fatalf("second sync must be a no-op, got %+v", r)
		}
	}
}

func TestSyncPreservesUserContentAndDetectsDrift(t *testing.T) {
	f := newFixture(t)
	rootFile := filepath.Join(f.master, ".github", "copilot-instructions.md")
	mkdirs(t, filepath.Dir(rootFile))
	if err := os.WriteFile(rootFile, []byte("# Team notes\nUse tabs.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(f.project, f.store, DefaultSettings(), false); err != nil {
		t.Fatal(err)
	}
	content := read(t, rootFile)
	if !strings.HasPrefix(content, beginPrefix) || !strings.HasSuffix(content, "# Team notes\nUse tabs.\n") {
		t.Fatalf("contract must be prepended and user content kept:\n%s", content)
	}

	// A rule change makes the block outdated.
	if _, err := f.store.SaveRule(hardening.Rule{Scope: hardening.ScopeGlobal, Title: "Run the linter", Content: "make lint", Severity: hardening.SeverityMust, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	st, _ := Status(f.project, f.store, DefaultSettings())
	if s := byPath(st)[rootFile].Status; s != StatusOutdated {
		t.Fatalf("status %q, want outdated", s)
	}

	// A hand edit inside the block is kept unless forced.
	edited := strings.Replace(read(t, rootFile), "governed by DBridge", "governed by me", 1)
	if err := os.WriteFile(rootFile, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	res, _ := Sync(f.project, f.store, DefaultSettings(), false)
	if r := byPath(res)[rootFile]; r.Status != StatusModified || r.Action != ActionSkipped {
		t.Fatalf("hand-edited block: %+v, want modified/skipped", r)
	}
	if !strings.Contains(read(t, rootFile), "governed by me") {
		t.Fatal("unforced sync overwrote a hand edit")
	}
	res, _ = Sync(f.project, f.store, DefaultSettings(), true)
	if r := byPath(res)[rootFile]; r.Action != ActionWritten || !strings.Contains(read(t, rootFile), "Run the linter") {
		t.Fatalf("forced sync: %+v", r)
	}
}

func TestUninstallRemovesOnlyDBridgeContent(t *testing.T) {
	f := newFixture(t)
	rootFile := filepath.Join(f.master, ".github", "copilot-instructions.md")
	mkdirs(t, filepath.Dir(rootFile))
	if err := os.WriteFile(rootFile, []byte("# Team notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := DefaultSettings()
	s.Targets.AgentsMD = true
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if _, err := Uninstall(f.project, f.store, DefaultSettings(), false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, rootFile); got != "# Team notes\n" {
		t.Fatalf("user content must survive uninstall, got %q", got)
	}
	for _, p := range []string{
		filepath.Join(f.api, ".github"),
		filepath.Join(f.api, "AGENTS.md"),
		filepath.Join(f.master, "AGENTS.md"),
		filepath.Join(f.master, ".github", "instructions"),
	} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s should be removed (err=%v)", p, err)
		}
	}
	if _, err := os.Stat(f.api); err != nil {
		t.Fatal("repository folder must never be removed")
	}
	if ex := read(t, filepath.Join(f.api, ".git", "info", "exclude")); strings.Contains(ex, "copilot-instructions") {
		t.Errorf("exclude entries must be removed, got %q", ex)
	}
}

func TestStaleRepoRulesAreRemoved(t *testing.T) {
	f := newFixture(t)
	if _, err := Sync(f.project, f.store, DefaultSettings(), false); err != nil {
		t.Fatal(err)
	}
	apiRules := filepath.Join(f.master, ".github", "instructions", "dbridge-repo-services-api.instructions.md")
	rules, _ := f.store.ListRules(hardening.RuleFilter{Scope: hardening.ScopePath})
	for _, r := range rules {
		if err := f.store.DeleteRule(r.ID); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Sync(f.project, f.store, DefaultSettings(), false)
	if err != nil {
		t.Fatal(err)
	}
	if r := byPath(res)[apiRules]; r.Action != ActionRemoved {
		t.Fatalf("stale repository instructions: %+v", r)
	}
	if _, err := os.Stat(apiRules); !os.IsNotExist(err) {
		t.Fatal("stale file still present")
	}
}

func TestRootThatIsARepoGetsCombinedBlock(t *testing.T) {
	f := newFixture(t)
	mkdirs(t, filepath.Join(f.master, ".git", "info"))
	res, err := Sync(f.project, f.store, DefaultSettings(), false)
	if err != nil {
		t.Fatal(err)
	}
	r := byPath(res)[filepath.Join(f.master, ".github", "copilot-instructions.md")]
	if r.Level != LevelWorkspaceRepo {
		t.Fatalf("level %q, want %q", r.Level, LevelWorkspaceRepo)
	}
	if ex := read(t, filepath.Join(f.master, ".git", "info", "exclude")); !strings.Contains(ex, "/.github/instructions/dbridge-repo-services-api.instructions.md") {
		t.Errorf("files in a repository root are excluded locally, got %q", ex)
	}
}

func TestMethodologyTogglesShapeContract(t *testing.T) {
	s := DefaultSettings()
	s.Methodology = Methodology{}
	s.EmbedMustRules = false
	s.Exemption = "Only shell one-liners."
	body := renderContract(contractInput{Level: LevelWorkspace, ProjectName: "P", Settings: s})
	for _, absent := range []string{"mem_context", "Test first", "## Methodology", "MUST rules (snapshot)"} {
		if strings.Contains(body, absent) {
			t.Errorf("contract should not contain %q:\n%s", absent, body)
		}
	}
	if !strings.Contains(body, "Only shell one-liners.") || !strings.Contains(body, "hardening_get_rules") {
		t.Errorf("custom exemption and rules call expected:\n%s", body)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	f := newFixture(t)
	s, err := LoadSettings(f.store, f.project.ID)
	if err != nil || !reflect.DeepEqual(s, DefaultSettings()) {
		t.Fatalf("unsaved settings must be the defaults: %+v %v", s, err)
	}
	s.Enabled, s.Targets.AgentsMD = true, true
	if err := SaveSettings(f.store, f.project.ID, s); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSettings(f.store, f.project.ID)
	if err != nil || !reflect.DeepEqual(got, s) {
		t.Fatalf("round trip: %+v %v", got, err)
	}
}

// Regression probes from the independent verification (D1, D2, D4, malformed markers).

func TestSyncKeepsCRLFLineEndings(t *testing.T) {
	f := newFixture(t)
	p := filepath.Join(f.web, "AGENTS.md")
	if err := os.WriteFile(p, []byte("# mine\r\nline two\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := DefaultSettings()
	s.Targets.AgentsMD = true
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	got := read(t, p)
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("CRLF file got bare LF line endings: %q", got)
	}
	if st, _ := Status(f.project, f.store, s); byPath(st)[p].Status != StatusCurrent {
		t.Fatalf("CRLF file status %q, want current", byPath(st)[p].Status)
	}
	if _, err := Uninstall(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, p); got != "# mine\r\nline two\r\n" {
		t.Fatalf("uninstall must restore the CRLF file byte for byte, got %q", got)
	}
}

func TestSyncWritesThroughSymlinks(t *testing.T) {
	f := newFixture(t)
	target := filepath.Join(f.web, "CLAUDE.md")
	link := filepath.Join(f.web, "AGENTS.md")
	if err := os.WriteFile(target, []byte("# shared\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("CLAUDE.md", link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	s := DefaultSettings()
	s.Targets.AgentsMD = true
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("AGENTS.md must stay a symlink")
	}
	if !strings.Contains(read(t, target), "governed by DBridge") {
		t.Fatal("the contract must be written to the symlink target")
	}
	if _, err := Uninstall(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("uninstall must keep the symlink")
	}
	if got := read(t, target); got != "# shared\n" {
		t.Fatalf("uninstall must restore the target, got %q", got)
	}
}

func TestLocalOnlyFollowsSettingOnCurrentFiles(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	s.LocalOnly = false
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	exclude := filepath.Join(f.api, ".git", "info", "exclude")
	s.LocalOnly = true
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, exclude), "/.github/copilot-instructions.md") {
		t.Fatal("enabling local-only must exclude files that were already current")
	}
	s.LocalOnly = false
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(read(t, exclude), "copilot-instructions") {
		t.Fatal("disabling local-only must drop the exclude entries")
	}
}

func TestMalformedMarkersAreNeverDuplicated(t *testing.T) {
	f := newFixture(t)
	p := filepath.Join(f.web, ".github", "copilot-instructions.md")
	mkdirs(t, filepath.Dir(p))
	broken := beginPrefix + "0123456789abcdef -->\nhalf a block, end marker deleted\n"
	if err := os.WriteFile(p, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, force := range []bool{false, true} {
		res, _ := Sync(f.project, f.store, DefaultSettings(), force)
		if r := byPath(res)[p]; r.Action == ActionWritten {
			t.Fatalf("force=%v: a file with broken markers must not be rewritten: %+v", force, r)
		}
	}
	if got := read(t, p); got != broken {
		t.Fatalf("broken file changed: %q", got)
	}
}

// --- Phase 2: role agents ---

func agentsSettings() Settings {
	s := DefaultSettings()
	s.Targets.Agents = true
	s.Agents.Explorer.Models = []string{"Claude Haiku 4.5 (copilot)", "GPT-5 mini (copilot)"}
	s.Agents.Explorer.Effort = "low"
	s.Agents.Implementer.Models = []string{"Claude Sonnet 4.5 (copilot)"}
	return s
}

func TestRoleAgentsAreWrittenAtBothLevels(t *testing.T) {
	f := newFixture(t)
	res, err := Sync(f.project, f.store, agentsSettings(), false)
	if err != nil {
		t.Fatal(err)
	}
	got := byPath(res)
	for _, dir := range []string{f.master, f.api, f.web} {
		for _, role := range []string{"orchestrator", "explorer", "implementer", "verifier", "reviewer"} {
			p := filepath.Join(dir, ".github", "agents", "dbridge-"+role+".agent.md")
			if got[p].Action != ActionWritten || got[p].Kind != KindAgent {
				t.Fatalf("%s: %+v", p, got[p])
			}
		}
	}
	explorer := read(t, filepath.Join(f.api, ".github", "agents", "dbridge-explorer.agent.md"))
	for _, want := range []string{
		"---\nname: dbridge-explorer\n",
		"model: ['Claude Haiku 4.5 (copilot)', 'GPT-5 mini (copilot)']\n",
		"reasoning-effort: 'low'\n",
		"tools: ['read', 'search', 'dbridge/hardening_get_rules', 'dbridge/mem_context', 'dbridge/mem_search', 'dbridge/mem_get']\n",
		"user-invocable: false\n",
		"governed by DBridge",
		"API handlers validate input", // MUST snapshot of the repository
	} {
		if !strings.Contains(explorer, want) {
			t.Errorf("explorer agent lacks %q:\n%s", want, explorer)
		}
	}
	if strings.Contains(explorer, "'edit'") || strings.Contains(explorer, "'execute'") {
		t.Error("explorer must be read-only")
	}
	impl := read(t, filepath.Join(f.api, ".github", "agents", "dbridge-implementer.agent.md"))
	if !strings.Contains(impl, "model: 'Claude Sonnet 4.5 (copilot)'\n") || !strings.Contains(impl, "'edit'") {
		t.Errorf("implementer: single model as a string and edit tool expected:\n%s", impl)
	}
	if !strings.Contains(read(t, filepath.Join(f.master, ".github", "copilot-instructions.md")), "`dbridge-orchestrator`") {
		t.Error("the contract must point to the orchestrator agent when role agents are on")
	}
	orch := read(t, filepath.Join(f.master, ".github", "agents", "dbridge-orchestrator.agent.md"))
	if strings.Contains(orch, "model:") || strings.Contains(orch, "user-invocable: false") {
		t.Errorf("orchestrator without models inherits the chat model and stays in the picker:\n%s", orch)
	}
	if !strings.Contains(orch, "'agent'") || !strings.Contains(orch, "agents: ['dbridge-explorer', 'dbridge-implementer', 'dbridge-verifier', 'dbridge-reviewer']") {
		t.Errorf("orchestrator must be able to delegate to its workers:\n%s", orch)
	}
}

func TestDisabledRolesAndTargetRemoveAgents(t *testing.T) {
	f := newFixture(t)
	s := agentsSettings()
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	reviewer := filepath.Join(f.web, ".github", "agents", "dbridge-reviewer.agent.md")
	s.Agents.Reviewer.Enabled = false
	res, _ := Sync(f.project, f.store, s, false)
	if r := byPath(res)[reviewer]; r.Action != ActionRemoved {
		t.Fatalf("disabled role: %+v", r)
	}
	orch := read(t, filepath.Join(f.web, ".github", "agents", "dbridge-orchestrator.agent.md"))
	if strings.Contains(orch, "dbridge-reviewer") {
		t.Error("orchestrator must not list a disabled worker")
	}
	s.Targets.Agents = false
	if _, err := Sync(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.web, ".github", "agents")); !os.IsNotExist(err) {
		t.Fatal("turning the target off must remove the agents folder")
	}
	if _, err := os.Stat(filepath.Join(f.web, ".github", "copilot-instructions.md")); err != nil {
		t.Fatal("contract must survive agent removal")
	}
}

func TestUninstallRemovesAgents(t *testing.T) {
	f := newFixture(t)
	if _, err := Sync(f.project, f.store, agentsSettings(), false); err != nil {
		t.Fatal(err)
	}
	if _, err := Uninstall(f.project, f.store, DefaultSettings(), false); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{f.master, f.api, f.web} {
		if _, err := os.Stat(filepath.Join(dir, ".github")); !os.IsNotExist(err) {
			t.Errorf("%s/.github should be gone after uninstall", dir)
		}
	}
}

func TestModelListsAreCleaned(t *testing.T) {
	if got := cleanModels([]string{" a ", "", "b", "a"}); strings.Join(got, "|") != "a|b" {
		t.Fatalf("cleanModels = %q", got)
	}
	if yamlQuote("it's") != "'it''s'" {
		t.Fatal("single quotes must be doubled in YAML")
	}
}

func verificationWrite(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0644); err != nil {
		t.Fatal(err)
	}
}
func verificationAbsent(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Errorf("%s should be absent; stat: %v", p, err)
	}
}
func verificationSync(t *testing.T, f fixture, s Settings) map[string]FileStatus {
	t.Helper()
	rows, err := Sync(f.project, f.store, s, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Action == ActionFailed {
			t.Errorf("sync failed: %+v", row)
		}
	}
	return byPath(rows)
}
func TestVerificationAgentLifecycle(t *testing.T) {
	f := newFixture(t)
	// Literal brackets must not make the stale scan interpret a directory as a glob.
	root := f.master + "[QA]"
	if err := os.Rename(f.master, root); err != nil {
		t.Fatal(err)
	}
	f.project.Roots = []string{root}
	api := filepath.Join(root, "services", "api")
	s := DefaultSettings()
	s.LocalOnly = true
	verificationSync(t, f, s)
	verificationAbsent(t, agentPath(root, RoleExplorer))
	s.Targets.Agents = true
	first := verificationSync(t, f, s)
	for _, dir := range []string{root, api, filepath.Join(root, "web")} {
		for _, role := range []string{RoleOrchestrator, RoleExplorer, RoleImplementer, RoleVerifier, RoleReviewer} {
			p := agentPath(dir, role)
			if first[p].Action != ActionWritten {
				t.Errorf("%s: %+v", p, first[p])
			}
		}
	}
	s.Agents.Explorer.Enabled = false
	rows := verificationSync(t, f, s)
	for _, dir := range []string{root, api} {
		p := agentPath(dir, RoleExplorer)
		verificationAbsent(t, p)
		if rows[p].Action != ActionRemoved {
			t.Errorf("%s: %+v", p, rows[p])
		}
		if strings.Contains(read(t, agentPath(dir, RoleOrchestrator)), "dbridge-explorer") {
			t.Error("disabled worker still referenced")
		}
	}
	excluded := read(t, filepath.Join(api, ".git", "info", "exclude"))
	if strings.Contains(excluded, "dbridge-explorer.agent.md") || !strings.Contains(excluded, "dbridge-orchestrator.agent.md") {
		t.Errorf("exclude inconsistent: %s", excluded)
	}
	s.Agents.Explorer.Enabled = true
	verificationSync(t, f, s)
	keep := filepath.Join(root, ".github", "agents", "dbridge-user.agent.md")
	verificationWrite(t, keep, "own agent")
	s.Targets.Agents = false
	verificationSync(t, f, s)
	verificationAbsent(t, filepath.Join(api, ".github", "agents"))
	if read(t, keep) != "own agent" {
		t.Error("lost user agent")
	}
	s.Targets.Agents = true
	verificationSync(t, f, s)
	s.Targets.Agents = false // Uninstall must see all files even when role settings are now off.
	s.Agents.Explorer.Enabled = false
	if _, err := Uninstall(f.project, f.store, s, false); err != nil {
		t.Fatal(err)
	}
	verificationAbsent(t, filepath.Join(api, ".github"))
	if read(t, keep) != "own agent" {
		t.Error("uninstall lost user agent")
	}
}
func TestVerificationAgentNameCollision(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	s.Targets.Agents = true
	p := agentPath(f.master, RoleExplorer)
	own := "---\nname: My Explorer\n---\nOwn instructions\n"
	verificationWrite(t, p, own)
	row := verificationSync(t, f, s)[p]
	if got := read(t, p); got != own || row.Action != ActionSkipped {
		t.Fatalf("expected unmanaged collision to be skipped; action=%s status=%s, content %q", row.Action, row.Status, got)
	}
	rows, err := Sync(f.project, f.store, s, true)
	if err != nil {
		t.Fatal(err)
	}
	if byPath(rows)[p].Action != ActionSkipped || read(t, p) != own {
		t.Fatal("force must not overwrite an unmanaged file")
	}
}
func TestVerificationAgentFrontMatterEdits(t *testing.T) {
	for _, operation := range []string{"sync", "disable", "uninstall"} {
		t.Run(operation, func(t *testing.T) {
			f := newFixture(t)
			s := DefaultSettings()
			s.Targets.Agents = true
			p := agentPath(f.master, RoleExplorer)
			verificationSync(t, f, s)
			before := strings.Replace(read(t, p), "name: dbridge-explorer", "name: My Explorer", 1)
			verificationWrite(t, p, before)
			switch operation {
			case "disable":
				s.Agents.Explorer.Enabled = false
				verificationSync(t, f, s)
			case "uninstall":
				if _, err := Uninstall(f.project, f.store, s, false); err != nil {
					t.Fatal(err)
				}
			case "sync":
				verificationSync(t, f, s)
			}
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("edited front matter deleted: %v", err)
			}
			if string(got) != before {
				t.Error("edited front matter overwritten")
			}
			if operation == "sync" {
				rows, err := Sync(f.project, f.store, s, true)
				if err != nil {
					t.Fatal(err)
				}
				if row := byPath(rows)[p]; row.Action != ActionWritten || row.Status != StatusCurrent {
					t.Fatalf("force did not restore managed file: %+v", row)
				}
			}
		})
	}
}
func TestVerificationWindowsCaseAlias(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	s.Targets.Agents = true
	verificationSync(t, f, s)
	p := agentPath(f.master, RoleExplorer)
	alt := filepath.Join(filepath.Dir(p), "dbridge-Explorer.agent.md")
	if err := os.Rename(p, alt); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Skip("filesystem is case sensitive")
	}
	rows := verificationSync(t, f, s)
	if _, err := os.Stat(p); err != nil {
		t.Errorf("an enabled role was deleted via its case alias: %v (rows %v and %v)", err, rows[p], rows[alt])
	}
}
func TestVerificationAgentYAMLScalars(t *testing.T) {
	s := agentsSettings()
	f := newFixture(t)
	p := agentPath(f.master, RoleExplorer)
	for _, tt := range []struct{ model, quoted string }{
		{"null", "'null'"},
		{"123", "'123'"},
		{"true", "'true'"},
		{"? mystery", "'? mystery'"},
		{"line\nother: field", `"line\nother: field"`},
		{"O'Reilly: # one", "'O''Reilly: # one'"},
	} {
		t.Run(tt.model, func(t *testing.T) {
			for _, models := range [][]string{{tt.model}, {tt.model, "fallback"}} {
				s.Agents.Explorer.Models = models
				got, err := Preview(f.project, f.store, s, p)
				if err != nil {
					t.Fatal(err)
				}
				want := tt.quoted
				if len(models) > 1 {
					want = "[" + want + ", 'fallback']"
				}
				if !strings.Contains(got, "\nmodel: "+want+"\n") {
					t.Errorf("expected YAML string(s) %q in %s", want, got)
				}
			}
		})
	}
}
func TestVerificationAgentDirectorySymlink(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	s.Targets.Agents = true
	shared := filepath.Join(t.TempDir(), "shared")
	own := filepath.Join(shared, "user.agent.md")
	verificationWrite(t, own, "untouched")
	link := filepath.Join(f.master, ".github", "agents")
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	verificationSync(t, f, s)
	s.Targets.Agents = false
	verificationSync(t, f, s)
	if _, err := os.Readlink(link); err != nil {
		t.Errorf("cleanup removed user directory symlink although target was not empty: %v", err)
	}
	if read(t, own) != "untouched" {
		t.Error("user agent changed")
	}
}

func TestLegacyAgentUpgradesOnlyWithExpectedHeader(t *testing.T) {
	f := newFixture(t)
	s := agentsSettings()
	p := agentPath(f.master, RoleExplorer)
	want, _, err := plan(f.project, f.store, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range want {
		if d.Path != p {
			continue
		}
		legacy := d.LegacyPrefix + renderBlock(d.Body) + "\n"
		edited := strings.Replace(legacy, "name: dbridge-explorer", "name: My Explorer", 1)
		verificationWrite(t, p, edited)
		if row := verificationSync(t, f, s)[p]; row.Action != ActionSkipped || read(t, p) != edited {
			t.Fatalf("edited legacy file was not preserved: %+v", row)
		}
		verificationWrite(t, p, legacy)
		if row := verificationSync(t, f, s)[p]; row.Action != ActionWritten || read(t, p) != d.content() {
			t.Fatalf("unmodified legacy agent did not upgrade: %+v", row)
		}
		return
	}
	t.Fatal("agent missing from plan")
}

func TestLocalOnlyPreservesUnownedExcludeLines(t *testing.T) {
	f := newFixture(t)
	s := DefaultSettings()
	p := filepath.Join(f.api, ".git", "info", "exclude")
	const plain = "/.github/copilot-instructions.md"
	const userContent = "# user entries\r\n" + plain + "\r\n/.cache/\r\n"
	for _, setup := range []string{"preexisting", "added after sync"} {
		t.Run(setup, func(t *testing.T) {
			if setup == "preexisting" {
				verificationWrite(t, p, userContent)
			} else {
				verificationWrite(t, p, "# user entries\r\n/.cache/\r\n")
			}
			verificationSync(t, f, s)
			before := read(t, p)
			verificationSync(t, f, s)
			if before != read(t, p) {
				t.Fatal("applying local-only twice changed exclude")
			}
			want := userContent
			if setup == "added after sync" {
				raw, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				verificationWrite(t, p, string(raw)+plain+"\r\n")
				want = "# user entries\r\n/.cache/\r\n" + plain + "\r\n"
			}
			if _, err := Uninstall(f.project, f.store, s, false); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Fatalf("exclude after uninstall = %q, want user lines %q", got, want)
			}
		})
	}
}

func TestExcludeMatchesLiteralPathInGit(t *testing.T) {
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("requires Git and Unix filenames")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git unavailable:", err)
	}
	root := t.TempDir()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_TEMPLATE_DIR", "")
	run := func(args ...string) int {
		t.Helper()
		cmd := exec.Command(git, args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err == nil {
			return 0
		}
		if exit, ok := err.(*exec.ExitError); ok && args[0] == "check-ignore" {
			return exit.ExitCode()
		}
		t.Fatalf("git %v: %v: %s", args, err, out)
		return -1
	}
	run("init", "-q")
	const literal = `#!a[bc]*?\ file `
	target := filepath.Join(root, literal)
	if err := addExclude(root, target); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		code int
	}{{literal, 0}, {`#!ab-any-x file`, 1}, {strings.TrimSuffix(literal, " "), 1}} {
		if code := run("check-ignore", "--no-index", "-q", "--", tt.name); code != tt.code {
			t.Errorf("check-ignore %q exit %d, want %d", tt.name, code, tt.code)
		}
	}
	if err := removeExclude(root, target); err != nil {
		t.Fatal(err)
	}
	if code := run("check-ignore", "--no-index", "-q", "--", literal); code != 1 {
		t.Fatalf("removed exclusion still applies: git exit %d", code)
	}
}

func TestApplyToEscapesFolderNames(t *testing.T) {
	f := newFixture(t)
	repoName := "#!a[b],{c}'"
	want := `#!a[[]b[]][,][{]{,}c[}]'/**`
	if runtime.GOOS != "windows" {
		repoName += `*?"`
		want = `#!a[[]b[]][,][{]{,}c[}]'[*][?]\"/**`
	}
	repo := filepath.Join(f.master, "services", repoName)
	mkdirs(t, filepath.Join(repo, ".git", "info"))
	if _, err := f.store.SaveRule(hardening.Rule{
		Scope: hardening.ScopePath, Path: repo, Title: "Scope this rule", Content: "A rule only for this repository.",
		Severity: hardening.SeverityMust, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	p := repoRulesPath(f.master, "services/"+repoName)
	verificationSync(t, f, DefaultSettings())
	got := read(t, p)
	if !strings.HasPrefix(got, "---\napplyTo: \"services/"+want+"\"\n---\n") {
		t.Fatalf("applyTo must target the literal repository path: %q", strings.SplitN(got, "\n", 3)[1])
	}
}
