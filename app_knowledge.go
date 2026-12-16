package main

import (
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"oramcp/backend/hardening"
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
	return store.SaveWorkspace(ws)
}

func (a *App) HardeningDeleteWorkspace(id string) error {
	store, err := a.hardening()
	if err != nil {
		return err
	}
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
	return store.SaveRule(rule)
}

func (a *App) HardeningDeleteRule(id string) error {
	store, err := a.hardening()
	if err != nil {
		return err
	}
	return store.DeleteRule(id)
}

func (a *App) HardeningSetRuleEnabled(id string, enabled bool) error {
	store, err := a.hardening()
	if err != nil {
		return err
	}
	return store.SetRuleEnabled(id, enabled)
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
	return res, nil
}

func (a *App) selectFolder(title string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context is not ready")
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}
