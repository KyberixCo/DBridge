package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactNestedAndTagVariants(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"nested", "a <private>x <private>y</private> LEAK</private> b", "a [REDACTED] b"},
		{"two blocks", "<private>s1</private> mid <private>s2</private>", "[REDACTED] mid [REDACTED]"},
		{"spaced and upper tags", "a < PRIVATE >s</private > b", "a [REDACTED] b"},
		{"unclosed", "a <private>secret", "a [REDACTED]"},
		{"stray close", "a </private> b", "a </private> b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Redact(tc.in); got != tc.want {
				t.Fatalf("Redact(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNestedPrivateNeverReachesSearch(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), ".dbridge", "memory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Save(SaveInput{Type: "config", Title: "Token setup", Content: "ok <private>x <private>y</private> zebraleak</private> end"}); err != nil {
		t.Fatal(err)
	}
	hits, err := s.Search(SearchInput{Query: "zebraleak"})
	if err != nil || len(hits) != 0 {
		t.Fatalf("nested private text is searchable: %v %+v", err, hits)
	}
}

func TestResolveProjectRejectsMissingPath(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does", "not", "exist")
	if _, err := ResolveProject(missing); err == nil {
		t.Fatal("expected an error for a non-existent project path")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("ResolveProject must not create the path")
	}
	if !strings.Contains(missing, "exist") {
		t.Fatal("sanity")
	}
}
