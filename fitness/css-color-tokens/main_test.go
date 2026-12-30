package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_1(t *testing.T) {
	const fix = "; put it in a custom property named for its use, and read that with var()"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "tokens", Files: map[string]string{"a.css": ":root { --ink: #06c; --metal: linear-gradient(red, rgb(0 0 0 / 50%)) }\n.a { color: var(--ink); background: var(--metal) }"}},
		{Name: "colors made from a token", Files: map[string]string{"a.css": ".a { color: rgb(from var(--ink) r g b / 50%); fill: rgb(var(--rgb) / 50%); background: color-mix(in oklab, var(--ink), transparent) }"}},
		{Name: "colors of the page or the reader", Files: map[string]string{"a.css": ".a { color: currentColor; background: transparent; border-color: CanvasText; fill: inherit; color-scheme: light dark }"}},
		{Name: "names that are no color", Files: map[string]string{"a.css": "@keyframes red { to { top: 0 } }\n.a { animation: red 1s; font-family: Snow, 'Black'; grid-area: tan; width: tan(45deg); background: url(#red) }"}},
		{Name: "a mask, which shows no color", Files: map[string]string{"a.css": ".a { -webkit-mask: linear-gradient(#000, transparent); mask-image: linear-gradient(black, transparent) }"}},
		{Name: "a registered property", Files: map[string]string{"a.css": "@property --ink { syntax: '<color>'; inherits: true; initial-value: #06c }"}},
		{Name: "a hex color", Files: map[string]string{"a.css": ".a {\n  color: #FFF;\n}"}, Want: []string{"a.css:2: color spells out the color #FFF" + fix}},
		{Name: "a color name", Files: map[string]string{"a.css": ".a { border: 1px solid Red }"}, Want: []string{"a.css:1: border spells out the color Red" + fix}},
		{Name: "color functions", Files: map[string]string{"a.css": ".a {\nbox-shadow: 0 1px 3px rgb(0 0 0 / var(--dim));\ncolor: color(display-p3 1 0 0) }"}, Want: []string{
			"a.css:2: box-shadow spells out the color rgb()" + fix, "a.css:3: color spells out the color color()" + fix}},
		{Name: "a fallback", Files: map[string]string{"a.css": ".a { color: var(--ink, #06c) }"}, Want: []string{"a.css:1: color spells out the color #06c" + fix}},
		{Name: "one arm of a template", Files: map[string]string{"a.css.tmpl": ".a { color: {{if .Dark}}white{{else}}var(--ink){{end}} }"}, Want: []string{"a.css.tmpl:1: color spells out the color white" + fix}},
	})
}
