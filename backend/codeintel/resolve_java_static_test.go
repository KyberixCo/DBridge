//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaImportedStaticCalls(t *testing.T) {
	const runner = "package app; import lib.Tools; class Runner { void call() { Tools.run(); } }"
	const tools = "package lib;\npublic class Tools {\n  public static void run() {}\n}"
	for _, tc := range []struct {
		name, caller, declaration, duplicate string
		resolved                             bool
	}{
		{"unique imported static method", runner, tools, "", true},
		{"comment-only lists", "package app; import lib.Tools; class Runner { void call() { Tools.run(/* none */); } }",
			"package lib;\npublic class Tools {\n public static void run(/* none */) {}\n}", "", true},
		{"shadowing parameter", "package app; import lib.Tools; class Runner { void call(Other Tools) { Tools.run(); } }", tools, "", false},
		{"shadowing type parameter", "package app; import lib.Tools; class Runner<Tools> { void call() { Tools.run(); } }", tools, "", false},
		{"inherited qualifier is uncertain", "package app; import lib.Tools; class Runner extends Base { void call() { Tools.run(); } }", tools, "", false},
		{"wildcard static import may shadow the type", "package app; import lib.Tools; import static other.Holder.*; class Runner { void call() { Tools.run(); } }", tools, "", false},
		{"overloaded method", runner, "package lib; public class Tools { public static void run(){} public static void run(int n){} }", "", false},
		{"different arity", "package app; import lib.Tools; class Runner { void call() { Tools.run(1); } }", tools, "", false},
		{"non-public method", runner, "package lib; public class Tools { static void run(){} }", "", false},
		{"instance method", runner, "package lib; public class Tools { public void run(){} }", "", false},
		{"target inheritance unsupported", runner, "package lib; public class Tools extends Parent { public static void run(){} }", "", false},
		{"duplicate owner without method", runner, tools, "package lib; public class Tools {}", false},
		{"Java unicode escape may hide binding", `package app; import lib.Tools; class Runner { void call(Other \u0054ools) { Tools.run(); } }`, tools, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{
				"app/Runner.java":  {Data: []byte(tc.caller)},
				"lib/Tools.java":   {Data: []byte(tc.declaration)},
				"other/Tools.java": {Data: []byte("package other; public class Tools { public static void run() {} }")},
			}
			if tc.duplicate != "" {
				files["alternate/Tools.java"] = &fstest.MapFile{Data: []byte(tc.duplicate)}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			for _, refs := range [][]codeintel.Reference{index.Calls("call"), index.References("Tools.run")} {
				if len(refs) != 1 || refs[0].Path != "app/Runner.java" {
					t.Fatalf("syntactic call: %+v", refs)
				}
				if tc.resolved {
					wantTarget(t, refs[0], "lib/Tools.java", "run", "method", 3)
				} else if refs[0].Target != nil {
					t.Fatalf("incorrect static target: %+v", refs[0].Target)
				}
			}
		})
	}
}

func TestResolveJavaSamePackageStaticCalls(t *testing.T) {
	const runner = "package app; class Runner { void call() { Tools.run(); } }"
	const tools = "package app;\npublic class Tools { public static void run() {} }"
	for _, tc := range []struct {
		name, caller, declaration, wantPath string
	}{
		{"same package", runner, tools, "app/Tools.java"},
		{"no simple name fallback", runner, "", ""},
		{"explicit import takes precedence", "package app; import other.Tools; class Runner { void call() { Tools.run(); } }", tools, "other/Tools.java"},
		{"possible receiver shadowing", "package app; class Runner { void call(Tools Tools) { Tools.run(); } }", tools, ""},
		{"inherited receiver may shadow", "package app; class Runner extends Base { void call() { Tools.run(); } }", tools, ""},
		{"wildcard static import may shadow the type", "package app; import static other.Holder.*; class Runner { void call() { Tools.run(); } }", tools, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{
				"app/Runner.java":  {Data: []byte(tc.caller)},
				"other/Tools.java": {Data: []byte("package other;\npublic class Tools { public static void run() {} }")},
			}
			if tc.declaration != "" {
				files["app/Tools.java"] = &fstest.MapFile{Data: []byte(tc.declaration)}
			}
			index, err := codeintel.Build(t.Context(), files)
			if err != nil {
				t.Fatal(err)
			}
			for _, refs := range [][]codeintel.Reference{index.Calls("call"), index.References("Tools.run")} {
				if len(refs) != 1 || refs[0].Path != "app/Runner.java" {
					t.Fatalf("syntactic call: %+v", refs)
				}
				if tc.wantPath != "" {
					wantTarget(t, refs[0], tc.wantPath, "run", "method", 2)
				} else if refs[0].Target != nil {
					t.Fatalf("incorrect static target: %+v", refs[0].Target)
				}
			}
		})
	}
}

func TestRefreshJavaImportedStaticTarget(t *testing.T) {
	files := fstest.MapFS{
		"app/Runner.java": {Data: []byte("package app; import lib.Tools; class Runner { void call() { Tools.run(); } }")},
		"lib/Tools.java":  {Data: []byte("package lib;\npublic class Tools { public static void run() {} }")},
	}
	cache := codeintel.NewRepositoryIndex(files)
	for _, step := range []struct {
		declaration string
		line        int
	}{
		{"package lib;\npublic class Tools { public static void run() {} }", 2},
		{"package lib;\n\npublic class Tools { public static void run() {} }", 3},
		{"", 0},
	} {
		if step.declaration == "" {
			delete(files, "lib/Tools.java")
		} else {
			files["lib/Tools.java"].Data = []byte(step.declaration)
		}
		index, err := cache.Refresh(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		refs := index.Calls("call")
		if len(refs) != 1 {
			t.Fatalf("calls: %+v", refs)
		}
		if step.line != 0 {
			wantTarget(t, refs[0], "lib/Tools.java", "run", "method", step.line)
		} else if refs[0].Target != nil {
			t.Fatalf("stale target: %+v", refs[0].Target)
		}
	}
}

func TestJavaStaticTargetsRequireUnambiguousIndexedNamespace(t *testing.T) {
	for _, tc := range []struct{ name, path, source string }{
		{"named module", "consumer/module-info.java", "module consumer { requires vendor.tools; }"},
		{"escaped competing type", "alternate/Tools.java", `package lib; public class \u0054ools {}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{
				"consumer/Runner.java": {Data: []byte("package app; import lib.Tools; class Runner { void call() { Tools.run(); } }")},
				"unrelated/Tools.java": {Data: []byte("package lib; public class Tools { public static void run() {} }")},
			}
			cache := codeintel.NewRepositoryIndex(files)
			for _, blocked := range []bool{false, true, false} {
				if blocked {
					files[tc.path] = &fstest.MapFile{Data: []byte(tc.source)}
				} else {
					delete(files, tc.path)
				}
				index, err := cache.Refresh(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				calls := index.Calls("call")
				if len(calls) != 1 || (calls[0].Target == nil) != blocked {
					t.Fatalf("blocked=%v, calls=%+v", blocked, calls)
				}
			}
		})
	}
}
