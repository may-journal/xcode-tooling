package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_2(t *testing.T) {
	const fix = ", which says nothing of what it is above; name the level in a custom property, as in z-index: var(--layer-menu)"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "tokens", Files: map[string]string{"a.css": ":root { --layer-menu: 30 }\n.a { z-index: var(--layer-menu) }\n.b { z-index: calc(var(--layer-menu) + 1) }"}},
		{Name: "neighbors", Files: map[string]string{"a.css": ".a { z-index: 0 } .b { z-index: 1 } .c { z-index: -1 } .d { z-index: auto } .e { z-index: inherit }"}},
		{Name: "a number", Files: map[string]string{"a.css": ".a {\n  z-index: 9999;\n}"}, Want: []string{"a.css:2: z-index is 9999" + fix}},
		{Name: "a small number", Files: map[string]string{"a.css": ".a { z-index: 2 }\n.b { z-index: -2 }"}, Want: []string{"a.css:1: z-index is 2" + fix, "a.css:2: z-index is -2" + fix}},
		{Name: "a sum of numbers", Files: map[string]string{"a.css": ".a { z-index: calc(10 + 1) }"}, Want: []string{"a.css:1: z-index is calc(10 + 1)" + fix}},
	})
}
