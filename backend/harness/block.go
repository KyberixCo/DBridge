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
	return beginPrefix + bodySHA(body) + beginSuffix + "\n" + body + "\n" + endMarker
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
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}
