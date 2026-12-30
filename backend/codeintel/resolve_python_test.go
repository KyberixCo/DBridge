//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

// pyCase expects every call occurrence of each name in main.py, or in the file
// named by from, to have the destination; "" means unresolved.
type pyCase struct {
	name  string
	from  string
	files goFiles
	want  map[string]string
}

func runPyCases(t *testing.T, cases []pyCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from := tc.from
			if from == "" {
				from = "main.py"
			}
			index, err := codeintel.Build(t.Context(), tc.files.mapFS())
			if err != nil {
				t.Fatal(err)
			}
			for name, want := range tc.want {
				got := goDestinations(index.References(name), from, "call")
				if len(got) == 0 || slices.ContainsFunc(got, func(d string) bool { return d != want }) {
					t.Errorf("%s: destinations %q; want %q", name, got, want)
				}
			}
		})
	}
}

const pyF = "m.py:1 function f"

// pyWith is main.py plus a module m.py that declares f.
func pyWith(main string, extra ...string) goFiles {
	files := goFiles{"main.py": main, "m.py": "def f():\n    pass\n"}
	for i := 0; i+1 < len(extra); i += 2 {
		files[extra[i]] = extra[i+1]
	}
	return files
}

func TestResolvePythonSameModule(t *testing.T) {
	const local = "main.py:1 function f"
	const def = "def f():\n    pass\n"
	yes := func(name, code string) pyCase {
		return pyCase{name: name, files: goFiles{"main.py": def + code}, want: map[string]string{"f": local}}
	}
	no := func(name, code string) pyCase {
		return pyCase{name: name, files: goFiles{"main.py": def + code}, want: map[string]string{"f": ""}}
	}
	cases := []pyCase{
		yes("module level", "f()\n"),
		yes("in function and method", "def g():\n    f()\nclass C:\n    def h(self):\n        f()\n"),
		{name: "later def from function", files: goFiles{"main.py": "def g():\n    f()\ndef f():\n    pass\n"}, want: map[string]string{"f": "main.py:3 function f"}},
		yes("unrelated scopes", "def g(f):\n    pass\ndef h():\n    f = 1\nclass C:\n    f = 2\nz = [f for f in y]\nk = lambda f: f\ndef i():\n    f()\n"),
		yes("comprehension in class skips class scope", "class C:\n    f = 1\n    z = [f() for _ in y]\n"),
		yes("default outside the parameter scope", "def g(f, x=f()):\n    pass\n"),
		yes("keyword argument is not a binding", "g(f=1)\nf()\n"),
		{name: "use before def", files: goFiles{"main.py": "f()\ndef f():\n    pass\n"}, want: map[string]string{"f": ""}},
		no("redefined", "def f():\n    pass\nf()\n"),
		no("assigned", "f = 1\nf()\n"),
		no("augmented", "f += 1\nf()\n"),
		no("annotated", "f: int = 1\nf()\n"),
		no("unpacked", "a, (b, *f) = v\nf()\n"),
		no("walrus", "if (f := 1):\n    f()\n"),
		no("walrus in comprehension", "z = [(f := x) for x in y]\nf()\n"),
		no("for", "for f in y:\n    pass\nf()\n"),
		no("with", "with y as f:\n    pass\nf()\n"),
		no("with tuple", "with y as (a, f):\n    pass\nf()\n"),
		no("except", "try:\n    pass\nexcept E as f:\n    pass\nf()\n"),
		no("import", "import f\nf()\n"),
		no("from import", "from x import f\nf()\n"),
		no("del", "del f\nf()\n"),
		no("class", "class f:\n    pass\nf()\n"),
		no("type alias", "type f = int\nf()\n"),
		no("match capture", "match v:\n    case [f]:\n        pass\nf()\n"),
		no("match as", "match v:\n    case 1 as f:\n        pass\nf()\n"),
		no("match splat", "match v:\n    case [*f]:\n        pass\nf()\n"),
		no("parameter", "def g(f):\n    f()\n"),
		no("typed parameter", "def g(f: int):\n    f()\n"),
		no("default parameter", "def g(f=1):\n    f()\n"),
		no("typed default parameter", "def g(f: int = 1):\n    f()\n"),
		no("args", "def g(*f):\n    f()\n"),
		no("kwargs", "def g(**f):\n    f()\n"),
		no("lambda", "g = lambda f: f()\n"),
		no("comprehension", "z = [f() for f in y]\n"),
		no("generator", "z = (f() for f in y)\n"),
		no("local later", "def g():\n    f()\n    f = 1\n"),
		no("enclosing local", "def g():\n    f = 1\n    def h():\n        f()\n"),
		no("nested def", "def g():\n    def f():\n        pass\n    f()\n"),
		no("class body", "class C:\n    f = 1\n    f()\n"),
		no("method default sees class scope", "class C:\n    def f(self):\n        pass\n    def g(self, x=f()):\n        pass\n"),
		no("global rebinding", "def g():\n    global f\n    f = 1\nf()\n"),
		no("nonlocal", "def g():\n    f = 1\n    def h():\n        nonlocal f\n        f()\n"),
		no("decorated", "@wrap\ndef f():\n    pass\nf()\n"),
		no("conditional", "if x:\n    def f():\n        pass\nf()\n"),
		no("try wrapped", "try:\n    def f():\n        pass\nexcept E:\n    pass\nf()\n"),
		no("setattr", "setattr(mod, 'f', 1)\nf()\n"),
		no("attribute patch", "mod.f = 1\nf()\n"),
		no("type misparse patch", "type(x).f = 1\nf()\n"),
		no("globals", "globals()['f'] = 1\nf()\n"),
		no("exec", "exec(code)\nf()\n"),
		no("sys.modules", "import sys\nsys.modules[__name__].x = 1\nf()\n"),
		no("star", "from x import *\nf()\n"),
		no("syntax error", "f()\nx = = 1\n"),
		no("del after import form", "import m\ndel m, f\nf()\n"),
		no("patch.object", "patch.object(mod, 'f', g)\nf()\n"),
		yes("soft keyword calls", "match(x)\ntype(x)\nprint(f'{f()}')\nf()\n"),
		{name: "private name in class", files: goFiles{"main.py": "def __f():\n    pass\nclass C:\n    def g(self):\n        __f()\n"}, want: map[string]string{"__f": ""}},
		{name: "decorated only", files: goFiles{"main.py": "@wrap\ndef f():\n    pass\nf()\n"}, want: map[string]string{"f": ""}},
		{name: "stub calls", from: "main.pyi", files: goFiles{"main.pyi": def + "f()\n"}, want: map[string]string{"f": ""}},
		{name: "submodule shadows package def", from: "p/__init__.py", files: goFiles{"p/__init__.py": def + "f()\n", "p/f.py": ""}, want: map[string]string{"f": ""}},
	}
	runPyCases(t, cases)
}

