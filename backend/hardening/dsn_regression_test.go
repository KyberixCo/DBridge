package hardening

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenPathWithSpecialChars(t *testing.T) {
	for _, dir := range []string{"has space", "q?x", "h#x", "p%41"} {
		t.Run(dir, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), dir, "hardening.db")
			s, err := Open(path)
			if err != nil {
				t.Fatalf("open %q: %v", path, err)
			}
			defer s.Close()
			if _, err := s.SaveRule(Rule{Scope: "global", Title: "t", Content: "c", Enabled: true}); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("db not created at requested path: %v", err)
			}
		})
	}
}
