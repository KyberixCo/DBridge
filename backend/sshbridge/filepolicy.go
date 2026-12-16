package sshbridge

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"oramcp/backend/models"
)

// FileOp identifies one remote file operation for policy decisions.
type FileOp string

const (
	OpList     FileOp = "list"
	OpStat     FileOp = "stat"
	OpRead     FileOp = "read"
	OpWrite    FileOp = "write"
	OpMkdir    FileOp = "mkdir"
	OpRename   FileOp = "rename"
	OpDelete   FileOp = "delete"
	OpDownload FileOp = "download"
	OpUpload   FileOp = "upload"
)

// FileGuard is called with each canonical remote path before the operation touches it;
// a non-nil error aborts it. A nil guard means unrestricted (the desktop operator).
type FileGuard func(op FileOp, remotePath string) error

// AuthorizeFileOp decides whether an agent may perform op on an already canonical
// (symlink-resolved, absolute) remote path. It returns the reason in both cases.
func AuthorizeFileOp(op FileOp, remotePath string, policy models.SSHPolicy) (bool, string) {
	policy = NormalizePolicy(policy)
	switch op {
	case OpList, OpStat, OpRead, OpDownload:
		if !policy.AllowFileRead {
			return false, "file reading is disabled for this host"
		}
	case OpWrite, OpMkdir, OpRename, OpDelete, OpUpload:
		if !policy.AllowFileWrite {
			return false, "file writing is disabled for this host"
		}
	default:
		return false, fmt.Sprintf("unknown file operation %q", op)
	}
	if (op == OpDownload || op == OpUpload) && !policy.AllowFileTransfer {
		return false, "file transfer is disabled for this host"
	}
	if !strings.HasPrefix(remotePath, "/") {
		return false, "remote path must be absolute"
	}
	clean := path.Clean(remotePath)
	if policy.Mode != models.SSHModeFull && IsSensitivePath(clean) {
		return false, fmt.Sprintf("path %q refers to a credential or secret file", clean)
	}
	if len(policy.RemoteRoots) > 0 {
		inside := false
		for _, root := range policy.RemoteRoots {
			if !strings.HasPrefix(root, "/") {
				continue
			}
			root = path.Clean(root)
			if withinRoot(clean, root) {
				inside = true
			}
			if op == OpDelete && clean == root {
				return false, fmt.Sprintf("refusing to delete the allowed root %q itself", root)
			}
		}
		if !inside {
			return false, fmt.Sprintf("path %q is outside the allowed remote roots", clean)
		}
	}
	return true, fmt.Sprintf("allowed by file policy (%s)", op)
}

func withinRoot(p, root string) bool {
	if root == "/" {
		return true
	}
	return p == root || strings.HasPrefix(p, root+"/")
}

// PolicyGuard returns a FileGuard enforcing AuthorizeFileOp; the error text is the reason.
func PolicyGuard(policy models.SSHPolicy) FileGuard {
	return func(op FileOp, remotePath string) error {
		if ok, reason := AuthorizeFileOp(op, remotePath, policy); !ok {
			return errors.New(reason)
		}
		return nil
	}
}
