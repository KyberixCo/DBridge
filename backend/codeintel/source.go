package codeintel

import (
	"bytes"
	"crypto/sha256"
	"io/fs"
	"unicode/utf8"
)

// Source returns the lines of an indexed declaration, at most max bytes. It
// reads only files of this snapshot and refuses content that changed since.
func (i *Index) Source(repository fs.FS, symbol Symbol, max int) (text string, truncated, ok bool) {
	declared, found := i.declarationAt(symbol.Location)
	digest, indexed := i.digests[symbol.Path]
	if !found || !indexed || declared.EndLine < declared.Line || max <= 0 {
		return "", false, false
	}
	content, err := readSource(repository, symbol.Path)
	if err != nil || sha256.Sum256(content) != digest {
		return "", false, false
	}
	first := declared.Line
	if declared.StartLine > 0 && declared.StartLine < first {
		first = declared.StartLine
	}
	start := 0
	for line := 1; line < first; line++ {
		next := bytes.IndexByte(content[start:], '\n')
		if next < 0 {
			return "", false, false
		}
		start += next + 1
	}
	end := start
	for line := first; line <= declared.EndLine && end < len(content); line++ {
		next := bytes.IndexByte(content[end:], '\n')
		if next < 0 {
			end = len(content)
			break
		}
		end += next + 1
	}
	out := content[start:end]
	if len(out) > max {
		truncated = true
		for max > 0 && !utf8.RuneStart(out[max]) {
			max--
		}
		out = out[:max]
	}
	return string(out), truncated, true
}

func (i *Index) declarationAt(at Location) (Symbol, bool) {
	n, found := i.positions[at]
	if !found {
		return Symbol{}, false
	}
	return i.symbols[n], true
}
