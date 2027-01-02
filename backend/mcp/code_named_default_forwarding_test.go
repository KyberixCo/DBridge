//go:build gotreesitter_no_copyleft

package mcp

import (
	"strings"
	"testing"
)

func TestJavaScriptNamedDefaultForwardingThroughStdio(t *testing.T) {
	for _, tc := range []struct {
		name, statement string
		targeted        bool
	}{
		{"ordinary_control", "import send from './origin.mjs';", true},
		{"via_named_default", "import {default as send} from './origin.mjs';", true},
		{"attributed", "import {default as send} from './origin.mjs' with {type:'json'};", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			matches, payload, root := codeTargetMatchesThroughStdio(t, codeCallTargetRequest, map[string]string{
				"origin.mjs": "\nexport default function originSend() {}",
				"barrel.mjs": tc.statement + "\nexport {send as deliver};",
				"main.mjs":   "import {deliver as invoke} from './barrel.mjs';\nfunction run(){ invoke(); }",
			})
			if len(matches) != 1 || matches[0].Name != "invoke" || matches[0].Kind != "call" ||
				matches[0].Caller != "run" || matches[0].Path != "main.mjs" || matches[0].Line != 2 ||
				strings.Contains(payload, root) {
				t.Fatalf("incorrect call occurrence: %s", payload)
			}
			target := matches[0].Target
			if tc.targeted {
				if target == nil || target.Path != "origin.mjs" || target.Line != 2 ||
					target.Name != "originSend" || target.Kind != "function" || target.Language != "javascript" {
					t.Fatalf("incorrect origin: %s", payload)
				}
			} else if target != nil {
				t.Fatalf("unsupported binding was targeted: %s", payload)
			}
		})
	}
}
