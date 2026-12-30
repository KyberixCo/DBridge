//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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

// Wrappers, directory changes, rewritten command words and heredocs.
func TestResolveBashHidden(t *testing.T) {
	const orig = "f() { echo ORIG; }\n"
	var cases []shCase
	for name, code := range map[string]string{
		"time eval":         "time eval 'f(){ :; }'\n",
		"time flag eval":    "time -p eval x\n",
		"time end of flags": "time -- eval x\n",
		"time group":        "time { eval x; }\n",
		"time group unset":  "time -p { unset -f f; }\n",
		"time unset":        "time unset -f f\n",
		"time source":       "time . ./none.sh\n",
		"time assignment":   "time A=1 eval x\n",
		"negated time":      "! time eval x\n",
		"time negated":      "time ! eval x\n",
		"negated eval":      "! eval x\n",
		"coproc eval":       "coproc eval x\n",
		"command unset":     "command unset -f f\n",
		"builtin command":   "builtin command eval x\n",
		"time command":      "time command eval x\n",
		"ansi eval":         "$'eval' x\n",
		"ansi unset":        "$'unset' -f f\n",
		"split eval":        "ev\\\nal x\n",
		"split unset":       "un\\\nset -f f\n",
		"leading splice":    "\\\neval x\n",
		"later splice":      "x; \\\n eval y\n",
	} {
		cases = append(cases, shCase{name: name, files: goFiles{"main.sh": orig + code + "f\n"}, want: map[string]string{"f": ""}})
	}
	const local = "main.sh:1 function f"
	for name, code := range map[string]string{
		"time function":    "time f\n",
		"continued args":   "ls -a \\\n  -l\n",
		"query":            "command -v eval\n",
		"quoted heredoc":   "cat <<'E'\n`x`\nE\n",
		"timed subcommand": "time find . -name x\n",
	} {
		cases = append(cases, shCase{name: name, files: goFiles{"main.sh": orig + code + "f\n"}, want: map[string]string{"f": local}})
	}
	// ./x.sh must not mean the sibling once the directory may have changed.
	moved := func(name, main string, extra ...string) shCase {
		files := goFiles{"main.sh": main, "x.sh": orig, "sub/x.sh": orig}
		for i := 0; i+1 < len(extra); i += 2 {
			files[extra[i]] = extra[i+1]
		}
		return shCase{name: name, files: files, want: map[string]string{"f": ""}}
	}
	for name, main := range map[string]string{
		"builtin cd": "builtin cd sub\n. ./x.sh\nf\n",
		"command cd": "command cd sub\n. ./x.sh\nf\n",
		"time cd":    "time cd sub\n. ./x.sh\nf\n",
		"cd dirname": "cd sub\n. \"$(dirname \"$0\")/x.sh\"\nf\n",
		"cd source":  "cd sub\n. \"${BASH_SOURCE%/*}/x.sh\"\nf\n",
		"cd in body": "g() { cd sub; }\ng\n. \"${BASH_SOURCE%/*}/x.sh\"\nf\n",
	} {
		cases = append(cases, moved(name, main))
	}
	cases = append(cases,
		moved("sourced cd", ". ./c.sh\n. ./x.sh\nf\n", "c.sh", "cd sub\n"),
		moved("sourced function cd", ". ./c.sh\ngo\n. ./x.sh\nf\n", "c.sh", "go() { cd sub; }\n"),
		moved("sourced cd then dirname", ". \"$(dirname \"$0\")/c.sh\"\n. \"$(dirname \"$0\")/x.sh\"\nf\n", "c.sh", "cd sub\n"),
		moved("sourcer cd", "cd sub\n. ./lib.sh\n", "lib.sh", ". \"${BASH_SOURCE%/*}/x.sh\"\nf\n"),
	)
	cases[len(cases)-1].from = "lib.sh"
	cases = append(cases,
		shCase{name: "cd after source", files: goFiles{"main.sh": ". \"$(dirname \"$0\")/x.sh\"\ncd sub\nf\n", "x.sh": orig},
			want: map[string]string{"f": "x.sh:1 function f"}},
		shCase{name: "cd in substitution", files: goFiles{"main.sh": "d=$(cd a && pwd)\n. \"$(dirname \"$0\")/x.sh\"\nf\n", "x.sh": orig},
			want: map[string]string{"f": "x.sh:1 function f"}},
	)
	for name, word := range map[string]string{"command return": "command return 0", "builtin return": "builtin return 0"} {
		cases = append(cases, shCase{name: name, files: goFiles{"main.sh": ". ./lib.sh\nf\n", "lib.sh": word + "\n" + orig},
			want: map[string]string{"f": ""}})
	}
	// g runs from a heredoc before f exists.
	for name, heredoc := range map[string]string{
		"backticks":  "cat <<E\n`g`\nE\n",
		"tabbed":     "cat <<-E\n\t$(g) `g`\n\tE\n",
		"arithmetic": "cat <<E\n$(( $(g) + 1 ))\nE\n",
		"plain":      "cat <<E\n$(g)\nE\n",
	} {
		cases = append(cases, shCase{name: "heredoc " + name,
			files: goFiles{"main.sh": "g() { f; }\n" + heredoc + orig}, want: map[string]string{"f": ""}})
	}
	runShCases(t, cases)
}

// Files that all source each other stay fast. The deadline is far above the
// linear cost and far below the quadratic one.
func TestResolveBashMutualGroup(t *testing.T) {
	const size, names = 255, 400
	var all, defs, calls strings.Builder
	for n := range size {
		fmt.Fprintf(&all, ". ./m%d.sh\n", n)
	}
	for n := range names {
		fmt.Fprintf(&defs, "h%d() { :; }\n", n)
		fmt.Fprintf(&calls, "h%d\n", n)
	}
	files := goFiles{}
	for n := range size {
		files[fmt.Sprintf("m%d.sh", n)] = all.String() + calls.String()
	}
	last := fmt.Sprintf("m%d.sh", size-1)
	files[last] = defs.String() + files[last]
	// The first refresh fills the parse cache, so only resolution is timed.
	cache := codeintel.NewRepositoryIndex(files.mapFS())
	if _, err := cache.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	index, err := cache.Refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	refs := index.References("h7")
	if len(refs) != size || slices.ContainsFunc(refs, func(r codeintel.Reference) bool { return r.Target == nil }) {
		t.Fatalf("references: %d", len(refs))
	}
}
