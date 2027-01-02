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

// A method's signature names the type too, through a few steps of binding.
func TestGoMethodCallsThroughMethodResults(t *testing.T) {
	index := buildGraph(t, map[string]string{
		"go.mod": "module m\n",
		"lib/lib.go": `package lib

type T struct{}

func (T) Do() {}

type B struct{}

func (B) T() *T             { return nil }
func (B) Pair() (int, T)    { return 0, T{} }
func (B) Next() B           { return B{} }
func (B) hidden() T         { return T{} }
func (B) Abstract() I       { return nil }
func New() B                { return B{} }

type I interface {
	Do()
	Get() T
}

type G[E any] struct{}

func (G[T]) Item() T { var x T; return x }
`,
		"lib/use.go": `package lib

func direct(b B) {
	x := b.T()
	x.Do()
	n, y := b.Pair()
	y.Do()
	h := b.hidden()
	h.Do()
	c := New()
	d := c.Next()
	e := d.T()
	e.Do()
	_ = n
}

func abstaining(b B, i I, g G[int]) {
	a := b.Abstract()
	a.Do()
	c := i.Get()
	c.Do()
	d := g.Item()
	d.Do()
	s1 := b.Next()
	s2 := s1.Next()
	s3 := s2.Next()
	s4 := s3.Next()
	s5 := s4.Next()
	s5.T()
}
`,
		"main.go": `package main

import "m/lib"

func run() {
	b := lib.New()
	x := b.T()
	x.Do()
	h := b.hidden()
	h.Do()
}
`,
	})
	var got []string
	for _, caller := range []string{"direct", "abstaining", "run"} {
		for _, ref := range index.Calls(caller) {
			if ref.Target != nil && (ref.Target.Name == "Do" || ref.Name == "s5.T") {
				got = append(got, caller+":"+ref.Name)
			}
		}
	}
	want := "[direct:x.Do direct:y.Do direct:h.Do direct:e.Do run:x.Do]"
	if fmt.Sprint(got) != want {
		t.Fatalf("destinations = %v, want %s", got, want)
	}
}
