package sshbridge

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/pkg/sftp"

	"oramcp/backend/models"
)

// Errors surfaced by file operations.
var (
	ErrFileTooLarge = errors.New("file exceeds the allowed transfer size")
	ErrFileExists   = errors.New("destination already exists (overwrite is not enabled)")
)

// RemoteFile describes one remote directory entry.
type RemoteFile struct {
	Name       string    `json:"name"`
	Path       string    `json:"path"`
	Mode       string    `json:"mode"`
	LinkTarget string    `json:"linkTarget,omitempty"`
	Size       int64     `json:"size"`
	IsDir      bool      `json:"isDir"`
	IsLink     bool      `json:"isLink"`
	ModTime    time.Time `json:"modTime"`
}

// DirListing is the result of ListDir.
type DirListing struct {
	Path      string       `json:"path"`
	Entries   []RemoteFile `json:"entries"`
	Truncated bool         `json:"truncated,omitempty"`
}

const (
	defaultListMax  = 1000
	maxSymlinkHops  = 40
	remoteTempLabel = ".dbridge-"
)

// withSFTP runs fn with an SFTP client opened on a pooled, host-key-pinned connection.
// It holds one pooled session slot, applies the profile rate limit and reconnects once
// when the transport is stale. Closing the context aborts in-flight operations.
func (m *Manager) withSFTP(ctx context.Context, p models.SSHProfile, c Credentials, transfer bool, fn func(ctx context.Context, sc *sftp.Client) error) error {
	policy := NormalizePolicy(p.Policy)
	if !m.allow(p.ID, policy.MaxCommandsPerMinute) {
		return ErrRateLimited
	}
	timeout := time.Duration(policy.TimeoutSeconds) * time.Second
	if transfer {
		timeout = time.Duration(policy.TransferTimeoutSeconds) * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var pooled *pooledClient
	var sc *sftp.Client
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		pooled, err = m.get(ctx, p, c)
		if err != nil {
			return err
		}
		select {
		case pooled.sessions <- struct{}{}:
		case <-ctx.Done():
			return fmt.Errorf("waiting for a free SSH session: %w", ctx.Err())
		}
		sc, err = sftp.NewClient(pooled.client)
		if err == nil {
			break
		}
		<-pooled.sessions
		m.drop(p.ID, pooled) // stale transport: reconnect once
	}
	if err != nil {
		return fmt.Errorf("could not open SFTP subsystem: %w", err)
	}
	defer func() { <-pooled.sessions }()
	defer sc.Close()
	pooled.lastUsed.Store(time.Now().UnixNano())
	stop := context.AfterFunc(ctx, func() { _ = sc.Close() })
	defer stop()

	err = fn(ctx, sc)
	pooled.lastUsed.Store(time.Now().UnixNano())
	if err != nil && ctx.Err() != nil {
		return fmt.Errorf("file operation aborted: %w", ctx.Err())
	}
	return err
}

// canonical returns an absolute, clean remote path with every symlink resolved.
// Missing trailing components are appended lexically. With followLast false the
// final component is kept as is (used to delete or rename a link itself).
func canonical(sc *sftp.Client, p string, followLast bool) (string, error) {
	if strings.TrimSpace(p) == "" || strings.ContainsAny(p, "\x00\r\n") {
		return "", errors.New("invalid remote path")
	}
	if !strings.HasPrefix(p, "/") {
		wd, err := sc.Getwd()
		if err != nil {
			return "", fmt.Errorf("could not resolve remote home: %w", err)
		}
		p = path.Join(wd, p)
	}
	p = path.Clean(p)
	// RealPath may follow a symlink in the last component; only use it when the
	// caller wants the target (deleting or renaming must act on the link itself).
	if followLast {
		if real, err := sc.RealPath(p); err == nil && strings.HasPrefix(real, "/") {
			p = path.Clean(real)
		}
	}
	pending := splitPath(p)
	cur := "/"
	hops := 0
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		next := path.Join(cur, name)
		if len(pending) == 0 && !followLast {
			return next, nil
		}
		info, err := sc.Lstat(next)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				// Nothing below a missing component can be a link.
				return path.Join(append([]string{next}, pending...)...), nil
			}
			return "", err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			cur = next
			continue
		}
		hops++
		if hops > maxSymlinkHops {
			return "", errors.New("too many levels of symbolic links")
		}
		target, err := sc.ReadLink(next)
		if err != nil {
			return "", err
		}
		if !strings.HasPrefix(target, "/") {
			target = path.Join(cur, target)
		}
		pending = append(splitPath(path.Clean(target)), pending...)
		cur = "/"
	}
	return cur, nil
}

