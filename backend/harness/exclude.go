package harness

import (
	"os"
	"path/filepath"
	"strings"
)

// gitDir resolves the directory holding info/exclude for the repository at root
// (handles .git files used by worktrees and submodules).
func gitDir(root string) (string, error) {
	dotgit := filepath.Join(root, ".git")
	fi, err := os.Stat(dotgit)
	if err != nil {
		return "", err
	}
	dir := dotgit
	if !fi.IsDir() {
		data, err := os.ReadFile(dotgit)
		if err != nil {
			return "", err
		}
		line := strings.TrimSpace(string(data))
		dir = strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(root, dir)
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, "commondir")); err == nil {
		common := strings.TrimSpace(string(data))
		if !filepath.IsAbs(common) {
			common = filepath.Join(dir, common)
		}
		dir = common
	}
	return filepath.Clean(dir), nil
}

func excludeLine(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", false
	}
	return "/" + filepath.ToSlash(rel), true
}

func addExclude(root, path string) error {
	line, ok := excludeLine(root, path)
	if !ok {
		return nil
	}
	dir, err := gitDir(root)
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "info", "exclude")
	content, _, err := readFile(file)
	if err != nil {
		return err
	}
	for _, l := range strings.Split(content, "\n") {
		if strings.TrimSpace(l) == line {
			return nil
		}
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return writeAtomic(file, content+line+"\n")
}

func removeExclude(root, path string) error {
	line, ok := excludeLine(root, path)
	if !ok {
		return nil
	}
	dir, err := gitDir(root)
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "info", "exclude")
	content, exists, err := readFile(file)
	if err != nil || !exists {
		return err
	}
	lines := strings.Split(content, "\n")
	kept := lines[:0]
	changed := false
	for _, l := range lines {
		if strings.TrimSpace(l) == line {
			changed = true
			continue
		}
		kept = append(kept, l)
	}
	if !changed {
		return nil
	}
	return writeAtomic(file, strings.Join(kept, "\n"))
}
