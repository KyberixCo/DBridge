//go:build gotreesitter_no_copyleft

package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

// Go completion gate: one server and cache answer symbols, references and calls
// while the declarations behind them move, disappear and return.
func TestGoAcceptanceThroughStdio(t *testing.T) {
	providers := map[string]string{
		"lib/store.go": "package store\ntype DB struct{}\nfunc (DB) Get() {}\nfunc Open() {}",
		"helper.go":    "package main\nfunc helper() {}\ntype Job struct{}\nfunc (*Job) Do() {}",
	}
	server, root := newCodeTargetTestServer(t, map[string]string{
		"go.mod": "module example.com/app\n",
		"main.go": `package main
import (
 "fmt"
 "example.com/app/lib"
 "example.com/nested"
)
var global Job
type Runner interface{ Do() }
type Outer struct{ Job }
func make_() Job { return Job{} }
func run(job *Job, r Runner, o Outer, list []Job, x any) {
 helper(); job.Do(); store.Open(); db := &store.DB{}; db.Get()
 var v Job; v.Do()
 fmt.Println()
 nested.Call()
 lib.Missing()
 global.Do()
 r.Do()
 o.Do()
 built := make_(); built.Do()
 for _, item := range list { item.Do() }
 switch typed := x.(type) { case Job: typed.Do1() }
 var plain = Job{}; plain.Do2()
 Job.Do3(Job{})
 list[0].Do4()
 _ = Job(v)
 helper := func() {}
 helper2 := helper; helper2()
}`,
	})
	write := func(t *testing.T, name, body string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(t, "nested/go.mod", "module example.com/nested\n")
	write(t, "nested/nested.go", "package nested\nfunc Call() {}")
	read := func(t *testing.T, tool, name string) []codeintel.Reference {
		t.Helper()
		request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":{"name":%q}}}`+"\n", tool, name)
		matches, payload := readCodeTargetMatches(t, server, request)
		if strings.Contains(payload, root) {
			t.Fatalf("server returned absolute root: %s", payload)
		}
		return matches
	}
	destination := func(target *codeintel.Symbol) string {
		if target == nil {
			return ""
		}
		return fmt.Sprintf("%s:%d %s %s", target.Path, target.Line, target.Kind, target.Name)
	}
	for _, step := range []struct {
		name    string
		shift   int
		deleted bool
	}{
		{"initial", 0, false},
		{"moved", 1, false},
		{"deleted", 0, true},
		{"restored", 0, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			for name, body := range providers {
				if step.deleted {
					if err := os.Remove(filepath.Join(root, filepath.FromSlash(name))); err != nil {
						t.Fatal(err)
					}
					continue
				}
				// Keep the package clause first while shifting declarations.
				write(t, name, strings.Replace(body, "\n", strings.Repeat("\n", 1+step.shift), 1))
			}
			at := func(file string, line int, rest string) string {
				if step.deleted {
					return ""
				}
				return fmt.Sprintf("%s:%d %s", file, line+step.shift, rest)
			}

			declarations := read(t, "code_symbols", "Open")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "lib/store.go" || declarations[0].Line != 4+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}

			// An empty entry is a form this stage documents as unresolved.
			want := map[string]string{
				"helper":      at("helper.go", 2, "function helper"),
				"job.Do":      at("helper.go", 4, "method Do"),
				"v.Do":        at("helper.go", 4, "method Do"),
				"built.Do":    at("helper.go", 4, "method Do"), // The signature of make_ names the type.
				"store.Open":  at("lib/store.go", 4, "function Open"),
				"db.Get":      at("lib/store.go", 3, "method Get"),
				"make_":       "main.go:10 function make_",
				"fmt.Println": "", // External module.
				"nested.Call": "", // Another module of the repository.
				"lib.Missing": "", // Directory name instead of package name.
				"global.Do":   "", // Package-level variable.
				"r.Do":        "", // Interface receiver.
				"o.Do":        "", // Promoted method.
				"item.Do":     "", // Range variable.
				"typed.Do1":   "", // Type switch variable.
				"plain.Do2":   "", // var with an inferred type.
				"Job.Do3":     "", // Method expression.
				"Job":         "", // Conversion.
				"helper2":     "", // Function value.
				"list.Do4":    "", // Indexed receiver expression.
			}
			seen := map[string]bool{}
			for _, call := range read(t, "code_calls", "run") {
				seen[call.Name] = true
				expected, known := want[call.Name]
				if !known {
					t.Errorf("unexpected call %s", call.Name)
				} else if got := destination(call.Target); got != expected {
					t.Errorf("%s destination = %q; want %q", call.Name, got, expected)
				}
			}
			for name := range want {
				if !seen[name] {
					t.Errorf("call %s missing", name)
				}
			}

			for name, expected := range map[string]string{
				"Job":      at("helper.go", 3, "type Job"),
				"store.DB": at("lib/store.go", 2, "type DB"),
			} {
				var uses int
				for _, ref := range read(t, "code_references", name) {
					if ref.Kind != "type" {
						continue
					}
					uses++
					if got := destination(ref.Target); got != expected {
						t.Errorf("%s:%d type %s destination = %q; want %q", ref.Path, ref.Line, name, got, expected)
					}
				}
				if uses == 0 {
					t.Errorf("no type uses of %s", name)
				}
			}
		})
	}
}
