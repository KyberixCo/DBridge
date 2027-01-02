//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

// pyStore declares class C with one instance, static and class method.
const pyStore = `class C:
    def m(self):
        pass
    @staticmethod
    def s():
        pass
    @classmethod
    def k(cls):
        pass
`

const (
	pyC = "main.py:1 class C"
	pyM = "main.py:2 function m"
	pyS = "main.py:5 function s"
	pyK = "main.py:8 function k"
)

func pyMain(name, code string, want map[string]string) pyCase {
	return pyCase{name: name, files: goFiles{"main.py": pyStore + code}, want: want}
}

func TestResolvePythonClasses(t *testing.T) {
	imported := func(name, code string, want map[string]string, extra ...string) pyCase {
		files := goFiles{"main.py": code, "m.py": pyStore}
		for i := 0; i+1 < len(extra); i += 2 {
			files[extra[i]] = extra[i+1]
		}
		return pyCase{name: name, files: files, want: want}
	}
	const mC, mM, mS = "m.py:1 class C", "m.py:2 function m", "m.py:5 function s"
	runPyCases(t, []pyCase{
		pyMain("constructor and class access", "C()\nC.m(o)\nC.s()\nC.k()\n", map[string]string{"C": pyC, "C.m": pyM, "C.s": pyS, "C.k": pyK}),
		pyMain("self", "    def r(self):\n        self.m()\n        self.s()\n        self.k()\n        g = lambda: self.m()\n", map[string]string{"self.m": pyM, "self.s": pyS, "self.k": pyK}),
		pyMain("cls", "    @classmethod\n    def r(cls):\n        cls.k()\n", map[string]string{"cls.k": pyK}),
		pyMain("self in property", "    @property\n    def p(self):\n        self.m()\n", map[string]string{"self.m": pyM}),
		imported("from import", "from m import C\nC()\nC.s()\n", map[string]string{"C": mC, "C.s": mS}),
		imported("module import", "import m\nm.C()\nm.C.s()\n", map[string]string{"m.C": mC, "m.C.s": mS}),
		imported("re-export", "from p import C\nC()\n", map[string]string{"C": mC}, "p/__init__.py", "from m import C\n"),
		imported("annotated parameter", "from m import C\ndef g(x: C):\n    x.m()\n    x.s()\n", map[string]string{"x.m": mM, "x.s": mS}),
		imported("dotted annotation", "import m\ndef g(x: m.C):\n    x.m()\n", map[string]string{"x.m": mM}),
		imported("constructed local", "from m import C\ndef g():\n    x = C()\n    x.m()\n", map[string]string{"x.m": mM}),
		imported("constructed module variable", "import m\nx = m.C()\nx.m()\ndef g():\n    x.m()\n", map[string]string{"x.m": mM}),
		imported("annotated variable", "from m import C\ndef g():\n    x: C = make()\n    x.m()\n", map[string]string{"x.m": mM}),
		pyMain("plain base", "class D(C):\n    def n(self):\n        self.n()\nD()\n", map[string]string{"D": "main.py:10 class D", "self.n": "main.py:11 function n"}),
		pyMain("object and exception bases", "class D(object):\n    pass\nclass E(ValueError):\n    pass\nD()\nE()\n", map[string]string{"D": "main.py:10 class D", "E": "main.py:12 class E"}),

		pyMain("inherited", "class D(C):\n    def n(self):\n        self.m()\nD.s()\n", map[string]string{"self.m": "", "D.s": ""}),
		pyMain("unknown base", "from x import B\nclass D(B):\n    def n(self):\n        self.n()\nD()\n", map[string]string{"D": "", "self.n": ""}),
		pyMain("generic base", "class D(Generic[T]):\n    pass\nD()\n", map[string]string{"D": ""}),
		pyMain("metaclass", "class D(metaclass=M):\n    def n(self):\n        self.n()\nD()\n", map[string]string{"D": "", "self.n": ""}),
		pyMain("inherited metaclass", "class B(metaclass=M):\n    pass\nclass D(B):\n    pass\nD()\n", map[string]string{"D": ""}),
		pyMain("class decorator", "@dataclass\nclass D:\n    def n(self):\n        self.n()\nD()\nD.n()\n", map[string]string{"D": "", "self.n": "", "D.n": ""}),
		pyMain("base cycle", "class D(E):\n    pass\nclass E(D):\n    pass\nD()\n", map[string]string{"D": ""}),
		pyMain("new", "class D:\n    def __new__(cls):\n        return C()\n    def n(self):\n        pass\nD()\nx = D()\nx.n()\n", map[string]string{"D": "", "x.n": ""}),
		pyMain("inherited new", "class B:\n    def __new__(cls):\n        return 1\nclass D(B):\n    pass\nD()\n", map[string]string{"D": ""}),
		pyMain("getattr", "class D:\n    def __getattr__(self, n):\n        pass\n    def n(self):\n        self.n()\nD.n()\n", map[string]string{"self.n": "", "D.n": ""}),
		pyMain("getattribute", "class D:\n    __getattribute__ = hook\n    def n(self):\n        self.n()\n", map[string]string{"self.n": ""}),
		pyMain("init subclass", "class B:\n    def __init_subclass__(cls):\n        pass\nclass D(B):\n    def n(self):\n        self.n()\n", map[string]string{"self.n": ""}),
		pyMain("reassigned in class body", "    m = other\nC.m()\n", map[string]string{"C.m": ""}),
		pyMain("assigned through self", "    def r(self):\n        self.m = other\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("assigned through cls", "    @classmethod\n    def r(cls):\n        cls.k = other\nC.k()\n", map[string]string{"C.k": ""}),
		pyMain("assigned in base", "class B:\n    def __init__(self):\n        self.n = 1\nclass D(B):\n    def n(self):\n        pass\nD.n()\n", map[string]string{"D.n": ""}),
		pyMain("assigned through class", "C.m = other\nC.m()\n", map[string]string{"C.m": ""}),
		pyMain("assigned through foreign cls", "def patch(cls):\n    cls.m = other\nC.m()\n", map[string]string{"C.m": ""}),
		pyMain("setattr literal self", "    def r(self):\n        setattr(self, 'm', other)\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("setattr dynamic self", "    def r(self, n):\n        setattr(self, n, other)\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("setattr dynamic class", "setattr(C, name, other)\nC.m()\n", map[string]string{"C.m": ""}),
		imported("setattr dynamic imported class", "from m import C\nC.m()\n", map[string]string{"C.m": ""}, "t.py", "from m import C\nsetattr(C, name, v)\n"),
		pyMain("property", "    @property\n    def p(self):\n        pass\nC.p()\n", map[string]string{"C.p": ""}),
		pyMain("other decorator", "    @wrap\n    def w(self):\n        self.w()\n", map[string]string{"self.w": ""}),
		pyMain("stacked decorator", "    @wrap\n    @staticmethod\n    def w():\n        pass\nC.w()\n", map[string]string{"C.w": ""}),
		pyMain("rebound staticmethod", "class D:\n    staticmethod = wrap\n    @staticmethod\n    def w():\n        pass\nD.w()\n", map[string]string{"D.w": ""}),
		pyMain("duplicate method", "    def m(self):\n        pass\nC.m()\n", map[string]string{"C.m": ""}),
		pyMain("conditional method", "class D:\n    if x:\n        def n(self):\n            pass\nD.n()\n", map[string]string{"D.n": ""}),
		pyMain("conditional class", "if x:\n    class D:\n        def n(self):\n            self.n()\n    D()\n", map[string]string{"D": "", "self.n": ""}),
		pyMain("nested class", "    class I:\n        def n(self):\n            self.n()\nC.I()\n", map[string]string{"self.n": "", "C.I": ""}),
		pyMain("local class", "def g():\n    class D:\n        pass\n    D()\n", map[string]string{"D": ""}),
		pyMain("class and function", "def C():\n    pass\nC()\nC.m()\n", map[string]string{"C": "", "C.m": ""}),
		pyMain("rebound class", "C = wrap(C)\nC()\n", map[string]string{"C": ""}),
		pyMain("self rebound", "    def r(self):\n        self = other\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("self not first", "    def r(a, self):\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("staticmethod first parameter", "    @staticmethod\n    def r(self):\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("self shadowed", "    def r(self):\n        def g(self):\n            self.m()\n", map[string]string{"self.m": ""}),
		pyMain("self nonlocal rebinding", "    def r(self):\n        def g():\n            nonlocal self\n            self = other\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("self outside class", "def r(self):\n    self.m()\n", map[string]string{"self.m": ""}),
		pyMain("isinstance self", "    def r(self):\n        if isinstance(self, D):\n            self.m()\n", map[string]string{"self.m": ""}),
		pyMain("isinstance", "def g(x: C):\n    if isinstance(x, D):\n        x.m()\n", map[string]string{"x.m": ""}),
		pyMain("type comparison", "def g(x: C):\n    if type(x) is D:\n        x.m()\n", map[string]string{"x.m": ""}),
		pyMain("class comparison", "def g(x: C):\n    assert x.__class__ == D\n    x.m()\n", map[string]string{"x.m": ""}),
		pyMain("match narrowing", "def g(x: C):\n    match x:\n        case D():\n            x.m()\n", map[string]string{"x.m": ""}),
		pyMain("optional", "def g(x: Optional[C], y: C | None, z: 'C', w: list[C], v: C = None, *a: C, **kw: C):\n    x.m()\n    y.m()\n    z.m()\n    w.m()\n    v.m()\n    a.m()\n    kw.m()\n", map[string]string{"x.m": "", "y.m": "", "z.m": "", "w.m": "", "v.m": "", "a.m": "", "kw.m": ""}),
		pyMain("rebound parameter", "def g(x: C):\n    x = other\n    x.m()\n", map[string]string{"x.m": ""}),
		pyMain("rebound variable", "x = C()\nx = other\nx.m()\n", map[string]string{"x.m": ""}),
		pyMain("conditional variable", "if y:\n    x = C()\nx.m()\n", map[string]string{"x.m": ""}),
		pyMain("global rebinding", "x = C()\ndef g():\n    global x\n    x = 1\nx.m()\n", map[string]string{"x.m": ""}),
		pyMain("before binding", "def g():\n    x.m()\n    x = C()\n", map[string]string{"x.m": ""}),
		pyMain("constructed by function", "def F():\n    pass\nx = F()\nx.m()\nx()\ny = y()\ny.m()\n", map[string]string{"x.m": "", "x": "", "y.m": ""}),
		pyMain("setattr on variable", "x = C()\nsetattr(x, n, v)\nx.m()\n", map[string]string{"x.m": ""}),
		pyMain("instance attribute patch", "x = C()\nx.m = other\nx.m()\n", map[string]string{"x.m": ""}),
		pyMain("deep receiver", "    def r(self):\n        self.a.m()\n", map[string]string{"self.a.m": ""}),
		pyMain("class assignment", "    def r(self):\n        self.__class__ = D\n        self.m()\n", map[string]string{"self.m": ""}),
		pyMain("built by self method", "    def r(self):\n        y = self.build()\n        y.m()\n", map[string]string{"y.m": ""}),
		pyMain("built by variable method", "x = C()\ny = x.make()\ny.m()\ndef g(a: C):\n    z = a.make()\n    z.m()\n", map[string]string{"y.m": "", "z.m": ""}),
		pyMain("base read from variable", "x = C()\nclass D(x.B):\n    pass\nD()\n", map[string]string{"D": ""}),
		pyMain("built by class method", "y = C.k()\ny.m()\n", map[string]string{"y.m": ""}),
		{name: "stub", from: "main.pyi", files: goFiles{"main.pyi": pyStore + "C()\n"}, want: map[string]string{"C": ""}},
	})
}

func TestResolvePythonTypeUses(t *testing.T) {
	const code = "import m\nfrom m import C\ndef g(x: C, y: m.C = None) -> C:\n    z: C = x\n    w: Optional[C]\n    v: 'C'\n    u: int\nclass D:\n    f: C\n"
	index, err := codeintel.Build(t.Context(), goFiles{"main.py": code, "m.py": pyStore, "s.pyi": "x: C\n", "b.py": "x: C\nif (:\n"}.mapFS())
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]string{
		"C":   {"m.py:1 class C", "m.py:1 class C", "m.py:1 class C", "m.py:1 class C"},
		"m.C": {"m.py:1 class C"},
		"int": {""},
	} {
		if got := goDestinations(index.References(name), "main.py", "type"); !slices.Equal(got, want) {
			t.Errorf("%s type destinations %q; want %q", name, got, want)
		}
	}
	for _, ref := range index.References("C") {
		if ref.Path != "main.py" {
			t.Errorf("unexpected occurrence in %s", ref.Path)
		}
	}
}

func TestResolvePythonTypeReadFromVariable(t *testing.T) {
	index, err := codeintel.Build(t.Context(), goFiles{"main.py": pyStore + "x = C()\ndef g(a: x.T):\n    pass\n"}.mapFS())
	if err != nil {
		t.Fatal(err)
	}
	if got := goDestinations(index.References("x.T"), "main.py", "type"); !slices.Equal(got, []string{""}) {
		t.Errorf("destinations %q", got)
	}
}

// Many methods and calls must not be searched linearly.
func TestResolvePythonManyMethods(t *testing.T) {
	var code strings.Builder
	code.WriteString("class B0:\n    pass\n")
	for i := 1; i < 24; i++ {
		fmt.Fprintf(&code, "class B%d(B%d):\n    pass\n", i, i-1)
	}
	code.WriteString("class C(B23):\n")
	for i := range 3000 {
		fmt.Fprintf(&code, "    def m%d(self):\n        self.m0()\n", i)
	}
	runPyCases(t, []pyCase{{name: "methods", files: goFiles{"main.py": code.String()}, want: map[string]string{"self.m0": "main.py:50 function m0"}}})
}
