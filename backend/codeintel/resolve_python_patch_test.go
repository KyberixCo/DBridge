//go:build gotreesitter_no_copyleft

package codeintel_test

import "testing"

func TestResolvePythonIndirectPatching(t *testing.T) {
	const local = "main.py:1 function f"
	unresolved := func(name, code, call string) pyCase {
		return pyCase{name: name, files: pyWith("import m\n" + code + "m.f()\n"), want: map[string]string{call: ""}}
	}
	same := func(name, code, want string) pyCase {
		return pyCase{name: name, files: goFiles{"main.py": "def f():\n    pass\n" + code}, want: map[string]string{"f": want}}
	}
	method := func(name, code string) pyCase {
		return pyMain(name, "    def r(self, g):\n        "+code+"\n        self.m()\n", map[string]string{"self.m": ""})
	}
	runPyCases(t, []pyCase{
		unresolved("dunder setattr", "m.__setattr__('f', g)\n", "m.f"),
		unresolved("object dunder setattr", "object.__setattr__(m, 'f', g)\n", "m.f"),
		unresolved("dunder delattr", "m.__delattr__('f')\n", "m.f"),
		unresolved("dynamic dunder setattr", "m.__setattr__(name, g)\n", "m.f"),
		method("object setattr on self", "object.__setattr__(self, 'm', g)"),
		method("self dunder setattr", "self.__setattr__('m', g)"),
		method("super dunder setattr", "super().__setattr__('m', g)"),
		method("dynamic self dunder setattr", "self.__setattr__(g, g)"),

		unresolved("setattr alias", "s = setattr\ns(m, 'f', g)\n", "m.f"),
		unresolved("delattr alias dynamic", "s = delattr\ns(m, name)\n", "m.f"),

		same("walrus in class lambda", "class C:\n    k = lambda: ((f := g), f())\n", ""),
		same("walrus in comprehension in class lambda", "class C:\n    k = lambda: ([(f := g) for _ in y], f())\n", ""),
		same("walrus in lambda stays there", "k = lambda: (f := g)\nf()\n", local),

		{name: "builtin defined later", files: goFiles{"main.py": "def h():\n    print('x')\nh()\ndef print(*a):\n    pass\n"}, want: map[string]string{"print": ""}},
		{name: "builtin imported later", files: goFiles{"main.py": "def h():\n    len(x)\nfrom m import len\n", "m.py": "def len():\n    pass\n"}, want: map[string]string{"len": ""}},
		{name: "builtin defined earlier", files: goFiles{"main.py": "def print():\n    pass\ndef h():\n    print()\n"}, want: map[string]string{"print": "main.py:1 function print"}},

		unresolved("comment in setattr", "setattr(  # c\n    m, 'f', g)\n", "m.f"),
		unresolved("comment before name", "setattr(m,  # c\n    'f', g)\n", "m.f"),
		pyMain("comment in isinstance", "def g(x: C):\n    if isinstance(  # c\n            x, D):\n        x.m()\n", map[string]string{"x.m": ""}),
		pyMain("comment in type", "def g(x: C):\n    if type(  # c\n            x) is D:\n        x.m()\n", map[string]string{"x.m": ""}),
		pyMain("comment in parameters", "    def r(  # c\n            self):\n        self.m()\n", map[string]string{"self.m": pyM}),
		pyMain("comment in decorator", "    @(  # c\n        staticmethod)\n    def t():\n        pass\nC.t()\n", map[string]string{"C.t": ""}),

		pyMain("new assigned", "C.__new__ = other\nC()\nx = C()\nx.m()\n", map[string]string{"C": "", "x.m": ""}),
		{name: "new assigned elsewhere", files: goFiles{"main.py": "from m import C\nC()\n", "m.py": pyStore, "t.py": "from m import C\nC.__new__ = other\n"}, want: map[string]string{"C": ""}},
		pyMain("new set by name", "setattr(C, '__new__', other)\nC()\n", map[string]string{"C": ""}),
	})
}
