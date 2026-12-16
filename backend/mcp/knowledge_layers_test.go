package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/hardening"
	"oramcp/backend/memory"
)

func (f knowledgeFixture) addProject(t *testing.T) hardening.Workspace {
	t.Helper()
	ws, err := f.hard.SaveWorkspace(hardening.Workspace{Name: "Acme", Roots: []string{f.project}})
	if err != nil {
		t.Fatalf("SaveWorkspace: %v", err)
	}
	return ws
}

func (f knowledgeFixture) save(t *testing.T, args map[string]interface{}) (string, bool) {
	t.Helper()
	if _, ok := args["project_path"]; !ok {
		args["project_path"] = f.project
	}
	if _, ok := args["type"]; !ok {
		args["type"] = "decision"
	}
	if _, ok := args["content"]; !ok {
		args["content"] = "content for " + args["title"].(string)
	}
	return f.call(t, "mem_save", args)
}

func savedID(t *testing.T, text string) float64 {
	t.Helper()
	var r struct {
		ID float64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(text), &r); err != nil || r.ID == 0 {
		t.Fatalf("bad save result: %s", text)
	}
	return r.ID
}

func TestMemSaveDefaultsToRepoLayer(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.save(t, map[string]interface{}{"title": "repo note"})
	if isErr || !strings.Contains(text, `"layer": "repo"`) {
		t.Fatalf("save = %s", text)
	}
	mem, _ := f.server.knowledge()
	st, _, _ := mem.Open(f.project)
	if list, _ := st.List(memory.ListInput{}); len(list) != 1 || list[0].Title != "repo note" || list[0].Status != "active" {
		t.Fatalf("repo store = %+v", list)
	}
}

func TestMemSaveRepoLayerWithoutRepoErrors(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.call(t, "mem_save", map[string]interface{}{"title": "x", "type": "decision", "content": "y"})
	if !isErr || !strings.Contains(text, "project_path") || !strings.Contains(text, "repository") {
		t.Fatalf("expected repo error suggesting project_path, got %q", text)
	}
}

func TestMemSaveProjectLayer(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.save(t, map[string]interface{}{"title": "shared fact", "layer": "project"})
	if !isErr || !strings.Contains(text, "repo") || !strings.Contains(text, "project") || !strings.Contains(text, "add") {
		t.Fatalf("expected error naming the repo and asking to add it to a project, got %q", text)
	}
	if !strings.Contains(text, filepath.Base(f.project)) {
		t.Fatalf("error must name the repo %q: %s", filepath.Base(f.project), text)
	}
	f.addProject(t)
	text, isErr = f.save(t, map[string]interface{}{"title": "shared fact", "layer": "project", "topic_key": "shared/fact"})
	if isErr || !strings.Contains(text, `"layer": "project"`) {
		t.Fatalf("project save = %s", text)
	}
	// the repo store must not contain it
	mem, _ := f.server.knowledge()
	rs, _, _ := mem.Open(f.project)
	if list, _ := rs.List(memory.ListInput{}); len(list) != 0 {
		t.Fatalf("project memory leaked into repo store: %+v", list)
	}
}

func TestMemSaveGlobalIsProposal(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.save(t, map[string]interface{}{"title": "company convention zulu", "layer": "global"})
	if isErr {
		t.Fatalf("global save = %s", text)
	}
	for _, want := range []string{`"layer": "global"`, `"status": "proposed"`, "approval"} {
		if !strings.Contains(text, want) {
			t.Fatalf("result missing %q: %s", want, text)
		}
	}
	text, _ = f.call(t, "mem_search", map[string]interface{}{"project_path": f.project, "query": "zulu"})
	if strings.Contains(text, "company convention") {
		t.Fatalf("proposal visible before approval: %s", text)
	}
	mem, _ := f.server.knowledge()
	g, _ := mem.OpenGlobal()
	props, _ := g.List(memory.ListInput{Status: "proposed"})
	if len(props) != 1 {
		t.Fatalf("proposals = %+v", props)
	}
	if _, err := g.Approve(props[0].ID); err != nil {
		t.Fatal(err)
	}
	text, _ = f.call(t, "mem_search", map[string]interface{}{"project_path": f.project, "query": "zulu"})
	if !strings.Contains(text, "company convention") || !strings.Contains(text, `"layer": "global"`) {
		t.Fatalf("approved global memory not visible: %s", text)
	}
}

func TestMemSaveGlobalWorksWithoutRepo(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.call(t, "mem_save", map[string]interface{}{"title": "g", "type": "decision", "content": "c", "layer": "global"})
	if isErr || !strings.Contains(text, "proposed") {
		t.Fatalf("global save without repo = %s", text)
	}
}

