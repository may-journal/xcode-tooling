package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0023_6(t *testing.T) {
	const (
		uses = "the selector uses the ID "
		fix  = "; give the element a class and select that"
	)
	kittest.Table(t, rule, []kittest.Case{
		{Name: "hashes that are no ID", Files: map[string]string{"a.css": ".a[href='#b'], .c\\#d { color: #abc; fill: url(#grad) }\n@supports selector(#a) { .b { top: 0 } }"}},
		{Name: "an ID", Files: map[string]string{"a.css": ".a,\n#map > p { top: 0 }"}, Want: []string{"a.css:2: " + uses + "#map" + fix}},
		{Name: "an ID in a function", Files: map[string]string{"a.css": ".a:not(#b) { top: 0 }"}, Want: []string{"a.css:1: " + uses + "#b" + fix}},
		{Name: "a nested ID", Files: map[string]string{"a.css": ".a {\n&#b { top: 0 } }"}, Want: []string{"a.css:2: " + uses + "#b" + fix}},
		{Name: "a scope", Files: map[string]string{"a.css": "@scope (#card) { p { top: 0 } }"}, Want: []string{"a.css:1: " + uses + "#card" + fix}},
		{Name: "an ID that a template writes", Files: map[string]string{"a.css.tmpl": "#{{.ID}} { top: 0 }"}, Want: []string{"a.css.tmpl:1: " + uses + "#{{.ID}}" + fix}},
	})
}
