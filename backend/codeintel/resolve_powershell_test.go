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

// psCase expects every call occurrence of each name in main.ps1, or in the file
// named by from, to have the destination; "" means unresolved.
type psCase = shCase

func runPsCases(t *testing.T, cases []psCase) {
	t.Helper()
	for i := range cases {
		if cases[i].from == "" {
			cases[i].from = "main.ps1"
		}
	}
	runShCases(t, cases)
}

const psDef = "function f {}\n"

const psLib = "lib.ps1:1 function f"

// psWith is main.ps1 plus lib.ps1 and m.psm1, which each define f.
func psWith(main string, extra ...string) goFiles {
	files := goFiles{"main.ps1": main, "lib.ps1": psDef, "m.psm1": psDef}
	for i := 0; i+1 < len(extra); i += 2 {
		files[extra[i]] = extra[i+1]
	}
	return files
}

// psModuleWith is psWith where only m.psm1 defines f.
func psModuleWith(main string, extra ...string) goFiles {
	return psWith(main, append([]string{"lib.ps1", ""}, extra...)...)
}

func psNames(want string) map[string]string { return map[string]string{"f": want} }

func TestResolvePowerShellSameFile(t *testing.T) {
	const local = "main.ps1:1 function f"
	yes := func(name, code string) psCase {
		return psCase{name: name, files: goFiles{"main.ps1": psDef + code}, want: psNames(local)}
	}
	no := func(name, code string) psCase {
		return psCase{name: name, files: goFiles{"main.ps1": psDef + code}, want: psNames("")}
	}
	only := func(name, code, call, want string) psCase {
		return psCase{name: name, files: goFiles{"main.ps1": code}, want: map[string]string{call: want}}
	}
	runPsCases(t, []psCase{
		yes("top level", "f\n"),
		yes("arguments", "f -a 1 > out.txt 2>&1\nf @args\n"),
		yes("contexts", "if (f) { f }\n$v = f\n\"x $(f)\"\n1 | % { f }\nwhile (f) { f }\nforeach ($i in $x) { f }\n"),
		yes("in function", "function g { f }\ng\n"),
		yes("script parameters", "param($x)\nf\n"),
		yes("cmdlet binding", "function g {\n  [CmdletBinding()]\n  param(\n    [string]$n\n  )\n  process {\n    f\n  }\n}\ng\n"),
		yes("unrelated removal", "Remove-Item out.txt\nf\n"),
		only("case insensitive", "function Send-It {}\nSEND-IT\nsend-it\n", "SEND-IT", "main.ps1:1 function Send-It"),
		only("upper keyword", "FUNCTION F {}\nf\n", "f", "main.ps1:1 function F"),
		only("filter", "filter f { $_ }\n1 | f\n", "f", local),
		only("builtin cmdlet override", "function Write-Log {}\nWrite-Log\n", "Write-Log", "main.ps1:1 function Write-Log"),
		only("body before definition", "function g { f }\n"+psDef+"g\n", "f", "main.ps1:2 function f"),
		only("call before definition", "f\n"+psDef, "f", ""),
		only("body run before definition", "function g { f }\ng\n"+psDef, "f", ""),
		only("body run by invocation", "function g { f }\n& $x\n"+psDef, "f", ""),
		only("body run by method", "function g { f }\n$o.Run()\n"+psDef, "f", ""),
		only("body run by dot", "function g { f }\n. g\n"+psDef, "f", ""),
		only("return before definition", "function g { f }\nif ($x) { return }\n"+psDef, "f", ""),
		no("redefined", "function F {}\nf\n"),
		no("redefined nested", "function g { function f {} }\nf\n"),
		no("redefined conditionally", "if ($x) { function f {} }\nf\n"),
		only("conditional", "if ($x) { function f {} }\nf\n", "f", ""),
		only("loop", "foreach ($i in 1) { function f {} }\nf\n", "f", ""),
		only("try", "try { function f {} } catch {}\nf\n", "f", ""),
		only("script block", "& { function f {} }\nf\n", "f", ""),
		only("nested", "function g { function f {}; f }\nf\n", "f", ""),
		only("workflow", "workflow f {}\nf\n", "f", ""),
		no("call in workflow", "workflow w { f }\n"),
		no("call in class method", "class K { [void] M() { f } }\n"),
		no("global scope", "function global:f {}\nf\n"),
		no("script scope", "function script:F {}\nf\n"),
		no("private scope", "function private:f {}\nf\n"),
		no("set alias", "Set-Alias f Get-Date\nf\n"),
		no("set alias named", "set-alias -Value x -Name F\nf\n"),
		no("new alias", "New-Alias -Name 'f' -Value x\nf\n"),
		no("sal", "sal f x\nf\n"),
		no("nal", "nal f x\nf\n"),
		no("qualified set alias", "Microsoft.PowerShell.Utility\\Set-Alias f x\nf\n"),
		no("computed alias", "Set-Alias $n x\nf\n"),
		no("splatted alias", "Set-Alias @p\nf\n"),
		no("import alias", "Import-Alias a.csv\nf\n"),
		no("alias attribute", "function g { [Alias('f')] param() }\nf\n"),
		no("alias drive", "Set-Item alias:f x\nf\n"),
		no("remove item", "Remove-Item function:f\nf\n"),
		no("set item", "Set-Item -Path Function:\\f -Value {}\nf\n"),
		no("new item", "New-Item function:\\f -Value {}\nf\n"),
		no("function variable", "$function:f = { }\nf\n"),
		no("braced function variable", "${function:f} = $null\nf\n"),
		no("invoke expression", "Invoke-Expression $x\nf\n"),
		no("iex", "IEX $x\nf\n"),
		no("iex in function", "function g { iex $x }\nf\n"),
		no("quoted iex", "& 'iex' $x\nf\n"),
		no("script block create", ". ([scriptblock]::Create($x))\nf\n"),
		no("execution context", "$ExecutionContext.InvokeCommand.InvokeScript($x)\nf\n"),
		no("dot variable", ". $x\nf\n"),
		no("syntax error", "f\nif (\n"),
		only("builtin alias wins", "function ls {}\nls\n", "ls", ""),
		only("external", "git\n"+psDef, "git", ""),
	})
}

