//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestResolveJavaScriptMixedExports(t *testing.T) {
	const direct = "export const own = () => {};\n"
	const forward = "export {work as relay} from './origin.mjs';"
	const origin = "export function work() {}"
	const named = "import {own, relay} from './mixed.mjs'; function run() { own(); relay(); }"
	for _, tc := range []struct {
		name, main, bridge, mixed string
		targets                   [2]string
		exportRef                 bool
	}{
		{"direct const and re-export", named, "", direct + forward, [2]string{"mixed.mjs", "origin.mjs"}, true},
		{"empty re-export reserves no names", named, "", direct + "export {} from './origin.mjs';", [2]string{"mixed.mjs", ""}, false},
		{"direct default and re-export", "import own, {relay} from './mixed.mjs'; function run() { own(); relay(); }", "", "export default function own() {}\n" + forward, [2]string{"mixed.mjs", "origin.mjs"}, true},
		{"mixed module is also a chain origin", "import {own, relay} from './bridge.mjs'; function run() { own(); relay(); }", "export {own, relay} from './mixed.mjs';", direct + forward, [2]string{"mixed.mjs", "origin.mjs"}, true},
		{"direct function conflicts with alias", named, "", direct + "export function relay() {}\n" + forward, [2]string{"mixed.mjs", ""}, true},
		{"direct class conflicts with alias", named, "", direct + "export class relay {}\n" + forward, [2]string{"mixed.mjs", ""}, true},
		{"direct default conflicts with alias", "import relay, {own} from './mixed.mjs'; function run() { own(); relay(); }", "", direct + "export default function relay() {}\nexport {work as default} from './origin.mjs';", [2]string{"mixed.mjs", ""}, false},
		{"unmodeled destructured export", named, "", direct + "export const {relay} = object;\n" + forward, [2]string{"", ""}, false},
		{"local export list alongside direct and forwarded names", named, "", direct + "const nested = () => {}; export {nested};\n" + forward, [2]string{"mixed.mjs", "origin.mjs"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte(tc.main)},
				"bridge.mjs": {Data: []byte(tc.bridge)},
				"mixed.mjs":  {Data: []byte(tc.mixed)},
				"origin.mjs": {Data: []byte(origin)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 2 || calls[0].Name != "own" || calls[1].Name != "relay" ||
				calls[0].Kind != "call" || calls[1].Kind != "call" {
				t.Fatalf("wrong occurrences: %+v", calls)
			}
			for i, call := range calls {
				path := tc.targets[i]
				if path == "" {
					if call.Target != nil {
						t.Errorf("unexpected destination for %s: %+v", call.Name, call.Target)
					}
				} else {
					name := "own"
					if path == "origin.mjs" {
						name = "work"
					}
					wantTarget(t, call, path, name, "function", 1)
				}
			}
			count := 0
			for _, ref := range index.References("relay") {
				if ref.Kind != "export" || ref.Path != "mixed.mjs" {
					continue
				}
				count++
				if tc.targets[1] == "" {
					if ref.Target != nil {
						t.Errorf("unexpected forwarding destination: %+v", ref.Target)
					}
				} else {
					wantTarget(t, ref, "origin.mjs", "work", "function", 1)
				}
			}
			if (count == 1) != tc.exportRef {
				t.Fatalf("wrong mixed forwarding occurrence count: %d", count)
			}
		})
	}
}

func TestJavaScriptMixedExportCollisionWithoutAnyTargets(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"mixed.mjs": {Data: []byte("export class relay {}\nexport {work as relay} from './missing.mjs';")},
	})
	if err != nil {
		t.Fatal(err)
	}
	refs := index.References("relay")
	if len(refs) != 1 || refs[0].Kind != "export" || refs[0].Target != nil {
		t.Fatalf("expected one unresolved forwarding occurrence: %+v", refs)
	}
}

func TestJavaScriptMixedConstRejectsHoistedCollision(t *testing.T) {
	index, err := codeintel.Build(t.Context(), fstest.MapFS{
		"main.mjs":   {Data: []byte("import {own, relay} from './mixed.mjs'; function inspect() { own(); relay(); }")},
		"mixed.mjs":  {Data: []byte("export const own = () => {};\nif (enabled) { var own; }\nexport {work as relay} from './origin.mjs';")},
		"origin.mjs": {Data: []byte("export function work() {}")},
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := index.Calls("inspect")
	if len(calls) != 2 || calls[0].Name != "own" || calls[1].Name != "relay" {
		t.Fatalf("wrong call occurrences: %+v", calls)
	}
	if calls[0].Target != nil {
		t.Errorf("ambiguous own call got a destination: %+v", calls[0].Target)
	}
	refs := index.References("own")
	if len(refs) != 2 || refs[0].Kind != "import" || refs[0].Target != nil {
		t.Errorf("expected unresolved import and call: %+v", refs)
	}
	wantTarget(t, calls[1], "origin.mjs", "work", "function", 1)
}

func TestJavaScriptMixedOutwardSlots(t *testing.T) {
	const namedDefault = "export default function relay() {}\n"
	const forwards = "export {default as relay, work as send} from './origin.mjs';\n"
	const direct = "export const own = () => {}, enabled = true;\n"
	const bridge = "export {default as primary, relay, send, own} from './mixed.mjs';"
	for _, tc := range []struct {
		name, mixed string
		want        [4]string
	}{
		{"distinct default declaration and outward alias", namedDefault + forwards + direct, [4]string{"mixed.mjs:relay", "origin.mjs:start", "origin.mjs:work", "mixed.mjs:own"}},
		{"a variable collision does not shadow the other outward slots", namedDefault + forwards + direct + "export let relay = 1;", [4]string{"", "", "origin.mjs:work", "mixed.mjs:own"}},
		{"multiple forwarding edges cannot rehabilitate direct collision", namedDefault + forwards + direct + "export class relay {}\nexport {work as relay} from './origin.mjs';", [4]string{"", "", "origin.mjs:work", "mixed.mjs:own"}},
		{"escaped direct name makes proof opaque", namedDefault + forwards + direct + "export let r\\u0065lay = 1;", [4]string{}},
		{"destructuring is not treated as a known outward declaration", namedDefault + forwards + direct + "export const {relay: renamed} = candidate;", [4]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte("import * as ns from './bridge.mjs'; function inspect() { ns.primary(); ns.relay(); ns.send(); ns.own(); }")},
				"bridge.mjs": {Data: []byte(bridge)},
				"mixed.mjs":  {Data: []byte(tc.mixed)},
				"origin.mjs": {Data: []byte("export default function start() {}\nexport function work() {}")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := i.Calls("inspect")
			if len(calls) != 4 {
				t.Fatalf("wrong call count: %+v", calls)
			}
			for n, call := range calls {
				if want := [4]string{"ns.primary", "ns.relay", "ns.send", "ns.own"}[n]; call.Name != want || call.Kind != "call" {
					t.Fatalf("wrong call occurrence at %d: %+v", n, call)
				}
				var got string
				if call.Target != nil {
					got = call.Target.Path + ":" + call.Target.Name
				}
				if got != tc.want[n] {
					t.Errorf("destination for %s = %q, want %q", call.Name, got, tc.want[n])
				}
			}
		})
	}
}
