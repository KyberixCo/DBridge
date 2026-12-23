//go:build gotreesitter_no_copyleft

package codeintel_test

import (
	"testing"
	"testing/fstest"

	"oramcp/backend/codeintel"
)

func TestJavaScriptCommonJSDestructuredCaptureProof(t *testing.T) {
	const bind = "const {send /* outward */: deliver, other: alternate} = require('../entry.cjs');\n"
	const caller = "function run() { deliver(); }"
	const entry = "function original() {}\nfunction second() {}\nmodule.exports.send = original;\nexports.other = second;"
	for _, tc := range []struct {
		name, source string
		resolves     bool
	}{
		{"aliased parent path and comment", bind + caller, true},
		{"disjoint module exposure", "use(require('../unrelated.cjs'));\n" + bind + caller, true},
		{"catch shadow", bind + "function run() { try {} catch (deliver) { deliver(); } }", false},
		{"normalized path write", "require('../dir/../entry.cjs').send = () => {};\n" + bind + caller, false},
		{"receiver shorthand exposure", "const full = require('../entry.cjs');\nfunction mutate({full}) { full.send = () => {}; }\nmutate({full});\n" + bind + caller, false},
		{"unsupported sibling default", "const {send: deliver, other = null} = require('../entry.cjs');\n" + caller, false},
		{"receiver inherited setter", "const full = require('../entry.cjs');\nfull.__defineGetter__('send', () => () => {});\n" + bind + caller, false},
		{"template require mutation", "require(`../entry.cjs`).send = () => {};\n" + bind + caller, false},
		{"computed require mutation", "const modulePath = '../entry.cjs';\nrequire(modulePath).send = () => {};\n" + bind + caller, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index, err := codeintel.Build(t.Context(), fstest.MapFS{
				"app/main.cjs":  {Data: []byte(tc.source)},
				"entry.cjs":     {Data: []byte(entry)},
				"unrelated.cjs": {Data: []byte("exports.send = () => {};")},
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := index.Calls("run")
			if len(calls) != 1 || calls[0].Name != "deliver" || calls[0].Path != "app/main.cjs" || calls[0].Kind != "call" {
				t.Fatalf("expected one direct call, got %+v", calls)
			}
			if tc.resolves {
				wantTarget(t, calls[0], "entry.cjs", "original", "function", 1)
			} else if calls[0].Target != nil {
				t.Fatalf("want no destination, got %+v", calls[0].Target)
			}
		})
	}
}