func TestResolvePowerShellDotSource(t *testing.T) {
	yes := func(name string, files goFiles) psCase { return psCase{name: name, files: files, want: psNames(psLib)} }
	no := func(name string, files goFiles) psCase { return psCase{name: name, files: files, want: psNames("")} }
	var cases []psCase
	for name, arg := range map[string]string{
		"rooted": `$PSScriptRoot\lib.ps1`, "rooted quoted": `"$PSScriptRoot/lib.ps1"`,
		"rooted braced": `"${PSScriptRoot}\lib.ps1"`, "rooted case": `$psscriptroot\lib.ps1`,
		"literal": `.\lib.ps1`, "literal slash": `./lib.ps1`, "single quoted": `'./lib.ps1'`,
		"double quoted": `".\lib.ps1"`,
	} {
		cases = append(cases, yes(name, psWith(". "+arg+"\nf\n")))
	}
	for name, arg := range map[string]string{
		"variable": `"$dir\lib.ps1"`, "variable name": `"$PSScriptRoot\$n.ps1"`, "join path": `(Join-Path $PSScriptRoot 'lib.ps1')`,
		"bare": `lib.ps1`, "absolute": `C:\lib.ps1`, "outside": `..\lib.ps1`, "missing": `.\none.ps1`,
		"single quoted variable": `'$PSScriptRoot\lib.ps1'`, "other case": `.\LIB.ps1`, "module": `.\m.psm1`,
		"wildcard": `.\l*.ps1`, "hidden": `.\.lib.ps1`, "vendor": `.\Vendor\lib.ps1`, "profile": `$profile`,
	} {
		cases = append(cases, no("source "+name, psWith(psDef+". "+arg+"\nf\n")))
	}
	cases = append(cases,
		no("ambiguous case", psWith(". .\\lib.ps1\nf\n", "Lib.ps1", "")),
		no("assigned root", psWith("$PSScriptRoot = 'x'\n. $PSScriptRoot\\lib.ps1\nf\n")),
		yes("chain", psWith(". .\\a.ps1\nf\n", "a.ps1", ". $PSScriptRoot\\lib.ps1\n")),
		yes("cycle", psWith(". .\\lib.ps1\nf\n", "lib.ps1", psDef+". .\\main.ps1\n")),
		yes("body before source", psWith("function g { f }\n. .\\lib.ps1\ng\n")),
		no("call before source", psWith("f\n. .\\lib.ps1\n")),
		no("body run before source", psWith("function g { f }\ng\n. .\\lib.ps1\n")),
		no("conditional source", psWith("if ($x) { . .\\lib.ps1 }\nf\n")),
		no("and source", psWith("$x -and $y && . .\\lib.ps1\nf\n")),
		no("source in function", psWith("function g { . .\\lib.ps1 }\ng\nf\n")),
		no("call operator", psWith("& .\\lib.ps1\nf\n")),
		no("overridden", psWith(". .\\lib.ps1\nfunction F {}\nf\n")),
		no("sibling defines", psWith(". .\\lib.ps1\n. .\\b.ps1\nf\n", "b.ps1", psDef)),
		no("sibling evals", psWith(". .\\lib.ps1\n. .\\b.ps1\nf\n", "b.ps1", "iex $x\n")),
		no("sibling broken", psWith(". .\\lib.ps1\n. .\\b.ps1\nf\n", "b.ps1", "if (\n")),
		no("sibling unknown", psWith(". .\\lib.ps1\n. .\\b.ps1\nf\n", "b.ps1", ". $x\n")),
		no("alias elsewhere", psWith(". .\\lib.ps1\nf\n", "other.ps1", "Set-Alias -Scope Global f x\n")),
		no("global elsewhere", psWith(". .\\lib.ps1\nf\n", "other.ps1", "function global:f {}\n")),
		no("definition after return", psWith(". .\\lib.ps1\nf\n", "lib.ps1", "if ($x) { return }\n"+psDef)),
	)
	for _, move := range []string{"cd", "Set-Location", "sl", "chdir", "pushd", "Push-Location", "popd", "Pop-Location"} {
		cases = append(cases, no("moved "+move, psWith(move+" x\n. .\\lib.ps1\nf\n")))
	}
	cases = append(cases, yes("moved rooted", psWith("cd x\n. $PSScriptRoot\\lib.ps1\nf\n")))
	runPsCases(t, cases)

	runPsCases(t, []psCase{
		{name: "root differs from directory", from: "sub/main.ps1", files: goFiles{
			"sub/main.ps1": ". .\\lib.ps1\nf\n", "sub/lib.ps1": psDef, "lib.ps1": psDef}, want: psNames("")},
		{name: "rooted ignores root", from: "sub/main.ps1", files: goFiles{
			"sub/main.ps1": ". $PSScriptRoot\\lib.ps1\nf\n", "sub/lib.ps1": psDef, "lib.ps1": psDef},
			want: psNames("sub/lib.ps1:1 function f")},
		{name: "entry redefines for body", from: "lib.ps1", files: goFiles{
			"main.ps1": ". .\\lib.ps1\nfunction h {}\ng\n", "lib.ps1": "function h {}\nfunction g { h }\n"},
			want: map[string]string{"h": ""}},
	})
}

