package main

import (
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"oramcp/backend/contextchain"
	"oramcp/backend/hardening"
	"oramcp/backend/memlayers"
	"oramcp/backend/memory"
)

// openKnowledgeServices opens the project memory manager and the central
// hardening store. A hardening failure is reported and leaves the store nil.
func openKnowledgeServices() (*memory.Manager, *hardening.Store) {
	mem := memory.NewManager("")
	hard, err := hardening.Open(hardening.DefaultPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "dbridge: hardening rules unavailable: %v\n", err)
		return mem, nil
	}
	return mem, hard
}

// --- Project Memory ---

func (a *App) memoryStore(path string) (*memory.Store, error) {
	if a.memoryMgr == nil {
		return nil, fmt.Errorf("project memory is not available")
	}
	store, _, err := a.memoryMgr.Open(path)
	return store, err
}

func (a *App) MemoryListProjects() ([]memory.ProjectInfo, error) {
	if a.memoryMgr == nil {
		return nil, fmt.Errorf("project memory is not available")
	}
	return a.memoryMgr.Projects()
}

func (a *App) MemorySelectProjectFolder() (string, error) {
	return a.selectFolder("Select project folder")
}

func (a *App) MemoryOpenProject(path string) (memory.ProjectInfo, error) {
	if a.memoryMgr == nil {
		return memory.ProjectInfo{}, fmt.Errorf("project memory is not available")
	}
	_, project, err := a.memoryMgr.Open(path)
	if err != nil {
		return memory.ProjectInfo{}, err
	}
	return memory.ProjectInfo{
		Root:         project.Root,
		Name:         project.Name,
		DBPath:       project.DBPath,
		LastOpenedAt: time.Now(),
		Exists:       true,
	}, nil
}

func (a *App) MemoryForgetProject(root string) error {
	if a.memoryMgr == nil {
		return fmt.Errorf("project memory is not available")
	}
	return a.memoryMgr.Forget(root)
}

func (a *App) MemoryStats(path string) (memory.Stats, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return memory.Stats{}, err
	}
	return store.Stats()
}

func (a *App) MemoryList(path string, filter memory.ListInput) ([]memory.Observation, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return nil, err
	}
	return store.List(filter)
}

func (a *App) MemoryGet(path string, id int64) (memory.ObservationDetail, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return memory.ObservationDetail{}, err
	}
	return store.Get(id)
}

func (a *App) MemorySave(path string, input memory.SaveInput) (memory.SaveResult, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return memory.SaveResult{}, err
	}
	return store.Save(input)
}

func (a *App) MemoryUpdate(path string, id int64, input memory.UpdateInput) (memory.Observation, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return memory.Observation{}, err
	}
	return store.Update(id, input)
}

func (a *App) MemoryDelete(path string, id int64, hard bool) error {
	store, err := a.memoryStore(path)
	if err != nil {
		return err
	}
	return store.Delete(id, hard)
}

func (a *App) MemoryRestore(path string, id int64) error {
	store, err := a.memoryStore(path)
	if err != nil {
		return err
	}
	return store.Restore(id)
}

func (a *App) MemorySetPinned(path string, id int64, pinned bool) error {
	store, err := a.memoryStore(path)
	if err != nil {
		return err
	}
	return store.SetPinned(id, pinned)
}

func (a *App) MemorySessions(path string, limit int) ([]memory.Session, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return nil, err
	}
	return store.Sessions(limit)
}

func (a *App) MemoryRelations(path string, status string, limit int) ([]memory.Relation, error) {
	store, err := a.memoryStore(path)
	if err != nil {
		return nil, err
	}
	return store.Relations(status, limit)
}

func (a *App) MemoryJudge(path string, relationID string, relation string, reasoning string) error {
	store, err := a.memoryStore(path)
	if err != nil {
		return err
	}
	return store.Judge(relationID, relation, reasoning, 1)
}

// --- Hardening Rules ---

func (a *App) hardening() (*hardening.Store, error) {
	if a.hardeningStore == nil {
		return nil, fmt.Errorf("hardening rules store is not available")
	}
	return a.hardeningStore, nil
}

func (a *App) HardeningListWorkspaces() ([]hardening.Workspace, error) {
	store, err := a.hardening()
	if err != nil {
		return nil, err
	}
	return store.ListWorkspaces()
}

func (a *App) HardeningSaveWorkspace(ws hardening.Workspace) (hardening.Workspace, error) {
	store, err := a.hardening()
	if err != nil {
		return hardening.Workspace{}, err
	}
	saved, err := store.SaveWorkspace(ws)
	if err == nil {
		a.harnessAutoSync()
	}
	return saved, err
}

func (a *App) HardeningDeleteWorkspace(id string) error {
	store, err := a.hardening()
	if err != nil {
		return err
	}
	a.harnessForget(id)
	return store.DeleteWorkspace(id)
}

