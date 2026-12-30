package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0023_7(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "rules in ordered layers", Files: map[string]string{
			"site/index.css":     "@charset 'utf-8';\n@layer reset, page.parts;\n@import url(a.css);",
			"site/parts/bar.css": "@media print { @layer page { .bar { top: 0; &:hover { top: 1px } } } }\n@layer page.parts { p { top: 0 } }",
		}},
		{Name: "at-rules that need no layer", Files: map[string]string{"a.css": "@font-face { font-family: A }\n@keyframes a { from { top: 0 } 50% { top: 1px } }\n@property --a { inherits: true }\n@page { margin: 0 }"}},
		{Name: "two pages with an order each", Files: map[string]string{"a/a.css": "@layer one; @layer one { p { top: 0 } }", "b/b.css": "@layer two; @layer two { p { top: 0 } }"}},
		{Name: "a page in a folder of another", Files: map[string]string{"site/index.css": "@layer one; @layer one { p { top: 0 } }", "site/admin/a.css": "@layer two; @layer two { p { top: 0 } }", "site/admin/b/c.css": "@layer two { p { top: 0 } }"}},
		{Name: "an order in a folder beside it", Files: map[string]string{"site/css/a.css": "@layer one;", "site/parts/b.css": "@layer one { p { top: 0 } }"}},
		{Name: "rules in no layer", Files: map[string]string{"a.css": "\n.a { top: 0; &:hover { top: 1px } }\n.b { top: 0 }"}, Want: []string{
			"a.css:2: 2 rules sit in no @layer, so they beat every rule in one; wrap each rule in the @layer it belongs to"}},
		{Name: "one rule in no layer", Files: map[string]string{"a.css": "p { top: 0 }"}, Want: []string{
			"a.css:1: p sits in no @layer, so it beats every rule in one; wrap each rule in the @layer it belongs to"}},
		{Name: "no order", Files: map[string]string{"a.css": "\n@layer page { p { top: 0 } }"}, Want: []string{
			"a.css:2: no file declares the order of the layers; start the first stylesheet with one, as in @layer reset, base, components;"}},
		{Name: "two orders", Files: map[string]string{"a.css": "@layer one, two;", "b.css": "\n@layer two, one;"}, Want: []string{
			"b.css:2: the layer order is declared here and in a.css; keep it in one file"}},
		{Name: "an order that comes late", Files: map[string]string{"a.css": "@layer one { p { top: 0 } }\n@layer two, one;"}, Want: []string{
			"a.css:2: the layer order comes after a layer, too late to place it; move the order to the top of the file"}},
		{Name: "a layer the order leaves out", Files: map[string]string{"a.css": "@layer one;", "b.css": "@layer two { p { top: 0 } }"}, Want: []string{
			"b.css:1: the layer two is missing from the order, so it lands above the rest; add it to the order in a.css"}},
	})
}