func TestResolvePowerShellModules(t *testing.T) {
	const mod = "m.psm1:1 function f"
	yes := func(name string, files goFiles) psCase { return psCase{name: name, files: files, want: psNames(mod)} }
	no := func(name string, files goFiles) psCase { return psCase{name: name, files: files, want: psNames("")} }
	importing := func(export string) goFiles {
		return psModuleWith("Import-Module \"$PSScriptRoot\\m.psm1\"\nf\n", "m.psm1", psDef+export)
	}
	var cases []psCase
	for name, line := range map[string]string{
		"rooted quoted": `Import-Module "$PSScriptRoot\m.psm1"`, "literal": `Import-Module .\m.psm1`,
		"named parameter": `Import-Module -Name './m.psm1' -Force`, "ipmo": `ipmo ./m.psm1 -DisableNameChecking`,
		"error action": `Import-Module .\m.psm1 -ErrorAction Stop`,
	} {
		cases = append(cases, yes(name, psModuleWith(line+"\nf\n")))
	}
	for name, line := range map[string]string{
		"prefix": `Import-Module .\m.psm1 -Prefix X`, "filtered": `Import-Module .\m.psm1 -Function g`,
		"by name": `Import-Module m`, "variable": `Import-Module $m`, "manifest": `Import-Module .\m.psd1`,
		"several": `Import-Module .\m.psm1, .\n.psm1`, "using": `using module .\m.psm1`,
		"later named module": "Import-Module .\\m.psm1\nImport-Module Other", "after call": "f\nImport-Module .\\m.psm1",
		"removed": "Import-Module .\\m.psm1\nRemove-Module m",
	} {
		code := line + "\nf\n"
		if name == "after call" {
			code = line + "\n"
		}
		cases = append(cases, no(name, psModuleWith(code)))
	}
	cases = append(cases,
		yes("exported", importing("Export-ModuleMember -Function F\n")),
		yes("exported list", importing("Export-ModuleMember -Function 'g', 'f' -Alias z\n")),
		yes("exported positional", importing("Export-ModuleMember g, f\n")),
		yes("exported all", importing("Export-ModuleMember -Function *\n")),
		no("not exported", importing("Export-ModuleMember -Function g\n")),
		no("aliases only", importing("Export-ModuleMember -Alias z\n")),
		no("computed export", importing("Export-ModuleMember -Function $names\n")),
		no("wildcard export", importing("Export-ModuleMember -Function g*\n")),
		no("conditional export", importing("if ($x) { Export-ModuleMember -Function f }\n")),
		no("caller of the script may win", psModuleWith("Import-Module .\\m.psm1\nf\n", "other.ps1", psDef+"& .\\main.ps1\n")),
		no("importer duplicates", psModuleWith(psDef+"Import-Module .\\m.psm1\nf\n")),
		psCase{name: "dot sourced in module", files: goFiles{"main.ps1": "Import-Module .\\m.psm1\nf\n",
			"m.psm1": ". $PSScriptRoot\\lib.ps1\n", "lib.ps1": psDef}, want: psNames(psLib)},
		no("nested module", goFiles{"main.ps1": "Import-Module .\\n.psm1\nf\n",
			"n.psm1": "Import-Module \"$PSScriptRoot\\m.psm1\"\n", "m.psm1": psDef}),
		psCase{name: "module body", from: "n.psm1", files: goFiles{
			"n.psm1": "Import-Module \"$PSScriptRoot\\m.psm1\"\nfunction g { f }\n", "m.psm1": psDef}, want: psNames(mod)},
		psCase{name: "module ignores importer", from: "n.psm1", files: goFiles{
			"main.ps1": psDef + "Import-Module .\\n.psm1\n", "n.psm1": "function g { f }\n"}, want: psNames("")},
		psCase{name: "private in module", from: "m.psm1", files: goFiles{
			"main.ps1": "Import-Module .\\m.psm1\n", "m.psm1": psDef + "function g { f }\nExport-ModuleMember g\n"},
			want: psNames(mod)},
	)
	runPsCases(t, cases)
}

