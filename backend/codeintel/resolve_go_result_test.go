package codeintel

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// A variable bound to a function's result has the type the signature writes.
func TestGoMethodCallsThroughFunctionResults(t *testing.T) {
	index := buildGraph(t, map[string]string{
		"go.mod": "module m\n",
		"lib/lib.go": `package lib

type T struct{}

func (T) Do() {}

type I interface{ Do() }

func New() *T             { return &T{} }
func Pair() (int, *T)     { return 0, nil }
func Abstract() I         { return nil }
func Generic[E any]() E   { var e E; return e }
func Many() []T           { return nil }
`,
		"lib/use.go": `package lib

func direct() {
	a := New()
	a.Do() // want
	n, b := Pair()
	b.Do() // want
	n.Do()
}

func abstaining() {
	c := Abstract()
	c.Do()
	d := Generic[T]()
	d.Do()
	e := Many()
	e.Do()
}

func shadowed(New func() interface{ Do() }) {
	f := New()
	f.Do()
}
`,
		"main.go": `package main

import "m/lib"

func run() {
	g := lib.New()
	g.Do() // want
}
`,
	})
	var got []string
	for _, caller := range []string{"direct", "abstaining", "shadowed", "run"} {
		for _, ref := range index.Calls(caller) {
			if ref.Target != nil && ref.Target.Name == "Do" {
				got = append(got, fmt.Sprintf("%s:%s->%s:%d", caller, ref.Name, ref.Target.Path, ref.Target.Line))
			}
		}
	}
	want := "[direct:a.Do->lib/lib.go:5 direct:b.Do->lib/lib.go:5 run:g.Do->lib/lib.go:5]"
	if fmt.Sprint(got) != want {
		t.Fatalf("destinations = %v, want %s", got, want)
	}
}

// Naming the function once per assigned name would be quadratic.
func TestGoResultBindingStaysLinear(t *testing.T) {
	const size = 40000
	source := "package p\nfunc run() {\n" + strings.Repeat("a,", size) + "a := f" + strings.Repeat("[0]", size) + "()\n}\n"
	start := time.Now()
	if _, _, err := extractGo("p.go", []byte(source)); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("extraction took %v", elapsed)
	}
}
