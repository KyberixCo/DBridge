package repocheck

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"oramcp/backend/hardening"
)

type approvalStore interface {
	GetSetting(string) (string, bool, error)
	PutSetting(string, string) error
	DeleteSetting(string) error
}

type approval struct {
	Version, Executable, Digest string
}

func (r Repository) approvalKey(ctx context.Context, id string, create bool) (string, error) {
	dir, err := r.run(ctx, nil, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	gitDir, err := filepath.EvalSymlinks(strings.TrimSuffix(strings.TrimSuffix(string(dir), "\n"), "\r"))
	if err != nil {
		return "", err
	}
	dirRoot, err := os.OpenRoot(gitDir)
	if err != nil {
		return "", err
	}
	defer dirRoot.Close()
	const marker = "dbridge-check-id"
	identity, _, err := readLocalFile(dirRoot, marker, 48)
	if os.IsNotExist(err) && create {
		var random [24]byte
		if _, err := rand.Read(random[:]); err != nil {
			return "", err
		}
		if err := createLocalFile(dirRoot, marker, []byte(hex.EncodeToString(random[:])), 0600); err != nil && !os.IsExist(err) {
			return "", err
		}
		identity, _, err = readLocalFile(dirRoot, marker, 48)
	}
	if err != nil {
		return "", err
	}
	if _, err := hex.DecodeString(string(identity)); err != nil || len(identity) != 48 {
		return "", errors.New("invalid local repository approval identity")
	}
	return fmt.Sprintf("check:approval:%x", sha256.Sum256([]byte(r.Root+"\x00"+gitDir+"\x00"+string(identity)+"\x00"+id))), nil
}

func version(rule hardening.Rule) string {
	b, _ := json.Marshal(rule)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func executableDigest(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("command executable is not a regular file")
	}
	h := sha256.New()
	const limit = 256 << 20
	n, err := io.Copy(h, io.LimitReader(f, limit+1))
	if err != nil {
		return "", err
	}
	if n > limit {
		return "", errors.New("command executable exceeds 256 MiB")
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// ApproveCommand must only be called after explicit local confirmation. The
// setting is not part of import/export or repository configuration.
func (r Repository) ApproveCommand(ctx context.Context, store approvalStore, rule hardening.Rule) error {
	if rule.Check == nil || rule.Check.Kind != hardening.CheckCommand {
		return errors.New("rule does not define a command check")
	}
	key, err := r.approvalKey(ctx, rule.ID, true)
	if err != nil {
		return err
	}
	name, err := exec.LookPath(rule.Check.Argv[0])
	if err != nil {
		return err
	}
	if !filepath.IsAbs(name) {
		return errors.New("command executable must resolve to an absolute path")
	}
	name, err = filepath.EvalSymlinks(name)
	if err != nil {
		return err
	}
	digest, err := executableDigest(name)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(approval{version(rule), name, digest})
	if err != nil {
		return err
	}
	return store.PutSetting(key, string(raw))
}

func (r Repository) RevokeCommand(ctx context.Context, store approvalStore, id string) error {
	key, err := r.approvalKey(ctx, id, false)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return store.DeleteSetting(key)
}

func (r Repository) command(ctx context.Context, store approvalStore, rule hardening.Rule, staged bool) (bool, error) {
	unauthorized := fmt.Errorf("command check %q is not authorized; use --approve-command %q", rule.Title, rule.ID)
	key, err := r.approvalKey(ctx, rule.ID, false)
	if os.IsNotExist(err) {
		return false, unauthorized
	}
	if err != nil {
		return false, err
	}
	raw, ok, err := store.GetSetting(key)
	if err != nil {
		return false, err
	}
	var a approval
	if !ok || json.Unmarshal([]byte(raw), &a) != nil || a.Version != version(rule) || !filepath.IsAbs(a.Executable) {
		return false, unauthorized
	}
	if digest, err := executableDigest(a.Executable); err != nil || digest != a.Digest {
		return false, unauthorized
	}
	scratch, err := os.MkdirTemp("", "dbridge-command-*")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(scratch)
	home := filepath.Join(scratch, "home")
	if err := os.Mkdir(home, 0700); err != nil {
		return false, err
	}
	dir := r.Root
	if staged {
		dir = filepath.Join(scratch, "index-tree")
		if err := os.Mkdir(dir, 0700); err != nil {
			return false, err
		}
		if err := r.materializeIndex(ctx, dir); err != nil {
			return false, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.Executable, rule.Check.Argv[1:]...)
	cmd.Dir = dir
	// Do not inherit credential variables or PATH entries relative to the
	// repository. This limits implicit inputs, but is not an OS sandbox.
	var paths []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(dir) {
			paths = append(paths, dir)
		}
	}
	cmd.Env = []string{
		"HOME=" + home, "USERPROFILE=" + home, "TMPDIR=" + scratch,
		"TEMP=" + scratch, "TMP=" + scratch, "PATH=" + strings.Join(paths, string(os.PathListSeparator)),
	}
	for _, key := range []string{"SystemRoot", "WINDIR", "PATHEXT"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	if ctx.Err() != nil {
		return false, fmt.Errorf("command check %q: %w", rule.Title, ctx.Err())
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() >= 0 {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("command check %q: %w", rule.Title, err)
	}
	return false, nil
}
