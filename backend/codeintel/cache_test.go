package codeintel

import (
	"context"
	"errors"
	"maps"
	"testing"
	"testing/fstest"
	"time"
)

func TestRefreshReusesOnlyUnchangedFileMetadata(t *testing.T) {
	stamp := time.Unix(1, 0)
	files := fstest.MapFS{
		"a.go": {Data: []byte("package demo; func Old() {}"), ModTime: stamp},
		"b.go": {Data: []byte("package demo; func Run() { Old() }"), ModTime: stamp},
	}
	parsed := map[string]int{}
	cache := newRepositoryIndex(files, func(name string) extract {
		parser := parserFor(name)
		if parser == nil {
			return nil
		}
		return func(name string, source []byte) ([]Symbol, []Reference, error) {
			parsed[name]++
			return parser(name, source)
		}
	})
	refresh := func(want map[string]int) *Index {
		t.Helper()
		result, err := cache.Refresh(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(parsed, want) {
			t.Fatalf("parse counts: got %v, want %v", parsed, want)
		}
		return result
	}
	first := refresh(map[string]int{"a.go": 1, "b.go": 1})
	refresh(map[string]int{"a.go": 1, "b.go": 1})

	// Timestamp and length are deliberately unchanged.
	files["a.go"].Data = []byte("package demo; func New() {}")
	second := refresh(map[string]int{"a.go": 2, "b.go": 1})
	if len(second.Symbols("Old")) != 0 || len(second.Symbols("New")) != 1 || len(first.Symbols("Old")) != 1 {
		t.Fatal("refresh returned stale results or modified the previous snapshot")
	}
	if got := second.Calls("Run"); len(got) != 1 || got[0].Name != "Old" {
		t.Fatalf("unchanged calls: %+v", got)
	}

	files["renamed.go"] = files["a.go"]
	delete(files, "a.go")
	delete(files, "b.go")
	third := refresh(map[string]int{"a.go": 2, "b.go": 1, "renamed.go": 1})
	if got := third.Symbols("New"); len(got) != 1 || got[0].Path != "renamed.go" || len(third.Calls("Run")) != 0 {
		t.Fatalf("renamed or deleted source retained stale metadata: %+v", got)
	}
	files["b.go"] = &fstest.MapFile{Data: []byte("package demo; func Run() { Old() }"), ModTime: stamp}
	refresh(map[string]int{"a.go": 2, "b.go": 2, "renamed.go": 1})
}

func TestRefreshDoesNotCacheOmissionsOrFailedRefreshes(t *testing.T) {
	files := fstest.MapFS{
		"a.go": {Data: []byte("package demo; func A() {}")},
		"b.go": {Data: []byte("package demo; func B() {}")},
	}
	count := map[string]int{}
	cache := newRepositoryIndex(files, func(string) extract {
		return func(name string, source []byte) ([]Symbol, []Reference, error) {
			count[name]++
			if name == "b.go" {
				switch count[name] {
				case 1:
					return nil, nil, errParserLimit
				case 2:
					return nil, nil, errors.New("incomplete refresh")
				}
			}
			return extractGo(name, source)
		}
	})
	ctx := context.Background()
	first, err := cache.Refresh(ctx)
	if err != nil || len(first.SkippedSources()) != 1 || len(first.Symbols("A")) != 1 {
		t.Fatalf("initial partial snapshot: %+v, %v", first, err)
	}
	files["a.go"].Data = []byte("package demo; func X() {}")
	if result, err := cache.Refresh(ctx); err == nil || result != nil {
		t.Fatalf("failed refresh returned a snapshot: %+v, %v", result, err)
	}
	files["a.go"].Data = []byte("package demo; func A() {}")
	next, err := cache.Refresh(ctx)
	if err != nil || len(next.SkippedSources()) != 0 || len(next.Symbols("B")) != 1 || count["a.go"] != 2 || count["b.go"] != 3 {
		t.Fatalf("retry did not use the last successful cache: %+v, %v, counts %v", next, err, count)
	}
}