func (a *App) HardeningListRules(filter hardening.RuleFilter) ([]hardening.Rule, error) {
	store, err := a.hardening()
	if err != nil {
		return nil, err
	}
	return store.ListRules(filter)
}

func (a *App) HardeningSaveRule(rule hardening.Rule) (hardening.Rule, error) {
	store, err := a.hardening()
	if err != nil {
		return hardening.Rule{}, err
	}
	saved, err := store.SaveRule(rule)
	if err == nil {
		a.harnessAutoSync()
	}
	return saved, err
}

func (a *App) HardeningDeleteRule(id string) error {
	store, err := a.hardening()
	if err != nil {
		return err
	}
	if err := store.DeleteRule(id); err != nil {
		return err
	}
	a.harnessAutoSync()
	return nil
}

func (a *App) HardeningSetRuleEnabled(id string, enabled bool) error {
	store, err := a.hardening()
	if err != nil {
		return err
	}
	if err := store.SetRuleEnabled(id, enabled); err != nil {
		return err
	}
	a.harnessAutoSync()
	return nil
}

func (a *App) HardeningPreview(path string) (hardening.Effective, error) {
	store, err := a.hardening()
	if err != nil {
		return hardening.Effective{}, err
	}
	return store.Effective(path)
}

func (a *App) HardeningSelectFolder() (string, error) {
	return a.selectFolder("Select folder")
}

func (a *App) HardeningExport() (string, error) {
	store, err := a.hardening()
	if err != nil {
		return "", err
	}
	if a.ctx == nil {
		return "", fmt.Errorf("application context is not ready")
	}
	target, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export hardening rules",
		DefaultFilename: "dbridge-hardening.json",
		Filters:         []runtime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil || target == "" {
		return "", err
	}
	data, err := store.ExportJSON()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(target, data, 0600); err != nil {
		return "", fmt.Errorf("failed to write %s: %w", target, err)
	}
	return target, nil
}

func (a *App) HardeningImport(replace bool) (hardening.ImportResult, error) {
	store, err := a.hardening()
	if err != nil {
		return hardening.ImportResult{}, err
	}
	if a.ctx == nil {
		return hardening.ImportResult{}, fmt.Errorf("application context is not ready")
	}
	source, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Import hardening rules",
		Filters: []runtime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil || source == "" {
		return hardening.ImportResult{}, err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return hardening.ImportResult{}, fmt.Errorf("failed to read %s: %w", source, err)
	}
	res, err := store.ImportJSON(data, replace)
	if err != nil {
		return hardening.ImportResult{}, err
	}
	res.Path = source
	a.harnessAutoSync()
	return res, nil
}

func (a *App) selectFolder(title string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context is not ready")
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}

// --- Layered memory (repo / project / global) ---

// MemoryLayerRef addresses one memory layer. Path locates the repository (repo
// layer) and ProjectID the project (project layer); global needs neither.
type MemoryLayerRef struct {
	Level     string `json:"level"` // repo|project|global
	Path      string `json:"path"`
	ProjectID string `json:"projectId"`
}

// MemoryChainInfo is the resolved context of a path with its layer names.
type MemoryChainInfo struct {
	contextchain.Chain
	Levels []string `json:"levels"`
}

func (a *App) memoryChain(path string) contextchain.Chain {
	return contextchain.Resolve(path, a.hardeningStoreOrNil())
}

func (a *App) hardeningStoreOrNil() *hardening.Store {
	h, _ := a.hardening()
	return h
}

// MemoryContextChain resolves the repository, project and global layers of path.
func (a *App) MemoryContextChain(path string) (MemoryChainInfo, error) {
	if a.memoryMgr == nil {
		return MemoryChainInfo{}, fmt.Errorf("project memory is not available")
	}
	chain := a.memoryChain(path)
	info := MemoryChainInfo{Chain: chain, Levels: []string{}}
	for _, l := range chain.Levels() {
		info.Levels = append(info.Levels, string(l))
	}
	return info, nil
}

// chainForRef builds the chain a layer reference belongs to. A project ref
// yields a chain holding only that project (plus global).
func (a *App) chainForRef(ref MemoryLayerRef) (contextchain.Chain, error) {
	switch contextchain.Level(ref.Level) {
	case contextchain.LevelRepo:
		chain := a.memoryChain(ref.Path)
		if chain.Repo == nil {
			return chain, fmt.Errorf("no repository found for %q", ref.Path)
		}
		return chain, nil
	case contextchain.LevelProject:
		h, err := a.hardening()
		if err != nil {
			return contextchain.Chain{}, err
		}
		ws, err := h.GetWorkspace(ref.ProjectID)
		if err != nil {
			return contextchain.Chain{}, err
		}
		return contextchain.Chain{Path: ref.ProjectID, Project: &ws}, nil
	case contextchain.LevelGlobal:
		return contextchain.Chain{}, nil
	}
	return contextchain.Chain{}, fmt.Errorf("unknown memory layer %q (valid: repo, project, global)", ref.Level)
}