func TestResolvePythonImports(t *testing.T) {
	const pf = "p/m.py:1 function f"
	const def = "def f():\n    pass\n"
	one := func(name, code, call, want string, extra ...string) pyCase {
		return pyCase{name: name, files: pyWith(code, extra...), want: map[string]string{call: want}}
	}
	pkg := func(name, code, call, want string, extra ...string) pyCase {
		return one(name, code, call, want, append([]string{"p/__init__.py", "", "p/m.py", def}, extra...)...)
	}
	cases := []pyCase{
		one("from", "from m import f\nf()\n", "f", pyF),
		one("from alias", "from m import f as g\ng()\n", "g", pyF),
		one("from parenthesized", "from m import (\n    x,\n    f,\n)\nf()\n", "f", pyF),
		one("import", "import m\nm.f()\n", "m.f", pyF),
		one("import alias", "import m as n\nn.f()\n", "n.f", pyF),
		one("local import", "def g():\n    from m import f\n    f()\n", "f", pyF),
		one("import used by earlier function", "def g():\n    f()\nfrom m import f\n", "f", pyF),
		one("all does not restrict", "from m import f\nf()\n", "f", pyF, "m.py", def+"__all__ = []\n"),
		pkg("dotted import", "import p.m\np.m.f()\n", "p.m.f", pf),
		pkg("dotted alias", "import p.m as q\nq.f()\n", "q.f", pf),
		pkg("two submodule imports", "import p.m\nimport p.n\np.m.f()\n", "p.m.f", pf, "p/n.py", ""),
		pkg("from package submodule", "from p import m\nm.f()\n", "m.f", pf),
		pkg("from dotted module", "from p.m import f\nf()\n", "f", pf),
		one("namespace package", "from p.m import f\nf()\n", "f", pf, "p/m.py", def),
		one("src root", "from p.m import f\nf()\n", "f", "src/p/m.py:1 function f", "src/p/__init__.py", "", "src/p/m.py", def),
		pkg("re-export", "from p import f\nf()\n", "f", pf, "p/__init__.py", "from .m import f\n"),
		pkg("re-export through module attribute", "import p\np.f()\n", "p.f", pf, "p/__init__.py", "from p.m import f\n"),
		pkg("submodule re-export", "import p\np.m.f()\n", "p.m.f", pf, "p/__init__.py", "from . import m\n"),
		{name: "relative", from: "p/a.py", files: goFiles{"p/__init__.py": "", "p/m.py": def, "p/a.py": "from .m import f\nfrom . import m\nf()\nm.f()\n"}, want: map[string]string{"f": pf, "m.f": pf}},
		{name: "relative parent", from: "p/s/a.py", files: goFiles{"p/m.py": def, "p/s/a.py": "from ..m import f\nf()\n"}, want: map[string]string{"f": pf}},
		{name: "relative beyond top", from: "p/a.py", files: goFiles{"m.py": def, "p/a.py": "from ..m import f\nf()\n"}, want: map[string]string{"f": ""}},
		{name: "relative without package", files: pyWith("from .m import f\nf()\n"), want: map[string]string{"f": ""}},

		one("before import", "f()\nfrom m import f\n", "f", ""),
		one("rebound import", "from m import f\nf = 1\nf()\n", "f", ""),
		one("conditional import", "if x:\n    from m import f\nf()\n", "f", ""),
		one("try import", "try:\n    from m import f\nexcept ImportError:\n    f = None\nf()\n", "f", ""),
		one("parameter shadows module", "import m\ndef g(m):\n    m.f()\n", "m.f", ""),
		one("calling a module", "import m\nm()\n", "m", ""),
		one("missing attribute", "import m\nm.g()\n", "m.g", ""),
		one("deep attribute", "import m\nm.f.g()\n", "m.f.g", ""),
		one("redefined in module", "from m import f\nf()\n", "f", "", "m.py", def+def),
		one("conditional in module", "from m import f\nf()\n", "f", "", "m.py", "if x:\n    def f():\n        pass\n"),
		one("decorated in module", "from m import f\nf()\n", "f", "", "m.py", "@d\n"+def),
		one("module star", "from m import f\nf()\n", "f", "", "m.py", def+"from x import *\n"),
		one("module getattr", "from m import f\nf()\n", "f", "", "m.py", def+"def __getattr__(n):\n    pass\n"),
		one("module syntax error", "from m import f\nf()\n", "f", "", "m.py", def+"def (:\n"),
		one("module globals", "from m import f\nf()\n", "f", "", "m.py", def+"globals().update(x)\n"),
		one("module global rebinding", "from m import f\nf()\n", "f", "", "m.py", def+"def g():\n    global f\n    f = 1\n"),
		one("non-package re-export", "from n import f\nf()\n", "f", "", "n.py", "from m import f\n"),
		one("patched here", "import m\nm.f = g\nm.f()\n", "m.f", ""),
		one("patched elsewhere", "from m import f\nf()\n", "f", "", "t.py", "import m\nm.f = g\n"),
		one("setattr elsewhere", "from m import f\nf()\n", "f", "", "t.py", "def t(mp):\n    mp.setattr('m.f', g)\n"),
		one("dynamic setattr on module", "from m import f\nf()\n", "f", "", "t.py", "import m\nsetattr(m, name, g)\n"),
		{name: "dynamic setattr on object", files: pyWith("from m import f\nf()\n", "t.py", "def t(o):\n    setattr(o, name, g)\n"), want: map[string]string{"f": pyF}},
		one("self attribute is not a patch", "from m import f\nf()\n", "f", pyF, "t.py", "class C:\n    def g(self):\n        self.f = 1\n"),
		pkg("relative stdlib name", "from p import g\ng()\n", "g", "p/logging.py:1 function g",
			"p/__init__.py", "from .logging import g\n", "p/logging.py", "def g():\n    pass\n"),
		one("class body import", "class C:\n    from m import f\n    f()\n", "f", ""),
		one("local import before use only", "def g():\n    f()\n    from m import f\n", "f", ""),
		one("global import in function", "from m import f\ndef g():\n    global f\n    from x import f\nf()\n", "f", ""),
		pkg("aliased submodule rebound", "import p.m as q\nq.f()\n", "q.f", "", "p/__init__.py", "m = other\n"),
		one("stdlib", "from logging import f\nf()\n", "f", "", "logging.py", def),
		one("stdlib package", "import os.path\nos.path.f()\n", "os.path.f", "", "os/path.py", def),
		one("stub ignored", "from m import f\nf()\n", "f", pyF, "m.pyi", def),
		one("stub only", "from s import f\nf()\n", "f", "", "s.pyi", def),
		one("module and package", "from m import f\nf()\n", "f", "", "m/__init__.py", def),
		one("both roots", "from m import f\nf()\n", "f", "", "src/m.py", def),
		one("unknown root", "from m import f\nf()\n", "f", "", "m.py", "", "lib/m.py", def),
		{name: "script sibling", from: "tools/a.py", files: goFiles{"tools/a.py": "from m import f\nf()\n", "tools/m.py": def, "m.py": def}, want: map[string]string{"f": ""}},
		pkg("submodule and attribute", "from p import m\nm.f()\n", "m.f", "", "p/__init__.py", "m = other\n"),
		pkg("submodule and re-exported function", "from p import m\nm()\n", "m", "", "p/__init__.py", "from .m import m\n", "p/m.py", "def m():\n    pass\n"),
		pkg("unimported submodule", "import p\np.m.f()\n", "p.m.f", ""),
		pkg("submodule imported later", "def g():\n    pass\nimport p\np.m.f()\nimport p.m\n", "p.m.f", ""),
		pkg("broken package init", "from p.m import f\nf()\n", "f", "", "p/__init__.py", "def (:\n"),
		pkg("cycle", "from p import g\ng()\n", "g", "", "p/__init__.py", "from p import g\n"),
	}
	runPyCases(t, cases)
}

