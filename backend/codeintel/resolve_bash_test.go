//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"oramcp/backend/codeintel"
)

// shCase expects every call occurrence of each name in main.sh, or in the file
// named by from, to have the destination; "" means unresolved.
type shCase struct {
	name  string
	from  string
	files goFiles
	want  map[string]string
}

func runShCases(t *testing.T, cases []shCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from := tc.from
			if from == "" {
				from = "main.sh"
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

const shDef = "f() { :; }\n"

// shWith is main.sh plus lib.sh, which defines f.
func shWith(main string, extra ...string) goFiles {
	files := goFiles{"main.sh": main, "lib.sh": shDef}
	for i := 0; i+1 < len(extra); i += 2 {
		files[extra[i]] = extra[i+1]
	}
	return files
}

func TestResolveBashSameFile(t *testing.T) {
	const local = "main.sh:1 function f"
	yes := func(name, code string) shCase {
		return shCase{name: name, files: goFiles{"main.sh": shDef + code}, want: map[string]string{"f": local}}
	}
	no := func(name, code string) shCase {
		return shCase{name: name, files: goFiles{"main.sh": shDef + code}, want: map[string]string{"f": ""}}
	}
	only := func(name, code, call, want string) shCase {
		return shCase{name: name, files: goFiles{"main.sh": code}, want: map[string]string{call: want}}
	}
	runShCases(t, []shCase{
		yes("top level", "f\n"),
		yes("arguments and assignments", "A=1 f x >out 2>&1\n"),
		yes("contexts", "f && f || f\n! f\n{ f; }\n(f)\nx=$(f)\nf | f\nf &\ncat <(f)\nif f; then f; fi\nwhile f; do f; done\ncase x in a) f;; esac\n"),
		yes("heredoc substitution", "cat <<E\n$(f)\nE\n"),
		yes("in function", "g() { f; }\ng\n"),
		yes("recursion", "g() { g; }\nf\n"),
		yes("unset variable only", "unset -v f\nf\n"),
		yes("quoting is not code", "echo 'eval f' \"alias f=x\" # unset -f f\nf\n"),
		yes("harmless builtins", "command -v ls\ntrap 'rm -f x' EXIT\ndeclare -f f\nexport -f f\nf\n"),
		only("later definition from body", "main() { f; }\nf() { :; }\nmain\n", "f", "main.sh:2 function f"),
		only("call before definition", "f\n"+shDef, "f", ""),
		only("body run before definition", "main() { f; }\nmain\nf() { :; }\n", "f", ""),
		only("body run indirectly", "a() { b; }\nb() { f; }\na\n"+shDef, "f", ""),
		only("body run by trap", "g() { f; }\ntrap g EXIT\n"+shDef, "f", ""),
		only("body run dynamically", "g() { f; }\n$x\n"+shDef, "f", ""),
		only("body run quoted", "g() { f; }\n\\g\n"+shDef, "f", ""),
		only("body run by substitution", "g() { f; }\nx=$(g)\n"+shDef, "f", ""),
		only("return before definition", "g() { f; }\n[ -n \"$x\" ] && return\n"+shDef, "f", ""),
		no("redefined", "f() { :; }\nf\n"),
		no("redefined later", "f\nf() { :; }\n"),
		no("redefined nested", "g() { f() { :; }; }\nf\n"),
		no("redefined conditionally", "if x; then f() { :; }; fi\nf\n"),
		only("if definition", "if x; then f() { :; }; fi\nf\n", "f", ""),
		only("loop definition", "while x; do f() { :; }; done\nf\n", "f", ""),
		only("and definition", "x && f() { :; }\nf\n", "f", ""),
		only("subshell definition", "( f() { :; } )\nf\n", "f", ""),
		only("pipeline definition", "f() { :; } | cat\nf\n", "f", ""),
		only("background definition", "f() { :; } &\nf\n", "f", ""),
		only("substitution definition", "x=$(f() { :; })\nf\n", "f", ""),
		only("nested definition", "g() { f() { :; }; f; }\ng\nf\n", "f", ""),
		no("unset function", "unset -f f\nf\n"),
		no("unset bare", "unset f\nf\n"),
		no("unset dynamic", "unset -f \"$x\"\nf\n"),
		no("eval", "eval \"$x\"\nf\n"),
		no("eval in function", "g() { eval \"$x\"; }\nf\n"),
		no("quoted eval", "\\eval x\nf\n"),
		no("builtin eval", "builtin eval x\nf\n"),
		no("command source", "command . ./x\nf\n"),
		no("alias", "alias f=g\nf\n"),
		no("trap code", "trap 'f() { :; }' DEBUG\nf\n"),
		no("syntax error", "f\nif x\nthen\n"),
		only("builtin name", "cd() { :; }\ncd\n", "cd", ""),
		only("keyword like", "time() { :; }\ntime x\n", "time", ""),
		only("external", "ls\n"+shDef, "ls", ""),
		only("path command", "./f\n", "./f", ""),
		only("command prefix", shDef+"command f\n", "command", ""),
		only("sudo", shDef+"sudo f\n", "sudo", ""),
	})
}

func TestResolveBashSource(t *testing.T) {
	const lib = "lib.sh:1 function f"
	f := func(want string) map[string]string { return map[string]string{"f": want} }
	yes := func(name string, files goFiles) shCase { return shCase{name: name, files: files, want: f(lib)} }
	no := func(name string, files goFiles) shCase { return shCase{name: name, files: files, want: f("")} }
	var cases []shCase
	for name, arg := range map[string]string{
		"literal": "lib.sh", "dot slash": "./lib.sh", "quoted": "'lib.sh'", "double quoted": "\"lib.sh\"",
		"dirname zero":    "\"$(dirname \"$0\")/lib.sh\"",
		"dirname source":  "\"$(dirname \"${BASH_SOURCE[0]}\")/lib.sh\"",
		"suffix removal":  "${BASH_SOURCE%/*}/lib.sh",
		"indexed removal": "\"${BASH_SOURCE[0]%/*}/lib.sh\"",
	} {
		cases = append(cases, yes(name, shWith("source "+arg+"\nf\n")), yes("dot "+name, shWith(". "+arg+"\nf\n")))
	}
	for name, arg := range map[string]string{
		"variable": "\"$DIR/lib.sh\"", "absolute": "/etc/lib.sh", "outside": "../lib.sh", "missing": "other.sh",
		"glob": "lib.*", "home": "~/lib.sh", "process": "<(gen)", "no extension": "lib", "hidden": ".env",
		"substitution": "\"$(pwd)/lib.sh\"", "vendor": "vendor/lib.sh",
	} {
		cases = append(cases, no("source "+name, shWith(shDef+"source "+arg+"\nf\n")))
	}
	cases = append(cases,
		yes("from subdirectory", goFiles{"main.sh": ". sub/a.sh\nf\n", "sub/a.sh": ". ../lib.sh\n", "lib.sh": shDef}),
		yes("chain", shWith(". a.sh\nf\n", "a.sh", ". lib.sh\n")),
		yes("cycle", goFiles{"main.sh": ". lib.sh\nf\n", "lib.sh": shDef + ". main.sh\n"}),
		yes("body before definition loaded", shWith("g() { f; }\n. lib.sh\ng\n")),
		yes("body after source", shWith(". lib.sh\ng() { f; }\ng\n")),
		yes("redirected", shWith(". lib.sh 2>/dev/null\nf\n")),
		no("call before source", shWith("f\n. lib.sh\n")),
		no("body run before source", shWith("g() { f; }\ng\n. lib.sh\n")),
		no("conditional source", shWith("if x; then . lib.sh; fi\nf\n")),
		no("and source", shWith("x && . lib.sh\nf\n")),
		no("source in function", shWith("g() { . lib.sh; }\ng\nf\n")),
		no("source in subshell", shWith("(. lib.sh)\nf\n")),
		no("background source", shWith(". lib.sh &\nf\n")),
		no("conditional chain", shWith(". a.sh\nf\n", "a.sh", "x && . lib.sh\n")),
		no("overridden after", shWith(". lib.sh\nf() { :; }\nf\n")),
		no("overridden by sibling", shWith(". lib.sh\n. b.sh\nf\n", "b.sh", shDef)),
		no("sibling unsets", shWith(". lib.sh\n. b.sh\nf\n", "b.sh", "unset -f f\n")),
		no("sibling evals", shWith(". lib.sh\n. b.sh\nf\n", "b.sh", "eval \"$x\"\n")),
		no("sibling broken", shWith(". lib.sh\n. b.sh\nf\n", "b.sh", "if x\nthen\n")),
		no("sibling dynamic source", shWith(". lib.sh\n. b.sh\nf\n", "b.sh", ". \"$x\"\n")),
		no("dynamic source later", shWith(". lib.sh\nf\n. \"$x\"\n")),
		no("cd before literal", shWith("cd /tmp\n. lib.sh\nf\n")),
		no("definition after return", shWith(". lib.sh\nf\n", "lib.sh", "[ -n \"$x\" ] && return\n"+shDef)),
		no("override through entry", goFiles{"main.sh": ". lib.sh\nf\n", "lib.sh": shDef, "other.sh": ". main.sh\n" + shDef}),
	)
	runShCases(t, cases)

	runShCases(t, []shCase{
		{name: "root differs from directory", from: "sub/main.sh",
			files: goFiles{"sub/main.sh": ". lib.sh\nf\n", "sub/lib.sh": shDef, "lib.sh": shDef}, want: f("")},
		{name: "root only", from: "sub/main.sh",
			files: goFiles{"sub/main.sh": ". lib.sh\nf\n", "lib.sh": shDef}, want: f(lib)},
		{name: "zero in sourced file", from: "a.sh", files: goFiles{"main.sh": ". a.sh\n",
			"a.sh": ". \"$(dirname \"$0\")/lib.sh\"\nf\n", "lib.sh": shDef}, want: f("")},
		{name: "entry redefines for body", from: "lib.sh", files: goFiles{"main.sh": ". lib.sh\nh() { :; }\ng\n",
			"lib.sh": "h() { :; }\ng() { h; }\n"}, want: map[string]string{"h": ""}},
		{name: "lib body without entry override", from: "lib.sh", files: goFiles{"main.sh": ". lib.sh\ng\n",
			"lib.sh": "h() { :; }\ng() { h; }\n"}, want: map[string]string{"h": "lib.sh:1 function h"}},
		{name: "lib body calls entry function", from: "lib.sh", files: goFiles{"main.sh": "h() { :; }\n. lib.sh\ng\n",
			"lib.sh": "g() { h; }\n"}, want: map[string]string{"h": ""}},
		{name: "unknown sourcer may redefine", from: "lib.sh", files: goFiles{"main.sh": ". \"$x/lib.sh\"\nh() { :; }\ng\n",
			"lib.sh": "h() { :; }\ng() { h; }\n"}, want: map[string]string{"h": ""}},
		{name: "separate entries", files: goFiles{"main.sh": ". lib.sh\nu() { :; }\nu\n", "b.sh": ". lib.sh\nu() { :; }\nu\n",
			"lib.sh": shDef}, want: map[string]string{"u": "main.sh:2 function u"}},
	})
}

// A long source chain and many calls stay linear.
func TestResolveBashLargeGraph(t *testing.T) {
	files := goFiles{"main.sh": shDef + strings.Repeat("f\n", 20000)}
	for n := range 3000 {
		files[fmt.Sprintf("c%d.sh", n)] = fmt.Sprintf(". c%d.sh\nh%d() { :; }\nh%d\n", n+1, n, n)
	}
	index, err := codeintel.Build(t.Context(), files.mapFS())
	if err != nil {
		t.Fatal(err)
	}
	if got := index.References("f"); len(got) != 20000 || got[0].Target == nil {
		t.Fatalf("references: %d", len(got))
	}
}

func TestResolveBashRefresh(t *testing.T) {
	files := shWith(". lib.sh\nf\n").mapFS()
	cache := codeintel.NewRepositoryIndex(files)
	for _, step := range []struct{ lib, want string }{
		{shDef, "lib.sh:1 function f"},
		{"\n" + shDef, "lib.sh:2 function f"},
		{shDef + "eval x\n", ""},
		{shDef, "lib.sh:1 function f"},
	} {
		files["lib.sh"] = goFiles{"lib.sh": step.lib}.mapFS()["lib.sh"]
		index, err := cache.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := goDestinations(index.References("f"), "main.sh", "call"); len(got) != 1 || got[0] != step.want {
			t.Fatalf("destinations %q; want %q", got, step.want)
		}
	}
}
