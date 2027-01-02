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

// PowerShell completion gate: one server and cache answer symbols, references
// and calls while the definitions behind them move, disappear and return.
func TestPowerShellAcceptanceThroughStdio(t *testing.T) {
	const provider = "function Send-It {}\nfunction ls {}\n"
	const module = "function Get-Part {}\nfunction Get-Hidden {}\nExport-ModuleMember -Function Get-Part\n"
	fixtures := map[string]string{
		"m.psm1": module,
		"main.ps1": `. $PSScriptRoot\lib.ps1
Import-Module "$PSScriptRoot\m.psm1"
function twice {}
function TWICE {}
if ($x) { function conditional {} }
foreach ($i in $x) { function looped {} }
try { function tried {} } catch {}
& { function blocked {} }
function outer { function nested {} }
workflow flow {}
function global:scoped {}
function script:scripted {}
function aliased {}
Set-Alias aliased Get-Date
function run {
  SEND-IT
  get-part
  Get-Hidden; twice; conditional; looped; tried; blocked; nested; flow; scoped; scripted; aliased
  ls; git; Get-Date
  later
}
run
function later {}
send-it
`,
	}
	// One isolated group of files for each form that disables a whole group.
	groups := map[string]string{
		"evaled":     `Invoke-Expression $x`,
		"iexed":      `iex $x`,
		"drive":      `Remove-Item function:\zz`,
		"variabled":  `$function:zz = {}`,
		"setitem":    `Set-Item -Path Function:\zz -Value {}`,
		"created":    `. ([scriptblock]::Create($x))`,
		"computed":   `. $x`,
		"joined":     `. (Join-Path $PSScriptRoot 'lib.ps1')`,
		"absolute":   `. C:\x.ps1`,
		"missing":    `. .\none.ps1`,
		"moved":      "cd x\n. .\\lib.ps1",
		"modulevar":  `Import-Module $x`,
		"unaliased":  `Set-Alias $x y`,
		"unquoted":   `. $PSScriptRoot/lib.ps1`,
		"broken":     `if (`,
		"moduleless": `Remove-Module zz`,
		"newmodule":  `New-Module -ScriptBlock {}`,
		"imported":   `Import-Alias a.csv`,
		"aliasdrive": `Set-Item alias:zz x`,
		"built":      `$s = [scriptblock]::Create($x)`,
		"session":    `$ExecutionContext.SessionState.PSVariable`,
		"rooted":     `$PSScriptRoot = $x`,
		"bare":       `. lib.ps1`,
		"hidden":     `. .\.hidden.ps1`,
		"vendored":   `. .\vendor\v.ps1`,
		"switched":   `switch ($x) { 1 { } default { } }`,
		"method":     `$a.ForEach({ })`,
		"rootedarg":  `Import-Module $PSScriptRoot\m.psm1`,
	}
	for name, line := range groups {
		fixtures[name+".ps1"] = fmt.Sprintf("function %[1]s_f {}\nfunction %[1]s_run { %[1]s_f }\n%[2]s\n", name, line)
	}
	// Each of these single calls has an otherwise valid definition out of reach.
	unreached := map[string]string{
		"member":   "function member_f {}\nclass K { [void] M() { member_f } }\n",
		"flowed":   "function flowed_f {}\nworkflow w { flowed_f }\n",
		"keyword":  "function sort {}\nsort\n",
		"attrib":   "function attrib_f {}\nfunction g { [Alias('attrib_f')] param() }\nattrib_f\n",
		"newalias": "function newalias_f {}\nNew-Alias newalias_f x\nnewalias_f\n",
		"sal":      "function sal_f {}\nsal sal_f x\nsal_f\n",
		"nal":      "function nal_f {}\nnal nal_f x\nnal_f\n",
		"caught":   "try {} catch { function caught_f {} }\ncaught_f\n",
		"ordered":  "ordered_f\nfunction ordered_f {}\n",
	}
	for name, block := range map[string]string{
		"jobbed":   "Start-Job { NAME_f }",
		"threaded": "Start-ThreadJob { NAME_f }",
		"initial":  "Start-Job -InitializationScript { NAME_f }",
		"parallel": "1 | ForEach-Object -Parallel { NAME_f }",
		"remote":   "Invoke-Command -Comp x { NAME_f }",
		"hosted":   "pwsh -Command { NAME_f }",
		"evented":  "Register-EngineEvent x -Action { NAME_f }",
		"closed":   "$s = { NAME_f }.GetNewClosure()",
		"held":     "$s = { NAME_f }",
		"stopped":  "cmd --%\nSet-Alias NAME_f x\nNAME_f",
	} {
		unreached[name] = strings.ReplaceAll("function NAME_f {}\n"+block+"\n", "NAME", name)
	}
	unreachedCalls := map[string]string{"keyword": "sort", "member": "member_f", "flowed": "flowed_f"}
	for name, body := range unreached {
		fixtures["u_"+name+".ps1"] = body
	}
	// Module forms documented as unresolved; each calls its own exported name.
	modules := map[string]struct{ module, statement string }{
		"prefixed":    {"", `Import-Module .\NAME.psm1 -Prefix X`},
		"filtered":    {"", `Import-Module .\NAME.psm1 -Function NAME_part`},
		"byname":      {"", `Import-Module NAME`},
		"manifest":    {"", `Import-Module .\NAME.psd1`},
		"several":     {"", `Import-Module .\NAME.psm1, .\m.psm1`},
		"using":       {"", `using module .\NAME.psm1`},
		"required":    {"", `#requires -Modules NAME`},
		"alongside":   {"", "Import-Module .\\NAME.psm1\nImport-Module Other"},
		"dynexport":   {"Export-ModuleMember -Function $names", `Import-Module .\NAME.psm1`},
		"conditional": {"if ($x) { Export-ModuleMember -Function NAME_part }", `Import-Module .\NAME.psm1`},
		"partial":     {"Export-ModuleMember -Function NAME*", `Import-Module .\NAME.psm1`},
		"nested":      {"", `Import-Module .\outernested.psm1`},
		"stringed":    {"", `& '.\NAME.psm1'`},
	}
	fixtures["outernested.psm1"] = `Import-Module "$PSScriptRoot\nested.psm1"`
	for name, form := range modules {
		fixtures[name+".psm1"] = strings.ReplaceAll("function NAME_part {}\n"+form.module+"\n", "NAME", name)
		fixtures[name+".ps1"] = strings.ReplaceAll(form.statement+"\nfunction NAME_use { NAME_part }\n", "NAME", name)
	}
	// A file with an unidentified source may redefine a name after loading it.
	fixtures["shadowed.ps1"] = "function shadow {}\nfunction shadow_run { shadow }\n"
	fixtures["shadower.ps1"] = ". \"$x\\shadowed.ps1\"\nfunction shadow {}\n"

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
			lib := filepath.Join(root, "lib.ps1")
			if step.deleted {
				if err := os.Remove(lib); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(lib, []byte(strings.Repeat("\n", step.shift)+provider), 0o600); err != nil {
				t.Fatal(err)
			}
			sent := fmt.Sprintf("lib.ps1:%d function Send-It", 1+step.shift)
			if step.deleted {
				sent = ""
			}

			declarations := read(t, "code_symbols", "Send-It")
			if step.deleted {
				if len(declarations) != 0 {
					t.Fatalf("stale symbols: %+v", declarations)
				}
			} else if len(declarations) != 1 || declarations[0].Path != "lib.ps1" || declarations[0].Line != 1+step.shift {
				t.Fatalf("wrong symbols: %+v", declarations)
			}

			// An empty entry is a form documented as unresolved. Without lib.ps1
			// the source of main.ps1 is unidentified, so nothing there resolves.
			part := "m.psm1:1 function Get-Part"
			want := map[string]string{"SEND-IT": sent, "get-part": part, "run": "main.ps1:15 function run"}
			if step.deleted {
				want["get-part"], want["run"] = "", ""
			}
			for _, name := range []string{
				"Get-Hidden", "twice", "conditional", "looped", "tried", "blocked", "nested", "flow",
				"scoped", "scripted", "aliased", "ls", "git", "Get-Date", "later",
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
			references := read(t, "code_references", "SEND-IT")
			if len(references) != 1 || destination(references[0].Target) != sent {
				t.Errorf("references = %+v; want %q", references, sent)
			}
			for group := range groups {
				calls := read(t, "code_calls", group+"_run")
				if len(calls) != 1 || calls[0].Target != nil {
					t.Errorf("%s calls = %+v; want unresolved", group, calls)
				}
			}
			for name := range modules {
				calls := read(t, "code_calls", name+"_use")
				if len(calls) != 1 || calls[0].Target != nil {
					t.Errorf("%s calls = %+v; want unresolved", name, calls)
				}
			}
			for name := range unreached {
				call := unreachedCalls[name]
				if call == "" {
					call = name + "_f"
				}
				references := read(t, "code_references", call)
				if len(references) != 1 || references[0].Target != nil {
					t.Errorf("%s references = %+v; want unresolved", name, references)
				}
			}
			if calls := read(t, "code_calls", "shadow_run"); len(calls) != 1 || calls[0].Target != nil {
				t.Errorf("shadowed calls = %+v; want unresolved", calls)
			}
		})
	}
}
