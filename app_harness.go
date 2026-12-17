package main

import (
	"fmt"
	"sync"

	"oramcp/backend/harness"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// --- Agent harness (master contract injection) ---

// harnessMu serializes harness writes (UI actions and auto-sync).
var harnessMu sync.Mutex

// HarnessProjectStatus is the harness state of one project.
type HarnessProjectStatus struct {
	Settings harness.Settings     `json:"settings"`
	Files    []harness.FileStatus `json:"files"`
}

func (a *App) harnessProject(projectID string) (harness.Settings, error) {
	store, err := a.hardening()
	if err != nil {
		return harness.Settings{}, err
	}
	return harness.LoadSettings(store, projectID)
}

// HarnessDefaults returns the settings a project starts with.
func (a *App) HarnessDefaults() harness.Settings { return harness.DefaultSettings() }

// HarnessStatus returns the project's harness settings and the state of every managed file.
func (a *App) HarnessStatus(projectID string) (HarnessProjectStatus, error) {
	store, err := a.hardening()
	if err != nil {
		return HarnessProjectStatus{}, err
	}
	ws, err := store.GetWorkspace(projectID)
	if err != nil {
		return HarnessProjectStatus{}, err
	}
	s, err := harness.LoadSettings(store, projectID)
	if err != nil {
		return HarnessProjectStatus{}, err
	}
	files, err := harness.Status(ws, store, s)
	if err != nil {
		return HarnessProjectStatus{}, err
	}
	return HarnessProjectStatus{Settings: s, Files: files}, nil
}

// HarnessSaveSettings stores the project's settings. When the harness is
// installed and auto-sync is on, managed files are rewritten right away.
func (a *App) HarnessSaveSettings(projectID string, s harness.Settings) (HarnessProjectStatus, error) {
	store, err := a.hardening()
	if err != nil {
		return HarnessProjectStatus{}, err
	}
	if _, err := store.GetWorkspace(projectID); err != nil {
		return HarnessProjectStatus{}, err
	}
	harnessMu.Lock()
	prev, _ := harness.LoadSettings(store, projectID)
	s.Enabled = prev.Enabled // installing and uninstalling have their own actions
	err = harness.SaveSettings(store, projectID, s)
	harnessMu.Unlock()
	if err != nil {
		return HarnessProjectStatus{}, err
	}
	if s.Enabled && s.AutoSync {
		if _, err := a.HarnessSync(projectID, false); err != nil {
			return HarnessProjectStatus{}, err
		}
	}
	return a.HarnessStatus(projectID)
}

// HarnessPreview returns what DBridge would write to one managed file.
func (a *App) HarnessPreview(projectID, path string) (string, error) {
	store, err := a.hardening()
	if err != nil {
		return "", err
	}
	ws, err := store.GetWorkspace(projectID)
	if err != nil {
		return "", err
	}
	s, err := harness.LoadSettings(store, projectID)
	if err != nil {
		return "", err
	}
	return harness.Preview(ws, store, s, path)
}

// HarnessInstall marks the harness installed for the project and writes its files.
func (a *App) HarnessInstall(projectID string) ([]harness.FileStatus, error) {
	store, err := a.hardening()
	if err != nil {
		return nil, err
	}
	harnessMu.Lock()
	s, err := harness.LoadSettings(store, projectID)
	if err == nil {
		s.Enabled = true
		err = harness.SaveSettings(store, projectID, s)
	}
	harnessMu.Unlock()
	if err != nil {
		return nil, err
	}
	return a.HarnessSync(projectID, false)
}

// HarnessSync rewrites missing and outdated files; force also overwrites hand-edited blocks.
func (a *App) HarnessSync(projectID string, force bool) ([]harness.FileStatus, error) {
	store, err := a.hardening()
	if err != nil {
		return nil, err
	}
	harnessMu.Lock()
	defer harnessMu.Unlock()
	ws, err := store.GetWorkspace(projectID)
	if err != nil {
		return nil, err
	}
	s, err := harness.LoadSettings(store, projectID)
	if err != nil {
		return nil, err
	}
	if !s.Enabled {
		return nil, fmt.Errorf("the agent harness is not installed for project %q", ws.Name)
	}
	return harness.Sync(ws, store, s, force)
}

// HarnessUninstall removes DBridge content from the project's files and marks it uninstalled.
func (a *App) HarnessUninstall(projectID string, force bool) ([]harness.FileStatus, error) {
	store, err := a.hardening()
	if err != nil {
		return nil, err
	}
	harnessMu.Lock()
	defer harnessMu.Unlock()
	ws, err := store.GetWorkspace(projectID)
	if err != nil {
		return nil, err
	}
	s, err := harness.LoadSettings(store, projectID)
	if err != nil {
		return nil, err
	}
	res, err := harness.Uninstall(ws, store, s, force)
	if err != nil {
		return res, err
	}
	s.Enabled = false
	return res, harness.SaveSettings(store, projectID, s)
}

// harnessAutoSync re-syncs, in the background, every installed project with
// auto-sync on (rules and projects changed). Hand-edited blocks are kept.
func (a *App) harnessAutoSync() {
	store, err := a.hardening()
	if err != nil {
		return
	}
	go func() {
		wss, err := store.ListWorkspaces()
		if err != nil {
			return
		}
		synced := 0
		for _, listed := range wss {
			// Reload under the lock: an uninstall or edit may have happened since listing.
			harnessMu.Lock()
			ws, err := store.GetWorkspace(listed.ID)
			var s harness.Settings
			if err == nil {
				s, err = harness.LoadSettings(store, ws.ID)
			}
			if err == nil && s.Enabled && s.AutoSync {
				if _, err = harness.Sync(ws, store, s, false); err == nil {
					synced++
				}
			}
			harnessMu.Unlock()
		}
		if synced > 0 && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "harness:synced", synced)
		}
	}()
}

// harnessForget uninstalls (keeping hand edits) and forgets the settings of a
// project that is about to be deleted.
func (a *App) harnessForget(projectID string) {
	store, err := a.hardening()
	if err != nil {
		return
	}
	harnessMu.Lock()
	defer harnessMu.Unlock()
	if s, err := harness.LoadSettings(store, projectID); err == nil && s.Enabled {
		if ws, err := store.GetWorkspace(projectID); err == nil {
			_, _ = harness.Uninstall(ws, store, s, false)
		}
	}
	_ = harness.DeleteSettings(store, projectID)
}
