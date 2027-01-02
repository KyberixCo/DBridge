//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaConstructorCalls(t *testing.T) {
	const caller = "package app; import lib.Widget; class Runner { void run() { new Widget(); } }"
	const widget = "package lib;\npublic class Widget {\n public Widget() {}\n}"
	for _, tc := range []struct {
		name, caller, declaration string
		resolved                  bool
	}{
		{"explicit imported constructor", caller, widget, true},
		{"same package with comment extras", "package lib; class Runner { void run() { new Widget(/* no arguments */); } }",
			"package lib;\npublic class Widget {\n public Widget(/* no parameters */) {}\n}", true},
		{"implicit constructor", caller, "package lib; public class Widget {}", false},
		{"overloaded constructor", caller, "package lib; public class Widget { public Widget() {} public Widget(int i) {} }", false},
		{"private constructor", caller, "package lib; public class Widget { private Widget() {} }", false},
		{"abstract class", caller, "package lib; public abstract class Widget { public Widget() {} }", false},
		{"potential type shadowing", "package app; import lib.Widget; class Runner { class Widget {} void run() { new Widget(); } }", widget, false},
		{"anonymous allocation", "package app; import lib.Widget; class Runner { void run() { new Widget() {}; } }", widget, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"app/Runner.java": {Data: []byte(tc.caller)},
				"lib/Widget.java": {Data: []byte(tc.declaration)},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, refs := range [][]codeintel.Reference{index.Calls("run"), index.References("Widget")} {
				if len(refs) != 1 || refs[0].Path != "app/Runner.java" || refs[0].Name != "Widget" || refs[0].Kind != "call" {
					t.Fatalf("constructor call: %+v", refs)
				}
				if tc.resolved {
					wantTarget(t, refs[0], "lib/Widget.java", "Widget", "constructor", 3)
				} else if refs[0].Target != nil {
					t.Fatalf("incorrect constructor target: %+v", refs[0].Target)
				}
			}
		})
	}
}

func TestJavaConstructionPreservesStaticCallEligibility(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"Runner.java": {Data: []byte("package app; import lib.Widget; class Runner { void run() { Widget.ping(); new Widget(); } }")},
		"Widget.java": {Data: []byte("package lib; public class Widget { public Widget() {} public static void ping() {} }")},
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("run")
	if len(calls) != 2 || calls[0].Name != "Widget.ping" || calls[0].Target != nil {
		t.Fatalf("changed static call eligibility: %+v", calls)
	}
	wantTarget(t, calls[1], "Widget.java", "Widget", "constructor", 1)
}

func TestJavaConstructorWithExplicitTypeArgumentsHasNoTarget(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"Runner.java": {Data: []byte("package app; import lib.Widget; class Runner { void run() { new <String> Widget(); } }")},
		"Widget.java": {Data: []byte("package lib; public class Widget { public <T> Widget() {} }")},
	})
	if err != nil {
		t.Fatal(err)
	}
	refs := index.Calls("run")
	if len(refs) != 1 || refs[0].Name != "Widget" || refs[0].Target != nil {
		t.Fatalf("typed constructor call: %+v", refs)
	}
}
