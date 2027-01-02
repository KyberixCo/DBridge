package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"oramcp/backend/coderepo"
)

// Code explorer bindings. The operator picks the repository with the native
// dialog: no binding accepts an absolute path. Queries name the selection they
// were made for, and errors are stable codes the UI translates, so that no
// absolute path reaches it.

// CodeRepositorySelection is the approved repository. A zero ID means none.
type CodeRepositorySelection struct {
	ID   uint64 `json:"id"`
	Root string `json:"root"`
}

// CodeSelection reports the current repository.
func (a *App) CodeSelection() CodeRepositorySelection {
	id, root, _ := a.code.Current()
	return CodeRepositorySelection{ID: id, Root: root}
}

// CodeSelectRepository asks the operator for a Git repository. Closing the
// dialog, or choosing an unusable folder, keeps the current one.
func (a *App) CodeSelectRepository() (CodeRepositorySelection, error) {
	return a.selectCodeRepository(func() (string, error) {
		if a.ctx == nil {
			return "", fmt.Errorf("application context is not ready")
		}
		return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select Git repository"})
	})
}

func (a *App) selectCodeRepository(pick func() (string, error)) (CodeRepositorySelection, error) {
	path, err := pick()
	if err != nil {
		return a.CodeSelection(), errors.New("failed")
	}
	if path != "" {
		_, err := a.code.Select(context.Background(), path)
		if err != nil && !errors.Is(err, coderepo.ErrRepositoryChanged) {
			code := "not_repository"
			if strings.Contains(err.Error(), "home or filesystem root") {
				code = "root_forbidden"
			}
			return a.CodeSelection(), errors.New(code)
		}
	}
	return a.CodeSelection(), nil
}

// codeError replaces an error with its code.
func codeError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, coderepo.ErrRepositoryChanged):
		return errors.New("repository_changed")
	case errors.Is(err, coderepo.ErrDeclarationChanged):
		return errors.New("declaration_changed")
	case errors.Is(err, context.Canceled):
		return errors.New("canceled")
	case strings.HasPrefix(err.Error(), "could not index"):
		return errors.New("index_failed")
	case strings.HasPrefix(err.Error(), "path must be relative"), strings.HasPrefix(err.Error(), "query exceeds"):
		return errors.New("invalid_request")
	}
	return errors.New("failed")
}

// CodeStatus refreshes and describes the selected repository.
func (a *App) CodeStatus(id uint64) (coderepo.Status, error) {
	out, err := a.code.Status(context.Background(), id)
	return out, codeError(err)
}

// CodeFiles lists one repository-relative folder.
func (a *App) CodeFiles(id uint64, folder string) (coderepo.Listing, error) {
	out, err := a.code.Files(context.Background(), id, folder)
	return out, codeError(err)
}

// CodeOutline lists the declarations of one indexed file.
func (a *App) CodeOutline(id uint64, file string) (coderepo.Results, error) {
	out, err := a.code.Outline(context.Background(), id, file)
	return out, codeError(err)
}

// CodeSearch finds declarations by symbol name or word.
func (a *App) CodeSearch(id uint64, query string) (coderepo.Results, error) {
	out, err := a.code.Search(context.Background(), id, query)
	return out, codeError(err)
}

// CodeDeclaration describes one declaration and its relations.
func (a *App) CodeDeclaration(id uint64, selected coderepo.Declaration) (coderepo.Detail, error) {
	out, err := a.code.Declaration(context.Background(), id, selected)
	return out, codeError(err)
}

// CodeCancel stops running code queries and keeps the repository.
func (a *App) CodeCancel() { a.code.Cancel() }
