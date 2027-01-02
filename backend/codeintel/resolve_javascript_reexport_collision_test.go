//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptReexportCollisionAndCycle(t *testing.T) {
	for _, tc := range []struct {
		name, bridge, first, outward string
		exportReferences             int
	}{
		{"duplicate outward alias", "export {work as send} from './origin.mjs'; export {work as send} from './second.mjs';", "export function work() {}", "send", 2},
		{"using binding", "export {work as send} from './origin.mjs';", "using work = service(); export function work() {}", "send", 1},
		{"await using binding", "export {work as send} from './origin.mjs';", "await using work = service(); export function work() {}", "send", 1},
		{"fan in to a cycle", "export {other as send} from './second.mjs'; export {again as inner} from './second.mjs';", "export function work() {}", "send", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			second := "export function work() {}"
			if tc.name == "fan in to a cycle" {
				second = "export {inner as again} from './bridge.mjs'; export {again as other} from './second.mjs';"
			}
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"main.mjs":   {Data: []byte("import {send} from './bridge.mjs'; function run() { send(); }")},
				"bridge.mjs": {Data: []byte(tc.bridge)},
				"origin.mjs": {Data: []byte(tc.first)},
				"second.mjs": {Data: []byte(second)},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 {
				t.Fatalf("expected one call occurrence, got %+v", calls)
			}
			if calls[0].Target != nil {
				t.Errorf("unexpected destination for consumer: %+v", calls[0].Target)
			}
			refs := 0
			for _, ref := range index.References(tc.outward) {
				if ref.Kind != "export" || ref.Path != "bridge.mjs" {
					continue
				}
				refs++
				if ref.Target != nil {
					t.Errorf("unexpected destination for forwarding occurrence: %+v", ref.Target)
				}
			}
			t.Logf("export occurrences: %d", refs)
			if refs != tc.exportReferences {
				t.Errorf("expected %d forwarding occurrences, got %d", tc.exportReferences, refs)
			}
		})
	}
}
