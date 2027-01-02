package codeintel

import (
	"context"
	"slices"
	"testing"
	"testing/fstest"
)

func TestGoCallsThroughStructFields(t *testing.T) {
	repository := fstest.MapFS{
		"go.mod": {Data: []byte("module m\n")},
		"store/store.go": {Data: []byte(`package store

type Store struct{ Cache *Cache; hidden Cache }
type Cache struct{}

func (Cache) Get() {}
func (Cache) Put() {}
`)},
		"app/types.go": {Data: []byte(`package app

import "m/store"

type Server struct {
	repo  *repository
	data  store.Store
	iface interface{ Do() }
	run   func()
}
type repository struct{ index Index }
type Index struct{}

func (*Index) Refresh() {}
func (repository) refresh() {}

type Box[T any] struct{ value T }
type T struct{}

func (T) Wrong() {}

type Embeds struct{ Index }
`)},
		"app/use.go": {Data: []byte(`package app

func (s *Server) Run(box Box[int], e Embeds) {
	s.repo.refresh()
	s.repo.index.Refresh()
	s.data.Cache.Get()
	s.data.hidden.Put()
	s.iface.Do()
	s.run.Call()
	s.missing.Refresh()
	box.value.Wrong()
	e.Index.Refresh()
}
`)},
	}
	index, err := Build(context.Background(), repository)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, call := range index.Calls("Run") {
		target := "-"
		if call.Target != nil {
			target = call.Target.Path + ":" + call.Target.Name
		}
		got = append(got, call.Name+" "+target)
	}
	want := []string{
		"s.repo.refresh app/types.go:refresh",
		"s.repo.index.Refresh app/types.go:Refresh",
		"s.data.Cache.Get store/store.go:Get",
		"s.data.hidden.Put -", // Unexported field of another package.
		"s.iface.Do -",
		"s.run.Call -",
		"s.missing.Refresh -",
		"box.value.Wrong -", // A type parameter, not the package type T.
		"e.Index.Refresh -", // Embedded fields stay unsupported.
	}
	if !slices.Equal(got, want) {
		t.Fatalf("calls = %q", got)
	}
}