func splitPath(p string) []string {
	var parts []string
	for _, s := range strings.Split(p, "/") {
		if s != "" && s != "." {
			parts = append(parts, s)
		}
	}
	return parts
}

func guardPath(guard FileGuard, op FileOp, p string) error {
	if guard == nil {
		return nil
	}
	return guard(op, p)
}

// resolve canonicalizes p and authorizes op on it.
func resolve(sc *sftp.Client, guard FileGuard, op FileOp, p string, followLast bool) (string, error) {
	c, err := canonical(sc, p, followLast)
	if err != nil {
		return "", err
	}
	if err := guardPath(guard, op, c); err != nil {
		return "", err
	}
	return c, nil
}

func toRemoteFile(dir string, info os.FileInfo) RemoteFile {
	name := info.Name()
	full := path.Join(dir, name)
	return RemoteFile{
		Name: name, Path: full, Mode: info.Mode().String(), Size: info.Size(),
		IsDir: info.IsDir(), IsLink: info.Mode()&os.ModeSymlink != 0, ModTime: info.ModTime(),
	}
}

func statFile(sc *sftp.Client, p string) (RemoteFile, error) {
	info, err := sc.Lstat(p)
	if err != nil {
		return RemoteFile{}, err
	}
	rf := toRemoteFile(path.Dir(p), info)
	rf.Name, rf.Path = path.Base(p), p
	if p == "/" {
		rf.Name = "/"
	}
	return rf, nil
}

func maxTransfer(p models.SSHProfile, maxBytes int64) int64 {
	if maxBytes > 0 {
		return maxBytes
	}
	return int64(NormalizePolicy(p.Policy).MaxTransferMB) * 1024 * 1024
}

// ListDir lists a directory: directories first, then by name, at most max entries.
func (m *Manager) ListDir(ctx context.Context, p models.SSHProfile, c Credentials, dir string, max int, guard FileGuard) (DirListing, error) {
	if max <= 0 {
		max = defaultListMax
	}
	var out DirListing
	err := m.withSFTP(ctx, p, c, false, func(_ context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpList, dir, true)
		if err != nil {
			return err
		}
		infos, err := sc.ReadDir(abs)
		if err != nil {
			return err
		}
		entries := make([]RemoteFile, 0, len(infos))
		for _, info := range infos {
			entries = append(entries, toRemoteFile(abs, info))
		}
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].IsDir != entries[j].IsDir {
				return entries[i].IsDir
			}
			return entries[i].Name < entries[j].Name
		})
		out = DirListing{Path: abs, Entries: entries}
		if len(entries) > max {
			out.Entries, out.Truncated = entries[:max], true
		}
		for i := range out.Entries {
			if out.Entries[i].IsLink {
				if target, err := sc.ReadLink(out.Entries[i].Path); err == nil {
					out.Entries[i].LinkTarget = target
				}
			}
		}
		return nil
	})
	return out, err
}

// Stat describes one path (symlinks are resolved first).
func (m *Manager) Stat(ctx context.Context, p models.SSHProfile, c Credentials, remote string, guard FileGuard) (RemoteFile, error) {
	var out RemoteFile
	err := m.withSFTP(ctx, p, c, false, func(_ context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpStat, remote, true)
		if err != nil {
			return err
		}
		out, err = statFile(sc, abs)
		return err
	})
	return out, err
}

// ReadFile reads up to maxBytes (default: the profile transfer cap) and reports truncation.
func (m *Manager) ReadFile(ctx context.Context, p models.SSHProfile, c Credentials, remote string, maxBytes int64, guard FileGuard) ([]byte, bool, error) {
	maxBytes = maxTransfer(p, maxBytes)
	var data []byte
	var truncated bool
	err := m.withSFTP(ctx, p, c, false, func(_ context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpRead, remote, true)
		if err != nil {
			return err
		}
		f, err := sc.Open(abs)
		if err != nil {
			return err
		}
		defer f.Close()
		data, err = io.ReadAll(io.LimitReader(f, maxBytes+1))
		if err != nil {
			return err
		}
		if int64(len(data)) > maxBytes {
			data, truncated = data[:maxBytes], true
		}
		return nil
	})
	return data, truncated, err
}