func TestMemSaveLegacyPersonalScopeMapsToGlobalProposal(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.save(t, map[string]interface{}{"title": "old style", "scope": "personal"})
	if isErr || !strings.Contains(text, `"layer": "global"`) || !strings.Contains(text, `"status": "proposed"`) {
		t.Fatalf("personal scope = %s", text)
	}
	mem, _ := f.server.knowledge()
	rs, _, _ := mem.Open(f.project)
	if list, _ := rs.List(memory.ListInput{}); len(list) != 0 {
		t.Fatalf("personal scope must not write the repo store: %+v", list)
	}
	// explicit scope=project keeps working on the repo layer
	text, isErr = f.save(t, map[string]interface{}{"title": "explicit project scope", "scope": "project"})
	if isErr || !strings.Contains(text, `"layer": "repo"`) {
		t.Fatalf("scope=project = %s", text)
	}
}

func TestMemSaveInvalidLayer(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.save(t, map[string]interface{}{"title": "x", "layer": "galaxy"})
	if !isErr || !strings.Contains(text, "layer") {
		t.Fatalf("invalid layer = %q", text)
	}
}

func TestMemSearchAndContextAreLayered(t *testing.T) {
	f := newKnowledgeFixture(t)
	f.addProject(t)
	f.save(t, map[string]interface{}{"title": "alpha repo fact", "layer": "repo"})
	f.save(t, map[string]interface{}{"title": "alpha project fact", "layer": "project"})
	mem, _ := f.server.knowledge()
	g, _ := mem.OpenGlobal()
	if _, err := g.Save(memory.SaveInput{Type: "decision", Title: "alpha global fact", Content: "c"}); err != nil {
		t.Fatal(err)
	}
	text, isErr := f.call(t, "mem_search", map[string]interface{}{"project_path": f.project, "query": "alpha"})
	if isErr {
		t.Fatal(text)
	}
	var hits []struct {
		Title string `json:"title"`
		Layer string `json:"layer"`
	}
	if err := json.Unmarshal([]byte(text), &hits); err != nil || len(hits) != 3 {
		t.Fatalf("hits = %s", text)
	}
	if hits[0].Layer != "repo" || hits[1].Layer != "project" || hits[2].Layer != "global" {
		t.Fatalf("order = %+v", hits)
	}
	ctx, isErr := f.call(t, "mem_context", map[string]interface{}{"project_path": f.project})
	if isErr || !strings.Contains(ctx, "# Memory context") || !strings.Contains(ctx, "## Repo: ") ||
		!strings.Contains(ctx, "## Project: Acme") || !strings.Contains(ctx, "## Global") ||
		!strings.Contains(ctx, "alpha global fact") {
		t.Fatalf("context = %s", ctx)
	}
}

func TestMemSearchAndContextWithoutRepoUseGlobalOnly(t *testing.T) {
	f := newKnowledgeFixture(t)
	mem, _ := f.server.knowledge()
	g, _ := mem.OpenGlobal()
	g.Save(memory.SaveInput{Type: "decision", Title: "everyone knows omega", Content: "c"})
	text, isErr := f.call(t, "mem_search", map[string]interface{}{"query": "omega"})
	if isErr || !strings.Contains(text, "everyone knows omega") {
		t.Fatalf("search = %q", text)
	}
	ctx, isErr := f.call(t, "mem_context", map[string]interface{}{})
	if isErr || !strings.Contains(ctx, "everyone knows omega") || strings.Contains(ctx, "## Repo") {
		t.Fatalf("context = %q", ctx)
	}
}

func TestMemGetUpdateDeleteHonorLayer(t *testing.T) {
	f := newKnowledgeFixture(t)
	f.addProject(t)
	text, _ := f.save(t, map[string]interface{}{"title": "project thing", "layer": "project"})
	id := savedID(t, text)
	// default layer is repo: the id does not exist there
	if _, isErr := f.call(t, "mem_get", map[string]interface{}{"project_path": f.project, "id": id}); !isErr {
		t.Fatal("mem_get default layer must be repo")
	}
	got, isErr := f.call(t, "mem_get", map[string]interface{}{"project_path": f.project, "id": id, "layer": "project"})
	if isErr || !strings.Contains(got, "project thing") {
		t.Fatalf("mem_get project = %s", got)
	}
	upd, isErr := f.call(t, "mem_update", map[string]interface{}{"project_path": f.project, "id": id, "layer": "project", "title": "renamed"})
	if isErr || !strings.Contains(upd, `"revision"`) {
		t.Fatalf("mem_update project = %s", upd)
	}
	if out, isErr := f.call(t, "mem_delete", map[string]interface{}{"project_path": f.project, "id": id, "layer": "project"}); isErr || !strings.Contains(out, "soft-deleted") {
		t.Fatalf("mem_delete project = %s", out)
	}
}

