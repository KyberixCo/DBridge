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

// Bash completion gate: one server and cache answer symbols, references and
// calls while the definitions behind them move, disappear and return.
func TestBashAcceptanceThroughStdio(t *testing.T) {
	const provider = "send() { :; }\necho() { :; }\n"
	fixtures := map[string]string{
		"main.sh": `. "$(dirname "$0")/lib.sh"
twice() { :; }
twice() { :; }
if x; then conditional() { :; }; fi
while x; do looped() { :; }; done
x && chained() { :; }
( subshelled() { :; } )
piped() { :; } | cat
background() { :; } &
{ compound() { :; }; }
outer() { nested() { :; }; }
removed() { :; }
unset -f removed
run() {
  send
  twice; conditional; looped; chained; subshelled; piped; background; compound; nested; removed
  cd /tmp; echo; ls; ./send; command send; builtin send; exec send; env send; sudo send; xargs send
  later
}
run
later() { :; }
send
`,
	}
	// One isolated group of files for each form that disables a whole group.
	groups := map[string]string{
		"evaled":    `eval "$x"`,
		"aliased":   `alias a=b`,
		"unsetting": `unset "$x"`,
		"trapped":   `trap 'f() { :; }' DEBUG`,
		"wrapped":   `builtin eval "$x"`,
		"redefined": `source() { :; }`,
		"broken":    "if x\nthen",
		"variable":  `. "$DIR/x.sh"`,
		"absolute":  `. /etc/profile`,
		"missing":   `. ./none.sh`,
		"bare":      `. ./env`,
		"hidden":    `. ./.env`,
		"vendored":  `. ./vendor/v.sh`,
		"moved":     "cd /tmp\n. ./lib.sh",
	}
	for name, line := range groups {
		fixtures[name+".sh"] = fmt.Sprintf("%[1]s_f() { :; }\n%[1]s_run() { %[1]s_f; }\n%[2]s\n", name, line)
	}
	fixtures["zero.sh"] = `. "$(dirname "$0")/lib.sh"` + "\nzero_run() { send; }\n"
	fixtures["zeroentry.sh"] = ". ./zero.sh\n"
	fixtures["env"] = ""
	// A file with an unidentified source may redefine a name after loading it.
	fixtures["shadowed.sh"] = "shadow() { :; }\nshadow_run() { shadow; }\n"
	fixtures["shadower.sh"] = `. "$x/shadowed.sh"` + "\nshadow() { :; }\n"

	server, root := newCodeTargetTestServer(t, fixtures)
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
			lib := filepath.Join(root, "lib.sh")
			if step.deleted {
				if err := os.Remove(lib); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(lib, []byte(strings.Repeat("\n", step.shift)+provider), 0o600); err != nil {
				t.Fatal(err)
			}
			sent := fmt.Sprintf("lib.sh:%d function send", 1+step.shift)
			if step.deleted {
				sent = ""
			}

			declarations := read(t, "code_symbols", "send")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "lib.sh" || declarations[0].Line != 1+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}

			// An empty entry is a form documented as unresolved. Without lib.sh
			// the source of main.sh is unidentified, so nothing there resolves.
			want := map[string]string{"send": sent}
			if !step.deleted {
				want["run"] = "main.sh:14 function run"
			}
			for _, name := range []string{
				"twice", "conditional", "looped", "chained", "subshelled", "piped", "background", "compound",
				"nested", "removed", "cd", "echo", "ls", "./send", "command", "builtin", "exec", "env", "sudo", "xargs", "later",
			} {
				want[name] = ""
			}
			seen := map[string]bool{}
			for _, call := range read(t, "code_calls", "run") {
				seen[call.Name] = true
				if expected, known := want[call.Name]; !known {
					t.Errorf("unexpected call %s", call.Name)
				} else if got := destination(call.Target); got != expected {
					t.Errorf("%s destination = %q; want %q", call.Name, got, expected)
				}
			}
			for name := range want {
				if !seen[name] && name != "run" {
					t.Errorf("call %s missing", name)
				}
			}
			references := read(t, "code_references", "send")
			if len(references) != 3 {
				t.Errorf("references = %+v; want 3", references)
			}
			for _, ref := range references {
				expected := sent
				if ref.Path == "zero.sh" {
					expected = ""
				}
				if got := destination(ref.Target); got != expected {
					t.Errorf("%s:%d destination = %q; want %q", ref.Path, ref.Line, got, expected)
				}
			}
			for group := range groups {
				calls := read(t, "code_calls", group+"_run")
				if len(calls) != 1 || calls[0].Target != nil {
					t.Errorf("%s calls = %+v; want unresolved", group, calls)
				}
			}
			if calls := read(t, "code_calls", "shadow_run"); len(calls) != 1 || calls[0].Target != nil {
				t.Errorf("shadowed calls = %+v; want unresolved", calls)
			}
		})
	}
}