func randomSuffix() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// putRemote writes r to a temp sibling of target and renames it into place.
func putRemote(ctx context.Context, sc *sftp.Client, target string, r io.Reader, maxBytes int64, overwrite bool) error {
	var mode os.FileMode = 0o644
	if info, err := sc.Lstat(target); err == nil {
		if !overwrite {
			return ErrFileExists
		}
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", target)
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp := path.Join(path.Dir(target), remoteTempLabel+path.Base(target)+"."+randomSuffix()+".tmp")
	f, err := sc.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		return err
	}
	cleanup := func() { _ = f.Close(); _ = sc.Remove(tmp) }
	n, err := io.Copy(f, &ctxReader{ctx: ctx, r: io.LimitReader(r, maxBytes+1)})
	if err != nil {
		cleanup()
		return err
	}
	if n > maxBytes {
		cleanup()
		return ErrFileTooLarge
	}
	_ = f.Chmod(mode)
	if err := f.Close(); err != nil {
		_ = sc.Remove(tmp)
		return err
	}
	if overwrite {
		if err := sc.PosixRename(tmp, target); err != nil {
			_ = sc.Remove(target)
			err = sc.Rename(tmp, target)
			if err != nil {
				_ = sc.Remove(tmp)
				return err
			}
		}
		return nil
	}
	// Plain rename refuses an existing destination, closing the check/rename race.
	if err := sc.Rename(tmp, target); err != nil {
		_ = sc.Remove(tmp)
		if _, serr := sc.Lstat(target); serr == nil {
			return ErrFileExists
		}
		return err
	}
	return nil
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *ctxReader) Read(b []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(b)
}

// WriteFile writes data atomically (temp file + rename).
func (m *Manager) WriteFile(ctx context.Context, p models.SSHProfile, c Credentials, remote string, data []byte, overwrite bool, guard FileGuard) (RemoteFile, error) {
	var out RemoteFile
	err := m.withSFTP(ctx, p, c, false, func(ctx context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpWrite, remote, true)
		if err != nil {
			return err
		}
		if err := putRemote(ctx, sc, abs, bytes.NewReader(data), int64(len(data)), overwrite); err != nil {
			return err
		}
		out, err = statFile(sc, abs)
		return err
	})
	return out, err
}

// Mkdir creates a directory, with missing parents when requested.
func (m *Manager) Mkdir(ctx context.Context, p models.SSHProfile, c Credentials, remote string, parents bool, guard FileGuard) (RemoteFile, error) {
	var out RemoteFile
	err := m.withSFTP(ctx, p, c, false, func(_ context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpMkdir, remote, true)
		if err != nil {
			return err
		}
		if parents {
			err = sc.MkdirAll(abs)
		} else {
			err = sc.Mkdir(abs)
		}
		if err != nil {
			return err
		}
		out, err = statFile(sc, abs)
		return err
	})
	return out, err
}

