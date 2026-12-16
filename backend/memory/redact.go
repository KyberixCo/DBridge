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

var (
	privateClosed = regexp.MustCompile(`(?is)<private>.*?</private>`)
	privateOpen   = regexp.MustCompile(`(?is)<private>.*`)
)

// redact replaces <private>...</private> blocks (and an unclosed trailing
// <private> tag, to fail safe) with [REDACTED].
func redact(s string) string {
	s = privateClosed.ReplaceAllString(s, "[REDACTED]")
	return privateOpen.ReplaceAllString(s, "[REDACTED]")
}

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
