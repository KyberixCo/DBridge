package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"oramcp/backend/harness"
	"oramcp/backend/repocheck"
)

func (a *App) projectRepositories(projectID string) ([]string, error) {
	s, err := a.hardening()
	if err != nil {
		return nil, err
	}
	project, err := s.GetWorkspace(projectID)
	if err != nil {
		return nil, err
	}
	return harness.RepositoryRoots(project), nil
}

func (a *App) HarnessPreCommitStatuses(projectID string) ([]repocheck.HookStatus, error) {
	paths, err := a.projectRepositories(projectID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	statuses := make([]repocheck.HookStatus, 0, len(paths))
	for _, path := range paths {
		status := repocheck.HookStatus{Repository: path, State: "blocked"}
		repo, err := repocheck.OpenRepository(ctx, path)
		if err == nil {
			status, err = repo.PreCommitStatus(ctx)
			status.Repository = path // Keep the same project path for the action.
		}
		if err != nil {
			status.Message = err.Error()
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

func (a *App) HarnessSetPreCommit(projectID, path string, install bool) error {
	harnessMu.Lock()
	defer harnessMu.Unlock()
	paths, err := a.projectRepositories(projectID)
	if err != nil {
		return err
	}
	if !slices.Contains(paths, path) {
		return errors.New("repository is not part of this project")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	repo, err := repocheck.OpenRepository(ctx, path)
	if err != nil {
		return err
	}
	expected, err := filepath.EvalSymlinks(path)
	if err != nil || repo.Root != expected {
		return errors.New("project path is not the repository root")
	}
	if !install {
		return repo.RemovePreCommit(ctx)
	}
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	return repo.InstallPreCommit(ctx, bin)
}
