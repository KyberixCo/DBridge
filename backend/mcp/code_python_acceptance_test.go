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

// Python completion gate: one server and cache answer symbols, references and
// calls while the declarations behind them move, disappear and return.
func TestPythonAcceptanceThroughStdio(t *testing.T) {
	providers := map[string]string{
		"store.py": "class Store:\n    def get(self):\n        pass\n    @staticmethod\n    def open():\n        pass\ndef send():\n    pass",
	}
	fixtures := map[string]string{
		"main.py": `from store import Store, send
from store import send as deliver
import store as api
from pkg import send as exported
from decorated import wrapped
from twice import twice
from maybe import maybe
from patched import patched
from dynamic import dyn
from starred import starred
from broken import broken
from stub import stubbed
from third_party import external
from logging import info
if flag:
    from store import send as late
def guarded(f):
    pass
class Child(Store):
    def child(self):
        self.get()
class Meta(metaclass=M):
    def meta(self):
        pass
@decorate
class Deco:
    pass
class Lazy:
    def __getattr__(self, name):
        pass
    def lazy(self):
        pass
class Made:
    def __new__(cls):
        return 1
class Local:
    def a(self):
        pass
    a = other
    @property
    def p(self):
        pass
    def b(self):
        self.c = other
        self.c()
    def c(self):
        pass
    @wrap
    def d(self):
        pass
class Outer:
    class Inner:
        pass
def run(s: Store, o: Optional[Store], u: Store | None, t: "Store", l: list[Store],
  n: Store, again: Store = None):
    send(); deliver(); api.send(); exported(); Store(); api.Store(); Store.open(); s.get(); s.open()
    made = Store(); made.get()
    wrapped(); twice(); maybe(); patched(); dyn(); starred(); broken(); stubbed(); external(); info(); late()
    Child.get(); Meta(); Meta.meta(); Deco(); Lazy.lazy(); Made(); Local.a(); Local.p(); Local.d(); Outer.Inner()
    o.toOptional(); u.toUnion(); t.toString(); l.toList(); again.toDefault()
    if isinstance(n, Sub):
        n.narrowed()
    rebound = Store(); rebound = other; rebound.toRebound()
    inferred = send(); inferred.toInferred()
    f = 1; f()
`,
		"decorated.py": "@wrap\ndef wrapped():\n    pass",
		"twice.py":     "def twice():\n    pass\ndef twice():\n    pass",
		"maybe.py":     "if x:\n    def maybe():\n        pass",
		"patched.py":   "def patched():\n    pass",
		"patcher.py":   "import patched\npatched.patched = None",
		"dynamic.py":   "def dyn():\n    pass\nglobals()['dyn'] = 1",
		"starred.py":   "from x import *\ndef starred():\n    pass",
		"broken.py":    "def broken():\n    pass\nx = = 1",
		"stub.pyi":     "def stubbed(): ...",
		"logging.py":   "def info():\n    pass",
	}
	server, root := newCodeTargetTestServer(t, fixtures)
	write := func(t *testing.T, name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "pkg"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, "pkg/__init__.py", "from store import send\n")
	read := func(t *testing.T, tool, name string) []codeintel.Reference {
		t.Helper()
		request := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":{"name":%q,"limit":100}}}`+"\n", tool, name)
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
		{"moved", 2, false},
		{"deleted", 0, true},
		{"restored", 0, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			for name, body := range providers {
				if step.deleted {
					if err := os.Remove(filepath.Join(root, name)); err != nil {
						t.Fatal(err)
					}
					continue
				}
				write(t, name, strings.Repeat("\n", step.shift)+body)
			}
			at := func(line int, rest string) string {
				if step.deleted {
					return ""
				}
				return fmt.Sprintf("store.py:%d %s", line+step.shift, rest)
			}

			declarations := read(t, "code_symbols", "Store")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "store.py" || declarations[0].Line != 1+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}

			// An empty entry is a form documented as unresolved.
			want := map[string]string{
				"send":       at(7, "function send"),
				"deliver":    at(7, "function send"),
				"api.send":   at(7, "function send"),
				"exported":   at(7, "function send"),
				"Store":      at(1, "class Store"),
				"api.Store":  at(1, "class Store"),
				"Store.open": at(5, "function open"),
				"s.get":      at(2, "function get"),
				"s.open":     at(5, "function open"),
				"made.get":   at(2, "function get"),
			}
			for _, name := range []string{
				"wrapped", "twice", "maybe", "patched", "dyn", "starred", "broken", "stubbed", "external",
				"info", "late", "Child.get", "Meta", "Meta.meta", "Deco", "Lazy.lazy", "Made", "Local.a",
				"Local.p", "Local.d", "Outer.Inner", "o.toOptional", "u.toUnion", "t.toString", "l.toList",
				"again.toDefault", "isinstance", "n.narrowed", "rebound.toRebound", "inferred.toInferred", "f",
			} {
				want[name] = ""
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
			for caller, name := range map[string]string{"child": "self.get", "b": "self.c"} {
				calls := read(t, "code_calls", caller)
				if len(calls) != 1 || calls[0].Name != name || calls[0].Target != nil {
					t.Errorf("%s calls = %+v; want unresolved %s", caller, calls, name)
				}
			}

			var uses int
			for _, ref := range read(t, "code_references", "Store") {
				if ref.Kind != "type" {
					continue
				}
				uses++
				if got, expected := destination(ref.Target), at(1, "class Store"); got != expected {
					t.Errorf("%s:%d type destination = %q; want %q", ref.Path, ref.Line, got, expected)
				}
			}
			if uses != 3 {
				t.Errorf("type uses of Store = %d; want 3", uses)
			}
		})
	}
}