func TestResolvePowerShellGroupLimit(t *testing.T) {
	for size, want := range map[int]string{256: psLib, 257: ""} {
		files := goFiles{"main.ps1": ". .\\c1.ps1\nf\n", "lib.ps1": psDef}
		for n := 1; n < size-2; n++ {
			files[fmt.Sprintf("c%d.ps1", n)] = fmt.Sprintf(". $PSScriptRoot\\c%d.ps1\n", n+1)
		}
		files[fmt.Sprintf("c%d.ps1", size-2)] = ". $PSScriptRoot\\lib.ps1\n"
		runPsCases(t, []psCase{{name: fmt.Sprint(size), files: files, want: psNames(want)}})
	}
}

func TestResolvePowerShellScriptBlocks(t *testing.T) {
	var cases []psCase
	add := func(want string, codes ...string) {
		for _, code := range codes {
			cases = append(cases, psCase{name: code, files: goFiles{"main.ps1": psDef + code + "\n"}, want: psNames(want)})
		}
	}
	add("",
		"Start-Job { f }", "sajb { f }", "Start-Job -ScriptBlock { f }", "& Start-Job { f }",
		"Start-ThreadJob { f }", "Start-Job -InitializationScript { f } -ScriptBlock { 1 }",
		"1 | ForEach-Object -Parallel { f }", "1 | % -Par { f }", "1 | % -pa { f }", "1 | % @p { f }",
		"Invoke-Command -ComputerName x { f }", "icm -com x -ScriptBlock { f }", "icm -cn x { f }",
		"icm x { f }", "icm x -ScriptBlock { f }", "icm -Session $s { f }", "icm -se $s { f }",
		"icm -s $s { f }", "icm { f } -AsJob", "icm @p { f }",
		"pwsh -Command { f }", "powershell -c { f }",
		"Register-ObjectEvent $t Elapsed -Action { f }", "Register-EngineEvent x -Action { f }",
		"$sb = { f }.GetNewClosure()", "& { f }.GetNewClosure()", "$sb = { f }\nStart-Job $sb",
		"$sb = { f }\n& $sb", "$h = @{ a = { f } }", "Start-Job { 1 | % { f } }",
		"Start-Job {\n  if (1) { f }\n}",
	)
	add("main.ps1:1 function f",
		"& { f }", ". { f }", "1 | % { f }", "1 | ForEach-Object -Process { f }", "1 | ? { f }",
		"1 | Where-Object -FilterScript { f }", "1 | % -Begin { f } -Process { f } -End { f }",
		"1 | % { f }, { f }", "Invoke-Command { f }", "icm -ScriptBlock { f } -ArgumentList 1",
		"icm { f } -NoNewScope", "foreach ($i in 1) { & { f } }",
	)
	for name, code := range map[string]string{
		"alias": "Set-Alias f g", "iex": "iex $x", "dot": ". $x",
	} {
		for ending, newline := range map[string]string{"lf": "\n", "crlf": "\r\n", "space": " \n"} {
			cases = append(cases, psCase{name: "stop parsing " + name + " " + ending,
				files: goFiles{"main.ps1": psDef + "cmd --%" + newline + code + "\nf\n"}, want: psNames("")})
		}
	}
	cases = append(cases,
		psCase{name: "stop parsing with arguments", files: goFiles{"main.ps1": psDef + "cmd --% /c x\nf\n"},
			want: psNames("main.ps1:1 function f")},
		psCase{name: "variable block runs early", files: goFiles{"main.ps1": "function g { f }\n1 | % $sb\n" + psDef},
			want: psNames("")},
	)
	runPsCases(t, cases)
}

