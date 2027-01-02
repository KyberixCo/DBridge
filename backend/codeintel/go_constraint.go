package codeintel

import (
	"go/ast"
	"go/build/constraint"
	"path"
	"slices"
	"strings"
)

var (
	goKnownOS = strings.Fields("aix android darwin dragonfly freebsd hurd illumos ios js " +
		"linux nacl netbsd openbsd plan9 solaris wasip1 windows zos")
	goKnownArch = strings.Fields("386 amd64 amd64p32 arm armbe arm64 arm64be loong64 mips " +
		"mipsle mips64 mips64le mips64p32 mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 " +
		"s390x sparc sparc64 wasm")
)

// goConstraint identifies when a file is built, "" meaning always. It is
// compared textually and never evaluated, so equivalent spellings differ. The
// _test suffix is a visibility rule and is not part of it.
func goConstraint(name string, file *ast.File) string {
	var modern, legacy []string
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}
		for _, comment := range group.List {
			text := comment.Text
			isModern := constraint.IsGoBuild(text)
			if !isModern && !constraint.IsPlusBuild(text) {
				continue
			}
			if parsed, err := constraint.Parse(text); err == nil {
				text = parsed.String()
			}
			if isModern {
				modern = append(modern, text)
			} else {
				legacy = append(legacy, text)
			}
		}
	}
	if modern == nil {
		modern = legacy
	}
	if suffix := goFileSuffix(path.Base(name)); suffix != "" {
		modern = append(modern, "file:"+suffix)
	}
	return strings.Join(modern, "\n")
}

// goFileSuffix returns the GOOS and GOARCH that a file name requires.
func goFileSuffix(base string) string {
	base, _, _ = strings.Cut(base, ".")
	_, rest, found := strings.Cut(base, "_")
	if !found {
		return ""
	}
	parts := strings.Split(rest, "_")
	if parts[len(parts)-1] == "test" {
		parts = parts[:len(parts)-1]
	}
	n := len(parts)
	switch {
	case n >= 2 && slices.Contains(goKnownOS, parts[n-2]) && slices.Contains(goKnownArch, parts[n-1]):
		return parts[n-2] + "_" + parts[n-1]
	case n >= 1 && (slices.Contains(goKnownOS, parts[n-1]) || slices.Contains(goKnownArch, parts[n-1])):
		return parts[n-1]
	}
	return ""
}
