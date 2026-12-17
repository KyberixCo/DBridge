package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	beginPrefix = "<!-- dbridge:harness:begin sha256="
	beginSuffix = " -->"
	endMarker   = "<!-- dbridge:harness:end -->"
)

func bodySHA(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])[:16]
}

func renderBlock(body string) string {
	return renderSignedBlock(body, bodySHA(body))
}

func renderSignedBlock(body, sha string) string {
	return beginPrefix + sha + beginSuffix + "\n" + body + "\n" + endMarker
}

func agentSHA(prefix, body, suffix string) string {
	return bodySHA("dbridge:agent\x00" + prefix + "\x00" + body + "\x00" + suffix)
}

type block struct {
	start, end int // byte range of the whole block, markers included
	sha, body  string
}

// findBlock locates the managed block in content.
func findBlock(content string) (block, bool) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	i := strings.Index(content, beginPrefix)
	if i < 0 {
		return block{}, false
	}
	lineEnd := strings.IndexByte(content[i:], '\n')
	if lineEnd < 0 {
		return block{}, false
	}
	header := content[i : i+lineEnd]
	if !strings.HasSuffix(header, beginSuffix) {
		return block{}, false
	}
	sha := strings.TrimSuffix(strings.TrimPrefix(header, beginPrefix), beginSuffix)
	bodyStart := i + lineEnd + 1
	j := strings.Index(content[bodyStart:], endMarker)
	if j < 0 {
		return block{}, false
	}
	body := strings.TrimSuffix(content[bodyStart:bodyStart+j], "\n")
	return block{start: i, end: bodyStart + j + len(endMarker), sha: sha, body: body}, true
}

// readFile returns the file content normalized to LF; missing files read as "".
func readFile(path string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), true, nil
}

// isCRLF reports whether the file at path uses CRLF line endings.
func isCRLF(path string) bool {
	data, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(data), "\r\n")
}

// hasBrokenMarkers reports DBridge markers that do not form a valid block, so
// nothing can tell which part of the file is ours.
func hasBrokenMarkers(content string) bool {
	_, ok := findBlock(content)
	return !ok && (strings.Contains(content, beginPrefix) || strings.Contains(content, endMarker))
}

// writeContent writes LF content to path keeping the file's CRLF line endings
// and writing through a symlink to its target instead of replacing the link.
func writeContent(path, content string, crlf bool) error {
	if crlf {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	return writeAtomic(path, content)
}

func isSymlink(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

// writeAtomic writes data through a temporary file in the same directory.
func writeAtomic(path string, data string) error {
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dbridge-harness-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.WriteString(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// removeEmptyDirs removes dir and its parents up to (not including) stop while they are empty.
func removeEmptyDirs(dir, stop string) {
	for dir != stop && strings.HasPrefix(dir, stop) {
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return // Never unlink a symlink masquerading as a directory.
		}
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}