func TestGlobalMutationsRefusedForAgents(t *testing.T) {
	f := newKnowledgeFixture(t)
	mem, _ := f.server.knowledge()
	g, _ := mem.OpenGlobal()
	res, _ := g.Save(memory.SaveInput{Type: "decision", Title: "curated", Content: "c"})
	id := float64(res.Observation.ID)
	const msg = "global memory is curated by the operator; propose with mem_save layer=global"
	for name, args := range map[string]map[string]interface{}{
		"mem_update": {"id": id, "title": "hijack"},
		"mem_delete": {"id": id},
		"mem_judge":  {"relation_id": "abc", "relation": "related"},
	} {
		args["layer"] = "global"
		args["project_path"] = f.project
		text, isErr := f.call(t, name, args)
		if !isErr || !strings.Contains(text, msg) {
			t.Errorf("%s on global = %q", name, text)
		}
	}
	// the observation is untouched and readable
	got, isErr := f.call(t, "mem_get", map[string]interface{}{"project_path": f.project, "id": id, "layer": "global"})
	if isErr || !strings.Contains(got, "curated") || strings.Contains(got, "hijack") {
		t.Fatalf("mem_get global = %s", got)
	}
}

func TestMemJudgeOnRepoLayerStillWorks(t *testing.T) {
	f := newKnowledgeFixture(t)
	f.save(t, map[string]interface{}{"title": "database pooling strategy", "topic_key": "db/pool"})
	text, _ := f.save(t, map[string]interface{}{"title": "database pooling strategy v2", "content": "different", "topic_key": "other/pool"})
	var res struct {
		Candidates []struct {
			RelationID string `json:"relationId"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(text), &res); err != nil || len(res.Candidates) == 0 {
		t.Fatalf("expected candidates: %s", text)
	}
	out, isErr := f.call(t, "mem_judge", map[string]interface{}{"project_path": f.project, "relation_id": res.Candidates[0].RelationID, "relation": "related"})
	if isErr || !strings.Contains(out, "judged as related") {
		t.Fatalf("mem_judge = %s", out)
	}
}

func TestSessionToolsNeedRepo(t *testing.T) {
	f := newKnowledgeFixture(t)
	for name, args := range map[string]map[string]interface{}{
		"mem_session_start": {},
		"mem_session_end":   {"session_id": "s", "summary": "x"},
		"mem_save_prompt":   {"content": "x"},
	} {
		text, isErr := f.call(t, name, args)
		if !isErr || !strings.Contains(text, "project_path") {
			t.Errorf("%s without repo = %q", name, text)
		}
	}
	if _, isErr := f.call(t, "mem_save_prompt", map[string]interface{}{"project_path": f.project, "content": "x"}); isErr {
		t.Fatal("mem_save_prompt with repo must work")
	}
}

func TestMemCurrentProjectReturnsChain(t *testing.T) {
	f := newKnowledgeFixture(t)
	text, isErr := f.call(t, "mem_current_project", map[string]interface{}{"project_path": f.project})
	var out struct {
		Path    string                 `json:"path"`
		Repo    map[string]interface{} `json:"repo"`
		Project map[string]interface{} `json:"project"`
		Levels  []string               `json:"levels"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil || isErr {
		t.Fatalf("current project = %s", text)
	}
	if out.Repo == nil || out.Repo["root"] != f.project || out.Project != nil || strings.Join(out.Levels, ",") != "repo,global" {
		t.Fatalf("chain without project = %+v", out)
	}
	ws := f.addProject(t)
	text, _ = f.call(t, "mem_current_project", map[string]interface{}{"project_path": f.project})
	json.Unmarshal([]byte(text), &out)
	if out.Project == nil || out.Project["id"] != ws.ID || out.Project["name"] != "Acme" || strings.Join(out.Levels, ",") != "repo,project,global" {
		t.Fatalf("chain with project = %+v (%s)", out, text)
	}
	home, _ := os.UserHomeDir()
	text, _ = f.call(t, "mem_current_project", map[string]interface{}{"project_path": home})
	out.Repo = map[string]interface{}{"x": 1}
	json.Unmarshal([]byte(text), &out)
	if out.Repo != nil && len(out.Repo) > 0 && out.Repo["x"] != nil {
		t.Fatalf("home must have no repo: %s", text)
	}
	if !strings.Contains(text, `"repo": null`) || strings.Join(out.Levels, ",") != "global" {
		t.Fatalf("home chain = %s", text)
	}
}

func TestKnowledgeInstructionsExplainLayers(t *testing.T) {
	f := newKnowledgeFixture(t)
	raw := f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`), "test")
	for _, want := range []string{"layer", "global", "approval"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("instructions missing %q", want)
		}
	}
	raw = f.server.ProcessJSONRPC(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`), "test")
	if !strings.Contains(string(raw), `"repo","project","global"`) {
		t.Errorf("tools/list missing layer enum: %s", raw)
	}
}