// A long source chain and many calls stay linear.
func TestResolvePowerShellLargeGraph(t *testing.T) {
	files := goFiles{"main.ps1": psDef + strings.Repeat("f\n", 20000)}
	for n := range 2000 {
		files[fmt.Sprintf("c%d.ps1", n)] = fmt.Sprintf(". $PSScriptRoot\\c%d.ps1\nfunction h%d {}\nh%d\n", n+1, n, n)
	}
	index, err := codeintel.Build(t.Context(), files.mapFS())
	if err != nil {
		t.Fatal(err)
	}
	if got := index.References("f"); len(got) != 20000 || got[0].Target == nil {
		t.Fatalf("references: %d", len(got))
	}
}

// Files that all source each other stay fast. The deadline is far above the
// linear cost and far below the quadratic one.
func TestResolvePowerShellMutualGroup(t *testing.T) {
	const size, names = 255, 400
	var all, defs, calls strings.Builder
	for n := range size {
		fmt.Fprintf(&all, ". $PSScriptRoot\\m%d.ps1\n", n)
	}
	for n := range names {
		fmt.Fprintf(&defs, "function h%d {}\n", n)
		fmt.Fprintf(&calls, "h%d\n", n)
	}
	files := goFiles{}
	for n := range size {
		files[fmt.Sprintf("m%d.ps1", n)] = all.String() + calls.String()
	}
	last := fmt.Sprintf("m%d.ps1", size-1)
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

func TestResolvePowerShellRefresh(t *testing.T) {
	files := psWith(". $PSScriptRoot\\lib.ps1\nf\n").mapFS()
	cache := codeintel.NewRepositoryIndex(files)
	for _, step := range []struct{ lib, want string }{
		{psDef, psLib},
		{"\n" + psDef, "lib.ps1:2 function f"},
		{psDef + "iex $x\n", ""},
		{psDef, psLib},
	} {
		files["lib.ps1"] = goFiles{"lib.ps1": step.lib}.mapFS()["lib.ps1"]
		index, err := cache.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := goDestinations(index.References("f"), "main.ps1", "call"); len(got) != 1 || got[0] != step.want {
			t.Fatalf("destinations %q; want %q", got, step.want)
		}
	}
}
