package repocheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const hookName = "pre-commit"
const hookHead = "#!/bin/sh\n# dbridge:harness:pre-commit sha256="
const hookLimit = 16 << 10

type HookStatus struct {
	Repository string `json:"repository"`
	State      string `json:"state"`
	Message    string `json:"message,omitempty"`
}

func (r Repository) hookDirectory(ctx context.Context, create bool) (*os.Root, error) {
	if _, err := r.run(ctx, nil, "config", "--get", "core.hooksPath"); err == nil {
		return nil, errors.New("custom core.hooksPath; add the check to your hook manually")
	} else {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			return nil, err
		}
	}
	if create {
		if err := r.exclusiveHookDirectory(ctx); err != nil {
			return nil, err
		}
	}
	out, err := r.run(ctx, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	dir, err := filepath.EvalSymlinks(strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r"))
	if err != nil {
		return nil, err
	}
	active, err := r.run(ctx, nil, "rev-parse", "--path-format=absolute", "--git-path", "hooks/pre-commit")
	if err != nil {
		return nil, err
	}
	activePath := filepath.Clean(strings.TrimSuffix(strings.TrimSuffix(string(active), "\n"), "\r"))
	expected := filepath.Join(dir, "hooks", hookName)
	// Canonicalize the metadata parent while keeping the hooks directory
	// itself unresolved so it can be checked without following a symlink.
	parent, err := filepath.EvalSymlinks(filepath.Dir(filepath.Dir(activePath)))
	if err != nil || filepath.Join(parent, filepath.Base(filepath.Dir(activePath)), filepath.Base(activePath)) != expected {
		return nil, errors.New("custom Git hooks location; add the check to your hook manually")
	}
	metadata, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer metadata.Close()
	info, err := metadata.Lstat("hooks")
	if os.IsNotExist(err) && create {
		if err := metadata.Mkdir("hooks", 0755); err != nil && !os.IsExist(err) {
			return nil, err
		}
		info, err = metadata.Lstat("hooks")
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("Git hooks path is not a regular directory")
	}
	hooks, err := metadata.OpenRoot("hooks")
	if err != nil {
		return nil, err
	}
	opened, err := hooks.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		hooks.Close()
		return nil, errors.New("Git hooks directory changed during access")
	}
	return hooks, nil
}

func (r Repository) exclusiveHookDirectory(ctx context.Context) error {
	out, err := r.run(ctx, nil, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return err
	}
	var count int
	for field := range strings.SplitSeq(string(out), "\x00") {
		if strings.HasPrefix(field, "worktree ") {
			count++
		}
	}
	if count != 1 {
		return errors.New("shared worktree hooks; add the check to your hook manually")
	}
	return nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(filepath.ToSlash(value), "'", "'\"'\"'") + "'"
}

func hookGuard(owner string) string {
	// Git starts a non-bare hook in the worktree root. Even if another
	// worktree is linked later, it must not run this repository's check.
	return "if ! [ " + shellQuote(owner) + " -ef . ]; then exit 0; fi\n"
}

func ownedHook(data []byte, owner string) bool {
	head, body, found := bytes.Cut(data, []byte("\n"))
	if !found || !bytes.HasPrefix(data, []byte("#!/bin/sh\n")) {
		return false
	}
	marker, script, found := bytes.Cut(body, []byte("\n"))
	return found && string(head)+"\n"+string(marker) == fmt.Sprintf("%s%x", hookHead, sha256.Sum256(script)) &&
		bytes.HasPrefix(script, []byte(hookGuard(owner)+"exec "))
}

func (r Repository) PreCommitStatus(ctx context.Context) (HookStatus, error) {
	status := HookStatus{Repository: r.Root, State: "available"}
	ifMissing := func() HookStatus {
		if err := r.exclusiveHookDirectory(ctx); err != nil {
			status.State, status.Message = "blocked", err.Error()
		}
		return status
	}
	dir, err := r.hookDirectory(ctx, false)
	if os.IsNotExist(err) {
		return ifMissing(), nil
	}
	if err != nil {
		status.State, status.Message = "blocked", err.Error()
		return status, nil
	}
	defer dir.Close()
	data, info, err := readLocalFile(dir, hookName, hookLimit)
	if os.IsNotExist(err) {
		return ifMissing(), nil
	}
	if err != nil || !ownedHook(data, r.Root) {
		status.State = "external"
		return status, nil
	}
	status.State = "managed"
	if runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 {
		status.State = "inactive"
		status.Message = "Git will not run a non-executable hook"
	}
	return status, nil
}

// InstallPreCommit creates a standalone hook only. It never edits an existing
// user hook, even when the hook could be extended safely by hand.
func (r Repository) InstallPreCommit(ctx context.Context, executable string) error {
	if !filepath.IsAbs(executable) || strings.ContainsAny(executable, "\x00\r\n") {
		return errors.New("invalid DBridge executable path")
	}
	dir, err := r.hookDirectory(ctx, true)
	if err != nil {
		return err
	}
	defer dir.Close()
	body := []byte(hookGuard(r.Root) + "exec " + shellQuote(executable) + " check --staged\n")
	want := []byte(fmt.Sprintf("%s%x\n%s", hookHead, sha256.Sum256(body), body))
	data, info, err := readLocalFile(dir, hookName, hookLimit)
	if err == nil && bytes.Equal(data, want) && (runtime.GOOS == "windows" || info.Mode().Perm()&0111 != 0) {
		return nil
	}
	if !os.IsNotExist(err) {
		return errors.New("a pre-commit hook already exists; add the check manually or remove the managed hook before reinstalling")
	}
	return createLocalFile(dir, hookName, want, 0755)
}

func (r Repository) RemovePreCommit(ctx context.Context) error {
	dir, err := r.hookDirectory(ctx, false)
	if os.IsNotExist(err) {
		return r.exclusiveHookDirectory(ctx)
	}
	if err != nil {
		return err
	}
	defer dir.Close()
	data, opened, err := readLocalFile(dir, hookName, hookLimit)
	if os.IsNotExist(err) {
		return r.exclusiveHookDirectory(ctx)
	}
	if err != nil || !ownedHook(data, r.Root) {
		return errors.New("pre-commit hook is not an unchanged DBridge hook")
	}
	current, err := dir.Lstat(hookName)
	if err != nil || !os.SameFile(current, opened) || current.Size() != opened.Size() || !current.ModTime().Equal(opened.ModTime()) {
		return errors.New("pre-commit hook changed during removal")
	}
	return dir.Remove(hookName)
}
