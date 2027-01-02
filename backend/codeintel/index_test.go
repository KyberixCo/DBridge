package codeintel_test

import (
	"context"
	"slices"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestIndexGoRepositorySymbolsAndCalls(t *testing.T) {
	files := fstest.MapFS{
		"service.go":       {Data: []byte("package service\nfunc Run() { store(); other.Send() }\n")},
		"store.go":         {Data: []byte("package service\nfunc store() {}\n")},
		"vendor/hidden.go": {Data: []byte("package vendor\nfunc store() {}\n")},
	}
	index, err := codeintel.Build(context.Background(), files)
	if err != nil {
		t.Fatal(err)
	}
	symbols := index.Symbols("store")
	if len(symbols) != 1 || symbols[0].Path != "store.go" || symbols[0].Line != 2 {
		t.Fatalf("store definitions = %+v", symbols)
	}
	calls := index.Calls("Run")
	if len(calls) != 2 || calls[0].Name != "store" || calls[0].Path != "service.go" || calls[0].Line != 2 || calls[1].Name != "other.Send" {
		t.Fatalf("calls from Run = %+v", calls)
	}
	if got := index.References("other.Send"); !slices.Equal(got, calls[1:]) {
		t.Fatalf("references to other.Send = %+v", got)
	}
	delete(files, "store.go")
	updated, err := codeintel.Build(context.Background(), files)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Symbols("store")) != 0 || len(index.Symbols("store")) != 1 {
		t.Fatal("refresh did not produce a separate snapshot without deleted definitions")
	}
}
