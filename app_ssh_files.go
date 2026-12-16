package main

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"oramcp/backend/models"
	"oramcp/backend/sshbridge"
)

// Operator file manager bindings. The desktop operator is trusted, so these
// calls are not subject to the per-host file policy that guards MCP agents,
// but they still require a saved profile with a pinned host key and are audited.

const operatorFileTimeout = 30 * time.Minute

func (a *App) sshFileTarget(profileID string) (models.SSHProfile, sshbridge.Credentials, error) {
	if a.sshMgr == nil {
		return models.SSHProfile{}, sshbridge.Credentials{}, errors.New("SSH bridge is not available")
	}
	p, ok := a.configMgr.GetSSHProfile(profileID)
	if !ok {
		return models.SSHProfile{}, sshbridge.Credentials{}, fmt.Errorf("SSH profile %q not found", profileID)
	}
	if p.HostKeyFingerprint == "" {
		return models.SSHProfile{}, sshbridge.Credentials{}, sshbridge.ErrHostKeyNotTrusted
	}
	creds, err := a.resolveSSHCredentials(&p, false)
	return p, creds, err
}

// auditOperatorFileOp records a desktop file operation in the audit log.
func (a *App) auditOperatorFileOp(p models.SSHProfile, op, detail string, bytes int64, err error) {
	if a.auditMgr == nil {
		return
	}
	entry := models.AuditLogEntry{
		ID:          fmt.Sprintf("log-%d", time.Now().UnixNano()),
		Timestamp:   time.Now(),
		ClientInfo:  "desktop",
		ToolName:    "sftp_" + op,
		Kind:        "ssh",
		Target:      fmt.Sprintf("%s (%s@%s:%d)", p.Name, p.Username, p.Host, p.Port),
		Query:       detail,
		Allowed:     true,
		Reason:      "operator action",
		OutputBytes: bytes,
	}
	if err != nil {
		entry.Error = err.Error()
	}
	a.auditMgr.Record(entry)
}

func operatorContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), operatorFileTimeout)
}

func (a *App) SSHFilesList(profileID string, remotePath string) (sshbridge.DirListing, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return sshbridge.DirListing{}, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	return a.sshMgr.ListDir(ctx, p, creds, remotePath, 5000, nil)
}

func (a *App) SSHFilesStat(profileID string, remotePath string) (sshbridge.RemoteFile, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return sshbridge.RemoteFile{}, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	return a.sshMgr.Stat(ctx, p, creds, remotePath, nil)
}

// SSHFilesReadText returns up to 4 MiB of a remote file as text.
func (a *App) SSHFilesReadText(profileID string, remotePath string) (map[string]interface{}, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	data, truncated, err := a.sshMgr.ReadFile(ctx, p, creds, remotePath, 4<<20, nil)
	a.auditOperatorFileOp(p, "read", remotePath, int64(len(data)), err)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"path": remotePath, "content": string(data), "truncated": truncated}, nil
}

func (a *App) SSHFilesWriteText(profileID string, remotePath string, content string, overwrite bool) (sshbridge.RemoteFile, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return sshbridge.RemoteFile{}, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	info, err := a.sshMgr.WriteFile(ctx, p, creds, remotePath, []byte(content), overwrite, nil)
	a.auditOperatorFileOp(p, "write", remotePath, int64(len(content)), err)
	return info, err
}

func (a *App) SSHFilesMkdir(profileID string, remotePath string, parents bool) (sshbridge.RemoteFile, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return sshbridge.RemoteFile{}, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	info, err := a.sshMgr.Mkdir(ctx, p, creds, remotePath, parents, nil)
	a.auditOperatorFileOp(p, "mkdir", remotePath, 0, err)
	return info, err
}

func (a *App) SSHFilesRename(profileID string, from string, to string, overwrite bool) (sshbridge.RemoteFile, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return sshbridge.RemoteFile{}, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	info, err := a.sshMgr.Rename(ctx, p, creds, from, to, overwrite, nil)
	a.auditOperatorFileOp(p, "rename", from+" -> "+to, 0, err)
	return info, err
}

func (a *App) SSHFilesDelete(profileID string, remotePath string, recursive bool) error {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	err = a.sshMgr.Remove(ctx, p, creds, remotePath, recursive, nil)
	detail := remotePath
	if recursive {
		detail += " (recursive)"
	}
	a.auditOperatorFileOp(p, "delete", detail, 0, err)
	return err
}

// SSHFilesDownload asks for a local destination and downloads the remote file.
// It returns the written local path, or "" when the dialog is cancelled.
func (a *App) SSHFilesDownload(profileID string, remotePath string) (string, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return "", err
	}
	if a.ctx == nil {
		return "", errors.New("application context is not ready")
	}
	local, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Download " + path.Base(remotePath),
		DefaultFilename: path.Base(remotePath),
	})
	if err != nil || local == "" {
		return "", err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	// The save dialog already confirmed replacing an existing file.
	n, err := a.sshMgr.Download(ctx, p, creds, remotePath, local, 0, true, nil)
	a.auditOperatorFileOp(p, "download", remotePath+" -> "+local, n, err)
	if err != nil {
		return "", err
	}
	return local, nil
}

// SSHFilesUpload asks for a local file and uploads it into remoteDir.
// It returns the uploaded remote file, or an empty value when cancelled.
func (a *App) SSHFilesUpload(profileID string, remoteDir string, overwrite bool) (sshbridge.RemoteFile, error) {
	p, creds, err := a.sshFileTarget(profileID)
	if err != nil {
		return sshbridge.RemoteFile{}, err
	}
	if a.ctx == nil {
		return sshbridge.RemoteFile{}, errors.New("application context is not ready")
	}
	local, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Upload file"})
	if err != nil || local == "" {
		return sshbridge.RemoteFile{}, err
	}
	ctx, cancel := operatorContext()
	defer cancel()
	remote := path.Join(remoteDir, filepath.Base(local))
	info, err := a.sshMgr.Upload(ctx, p, creds, local, remote, 0, overwrite, nil)
	a.auditOperatorFileOp(p, "upload", local+" -> "+remote, info.Size, err)
	return info, err
}
