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

const excludeMarker = "# dbridge:harness:exclude "

func excludeLine(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) ||
		strings.ContainsAny(rel, "\r\n") {
		return "", false
	}
	var line strings.Builder
	line.WriteByte('/')
	for _, r := range filepath.ToSlash(rel) {
		if strings.ContainsRune(`\[]*?#! `, r) {
			line.WriteByte('\\')
		}
		line.WriteRune(r)
	}
	return line.String(), true
}

func excludeLineText(line string) string {
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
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
	data, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	content := string(data)
	for _, l := range strings.SplitAfter(content, "\n") {
		if excludeLineText(l) == line {
			// A pre-existing literal line (including a legacy DBridge
			// line) is already effective. Never claim ownership of it.
			return nil
		}
	}
	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += eol
	}
	return writeContent(file, content+excludeMarker+line+eol+line+eol, false)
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
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	lines := strings.SplitAfter(string(data), "\n")
	kept := lines[:0]
	for i := 0; i < len(lines); i++ {
		if excludeLineText(lines[i]) == excludeMarker+line && i+1 < len(lines) &&
			excludeLineText(lines[i+1]) == line {
			i++
			continue
		}
		kept = append(kept, lines[i])
	}
	if len(kept) == len(lines) {
		return nil
	}
	return writeContent(file, strings.Join(kept, ""), false)
}
