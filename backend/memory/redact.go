package memory

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxContentBytes = 32 * 1024
	maxTitleRunes   = 300
	maxTopicRunes   = 200
)

// privateTag matches opening and closing private tags, tolerating case and inner spaces.
var privateTag = regexp.MustCompile(`(?i)<\s*(/?)\s*private\s*>`)

// Redact replaces every <private>...</private> block with [REDACTED]. Nested
// blocks are redacted up to their outermost closing tag, and an unclosed
// <private> redacts the rest of the text (fail safe). Stray closing tags are kept.
func Redact(s string) string {
	tags := privateTag.FindAllStringSubmatchIndex(s, -1)
	if len(tags) == 0 {
		return s
	}
	var b strings.Builder
	last, depth, start := 0, 0, 0
	for _, m := range tags {
		closing := m[3] > m[2]
		switch {
		case !closing:
			if depth == 0 {
				start = m[0]
			}
			depth++
		case depth > 0:
			depth--
			if depth == 0 {
				b.WriteString(s[last:start])
				b.WriteString("[REDACTED]")
				last = m[1]
			}
		}
	}
	if depth > 0 {
		b.WriteString(s[last:start])
		b.WriteString("[REDACTED]")
		return b.String()
	}
	b.WriteString(s[last:])
	return b.String()
}

func redact(s string) string { return Redact(s) }

// truncateBytes cuts s to at most max bytes without splitting a UTF-8 rune.
func truncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// normalizeText lowercases and collapses whitespace for hashing/comparison.
func normalizeText(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func hashObservation(scope, typ, title, content string) string {
	sum := sha256.Sum256([]byte(scope + "\x00" + typ + "\x00" + normalizeText(title) + "\x00" + normalizeText(content)))
	return hex.EncodeToString(sum[:])
}

func randomID(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("memory: crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// preview returns a single-line preview of at most n runes.
func preview(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
