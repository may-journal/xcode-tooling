package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_6(t *testing.T) {
	const side = " names a side of the screen, which is wrong where text runs the other way; use "
	kittest.Table(t, rule, []kittest.Case{
		{Name: "logical sides", Files: map[string]string{"a.css": ".a { margin-inline-start: 1rem; inset-block: 0 auto; border-block-end: 1px solid; padding: 1rem 2rem }"}},
		{Name: "words that are no side here", Files: map[string]string{"a.css": ".a { --left: 1px; border-radius: 1px; transition: left 1s; border-collapse: collapse; margin: 0 1px 2px 1px }"}},
		{Name: "a screen's cutout", Files: map[string]string{"a.css": ".a { padding-left: max(1rem, env(safe-area-inset-left)); padding: 0 env(safe-area-inset-right) 0 env(safe-area-inset-left) }"}},
		{Name: "a sheet of paper", Files: map[string]string{"a.css": "@page { margin-left: 2cm }"}},
		{Name: "each kind of side", Files: map[string]string{"a.css": ".a {\nleft: 0;\nmargin-top: 0;\npadding-right: 0;\nborder-bottom: 0;\nborder-left-color: red;\nborder-top-left-radius: 0 }"}, Want: []string{
			"a.css:2: left" + side + "inset-inline-start",
			"a.css:3: margin-top" + side + "margin-block-start",
			"a.css:4: padding-right" + side + "padding-inline-end",
			"a.css:5: border-bottom" + side + "border-block-end",
			"a.css:6: border-left-color" + side + "border-inline-start-color",
			"a.css:7: border-top-left-radius" + side + "border-start-start-radius",
		}},
		{Name: "four values that differ", Files: map[string]string{"a.css": ".a { padding: 0 1rem 0 calc(1rem + 2px) }\n.b { border-width: 0 1px 0 0 }"}, Want: []string{
			"a.css:1: the four values of padding set its left and right apart; use padding-block and padding-inline",
			"a.css:2: the four values of border-width set its left and right apart; use border-block-width and border-inline-width",
		}},
	})
}