func TestResolvePythonKeepsOccurrencesAndRefreshes(t *testing.T) {
	repository := fstest.MapFS{
		"main.py": {Data: []byte("from m import f\ndef g():\n    f()\n")},
		"m.py":    {Data: []byte("def f():\n    pass\n")},
	}
	cache := codeintel.NewRepositoryIndex(repository)
	check := func(want string) {
		t.Helper()
		index, err := cache.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		calls := index.Calls("g")
		if len(calls) != 1 {
			t.Fatalf("calls %v", calls)
		}
		ref := calls[0]
		if got := fmt.Sprintf("%s:%d:%d %s %s", ref.Path, ref.Line, ref.Column, ref.Kind, ref.Name); got != "main.py:3:5 call f" {
			t.Fatal(got)
		}
		if got := goDestinations(calls, "main.py", "call")[0]; got != want {
			t.Fatalf("destination %q; want %q", got, want)
		}
		if want != "" {
			if symbols := index.Symbols("f"); !slices.Contains(symbols, *ref.Target) {
				t.Fatalf("target %v is not one of %v", *ref.Target, symbols)
			}
		}
	}
	check(pyF)
	repository["patch.py"] = &fstest.MapFile{Data: []byte("import m\nm.f = None\n")}
	check("")
	delete(repository, "patch.py")
	check(pyF)
	repository["m.py"] = &fstest.MapFile{Data: []byte("\ndef f():\n    pass\n")}
	check("m.py:2 function f")
	delete(repository, "m.py")
	check("")
}

// A long re-export chain read by many calls must not be followed once per call.
func TestResolvePythonManyUses(t *testing.T) {
	files := goFiles{"main.py": "from p0 import f\n" + strings.Repeat("f()\n", 20000),
		"p24/__init__.py": "def f():\n    pass\n"}
	for i := range 24 {
		files[fmt.Sprintf("p%d/__init__.py", i)] = fmt.Sprintf("from p%d import f\n", i+1)
	}
	runPyCases(t, []pyCase{{name: "chain", files: files, want: map[string]string{"f": "p24/__init__.py:1 function f"}}})
}