// Rename moves a path; links are renamed, not followed.
func (m *Manager) Rename(ctx context.Context, p models.SSHProfile, c Credentials, from, to string, overwrite bool, guard FileGuard) (RemoteFile, error) {
	var out RemoteFile
	err := m.withSFTP(ctx, p, c, false, func(_ context.Context, sc *sftp.Client) error {
		src, err := resolve(sc, guard, OpRename, from, false)
		if err != nil {
			return err
		}
		dst, err := resolve(sc, guard, OpRename, to, false)
		if err != nil {
			return err
		}
		if _, err := sc.Lstat(src); err != nil {
			return err
		}
		if _, err := sc.Lstat(dst); err == nil {
			if !overwrite {
				return ErrFileExists
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if overwrite {
			if err := sc.PosixRename(src, dst); err != nil {
				if _, serr := sc.Lstat(dst); serr == nil {
					if rerr := sc.Remove(dst); rerr != nil {
						return rerr
					}
				}
				if err := sc.Rename(src, dst); err != nil {
					return err
				}
			}
		} else if err := sc.Rename(src, dst); err != nil {
			return err
		}
		out, err = statFile(sc, dst)
		return err
	})
	return out, err
}

// Remove deletes a file or empty directory; recursive removes a tree without following links.
func (m *Manager) Remove(ctx context.Context, p models.SSHProfile, c Credentials, remote string, recursive bool, guard FileGuard) error {
	return m.withSFTP(ctx, p, c, false, func(ctx context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpDelete, remote, false)
		if err != nil {
			return err
		}
		if abs == "/" {
			return errors.New("refusing to delete the remote root")
		}
		if !recursive {
			return sc.Remove(abs)
		}
		return removeTree(ctx, sc, guard, abs)
	})
}

func removeTree(ctx context.Context, sc *sftp.Client, guard FileGuard, p string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	info, err := sc.Lstat(p)
	if err != nil {
		return err
	}
	if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		children, err := sc.ReadDir(p)
		if err != nil {
			return err
		}
		for _, child := range children {
			cp := path.Join(p, child.Name())
			if err := guardPath(guard, OpDelete, cp); err != nil {
				return err
			}
			if err := removeTree(ctx, sc, guard, cp); err != nil {
				return err
			}
		}
		return sc.RemoveDirectory(p)
	}
	return sc.Remove(p)
}

// Download copies a remote file to localPath through a temp file (mode 0600).
func (m *Manager) Download(ctx context.Context, p models.SSHProfile, c Credentials, remote, localPath string, maxBytes int64, overwrite bool, guard FileGuard) (int64, error) {
	maxBytes = maxTransfer(p, maxBytes)
	if _, err := os.Lstat(localPath); err == nil && !overwrite {
		return 0, ErrFileExists
	}
	var written int64
	err := m.withSFTP(ctx, p, c, true, func(ctx context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpDownload, remote, true)
		if err != nil {
			return err
		}
		info, err := sc.Stat(abs)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", abs)
		}
		if info.Size() > maxBytes {
			return ErrFileTooLarge
		}
		src, err := sc.Open(abs)
		if err != nil {
			return err
		}
		defer src.Close()
		tmp, err := os.CreateTemp(filepath.Dir(localPath), ".dbridge-download-*.tmp")
		if err != nil {
			return err
		}
		tmpName := tmp.Name()
		fail := func(err error) error {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
			return err
		}
		n, err := io.Copy(tmp, &ctxReader{ctx: ctx, r: io.LimitReader(src, maxBytes+1)})
		if err != nil {
			return fail(err)
		}
		if n > maxBytes {
			return fail(ErrFileTooLarge)
		}
		if err := tmp.Chmod(0o600); err != nil {
			return fail(err)
		}
		if err := tmp.Close(); err != nil {
			_ = os.Remove(tmpName)
			return err
		}
		if !overwrite {
			if _, err := os.Lstat(localPath); err == nil {
				_ = os.Remove(tmpName)
				return ErrFileExists
			}
		}
		if err := os.Rename(tmpName, localPath); err != nil {
			_ = os.Remove(tmpName)
			return err
		}
		written = n
		return nil
	})
	return written, err
}

// Upload copies a local file to the remote host through a temp name.
func (m *Manager) Upload(ctx context.Context, p models.SSHProfile, c Credentials, localPath, remote string, maxBytes int64, overwrite bool, guard FileGuard) (RemoteFile, error) {
	maxBytes = maxTransfer(p, maxBytes)
	f, err := os.Open(localPath)
	if err != nil {
		return RemoteFile{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return RemoteFile{}, err
	}
	if !info.Mode().IsRegular() {
		return RemoteFile{}, fmt.Errorf("%s is not a regular file", localPath)
	}
	if info.Size() > maxBytes {
		return RemoteFile{}, ErrFileTooLarge
	}
	var out RemoteFile
	err = m.withSFTP(ctx, p, c, true, func(ctx context.Context, sc *sftp.Client) error {
		abs, err := resolve(sc, guard, OpUpload, remote, true)
		if err != nil {
			return err
		}
		if err := putRemote(ctx, sc, abs, f, maxBytes, overwrite); err != nil {
			return err
		}
		out, err = statFile(sc, abs)
		return err
	})
	return out, err
}