func (a *App) layerStore(ref MemoryLayerRef) (*memory.Store, error) {
	if a.memoryMgr == nil {
		return nil, fmt.Errorf("project memory is not available")
	}
	chain, err := a.chainForRef(ref)
	if err != nil {
		return nil, err
	}
	layers, err := memlayers.Open(a.memoryMgr, chain)
	if err != nil {
		return nil, err
	}
	for _, l := range layers {
		if string(l.Level) == ref.Level {
			return l.Store, nil
		}
	}
	return nil, fmt.Errorf("memory layer %q is not available", ref.Level)
}

func (a *App) MemoryLayerList(ref MemoryLayerRef, filter memory.ListInput) ([]memory.Observation, error) {
	st, err := a.layerStore(ref)
	if err != nil {
		return nil, err
	}
	return st.List(filter)
}

func (a *App) MemoryLayerGet(ref MemoryLayerRef, id int64) (memory.ObservationDetail, error) {
	st, err := a.layerStore(ref)
	if err != nil {
		return memory.ObservationDetail{}, err
	}
	return st.Get(id)
}

// MemoryLayerSave stores an active observation in any layer: operator saves
// are never proposals, even on the global layer.
func (a *App) MemoryLayerSave(ref MemoryLayerRef, input memory.SaveInput) (memory.SaveResult, error) {
	st, err := a.layerStore(ref)
	if err != nil {
		return memory.SaveResult{}, err
	}
	input.Proposed = false
	return st.Save(input)
}

func (a *App) MemoryLayerUpdate(ref MemoryLayerRef, id int64, input memory.UpdateInput) (memory.Observation, error) {
	st, err := a.layerStore(ref)
	if err != nil {
		return memory.Observation{}, err
	}
	return st.Update(id, input)
}

func (a *App) MemoryLayerDelete(ref MemoryLayerRef, id int64, hard bool) error {
	st, err := a.layerStore(ref)
	if err != nil {
		return err
	}
	return st.Delete(id, hard)
}

func (a *App) MemoryLayerRestore(ref MemoryLayerRef, id int64) error {
	st, err := a.layerStore(ref)
	if err != nil {
		return err
	}
	return st.Restore(id)
}

func (a *App) MemoryLayerSetPinned(ref MemoryLayerRef, id int64, pinned bool) error {
	st, err := a.layerStore(ref)
	if err != nil {
		return err
	}
	return st.SetPinned(id, pinned)
}

func (a *App) MemoryLayerStats(ref MemoryLayerRef) (memory.Stats, error) {
	st, err := a.layerStore(ref)
	if err != nil {
		return memory.Stats{}, err
	}
	return st.Stats()
}

// MemoryListInherited lists what an agent working in path inherits: repo,
// project and global observations, closest first, minus shadowed topics.
func (a *App) MemoryListInherited(path string, filter memory.ListInput) ([]memlayers.Item, error) {
	if a.memoryMgr == nil {
		return nil, fmt.Errorf("project memory is not available")
	}
	layers, err := memlayers.Open(a.memoryMgr, a.memoryChain(path))
	if err != nil {
		return nil, err
	}
	return memlayers.List(layers, filter)
}

func (a *App) globalStore() (*memory.Store, error) {
	return a.layerStore(MemoryLayerRef{Level: string(contextchain.LevelGlobal)})
}

// MemoryProposals lists the global observations agents proposed.
func (a *App) MemoryProposals() ([]memory.Observation, error) {
	st, err := a.globalStore()
	if err != nil {
		return nil, err
	}
	return st.List(memory.ListInput{Status: "proposed", Limit: 500})
}

func (a *App) MemoryApproveProposal(id int64) (memory.Observation, error) {
	st, err := a.globalStore()
	if err != nil {
		return memory.Observation{}, err
	}
	return st.Approve(id)
}

func (a *App) MemoryRejectProposal(id int64) error {
	st, err := a.globalStore()
	if err != nil {
		return err
	}
	return st.Reject(id)
}

// MemoryPromote copies an observation one layer up (repo to its project,
// project to global) as active knowledge and soft-deletes the source.
func (a *App) MemoryPromote(ref MemoryLayerRef, id int64) (memory.Observation, error) {
	if a.memoryMgr == nil {
		return memory.Observation{}, fmt.Errorf("project memory is not available")
	}
	chain, err := a.chainForRef(ref)
	if err != nil {
		return memory.Observation{}, err
	}
	layers, err := memlayers.Open(a.memoryMgr, chain)
	if err != nil {
		return memory.Observation{}, err
	}
	o, _, err := memlayers.Promote(layers, contextchain.Level(ref.Level), id)
	return o, err
}
