package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_6(t *testing.T) {
	const (
		side    = " names a side of the screen, which is wrong where text runs the other way; use "
		word    = " a side of the screen, which is wrong where text runs the other way; use "
		corners = "the values of border-radius set its left and right apart; use border-start-start-radius and the like, one for each corner"
	)
	kittest.Table(t, rule, []kittest.Case{
		{Name: "logical sides", Files: map[string]string{"a.css": ".a { margin-inline-start: 1rem; inset-block: 0 auto; border-block-end: 1px solid; padding: 1rem 2rem }"}},
		{Name: "words that are no side here", Files: map[string]string{"a.css": ".a { --left: 1px; border-radius: 1px 1px 0 0; background-position: left; transform-origin: right; transition: left 1s; border-collapse: collapse; margin: 0 1px 2px 1px }"}},
		{Name: "logical words", Files: map[string]string{"a.css": ".a { text-align: start; float: inline-start; clear: both; justify-content: end; scroll-margin-block-start: 1rem; scroll-padding: 0 1rem; border-start-start-radius: 1px }"}},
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
		{Name: "scroll sides and every corner", Files: map[string]string{"a.css": ".a {\nscroll-margin-top: 0;\nscroll-padding-left: 0;\nborder-bottom-right-radius: 0;\nright: auto }"}, Want: []string{
			"a.css:2: scroll-margin-top" + side + "scroll-margin-block-start",
			"a.css:3: scroll-padding-left" + side + "scroll-padding-inline-start",
			"a.css:4: border-bottom-right-radius" + side + "border-end-end-radius",
			"a.css:5: right" + side + "inset-inline-end",
		}},
		{Name: "words for a side", Files: map[string]string{"a.css": ".a {\ntext-align: Left;\nfloat: right;\nclear: left;\njustify-content: safe right }"}, Want: []string{
			"a.css:2: text-align is left," + word + "text-align: start",
			"a.css:3: float is right," + word + "float: inline-end",
			"a.css:4: clear is left," + word + "clear: inline-start",
			"a.css:5: justify-content is right," + word + "justify-content: end",
		}},
		{Name: "corners that differ from left to right", Files: map[string]string{"a.css": ".a { border-radius: 0 2px 2px 0 }\n.b { border-radius: 1px 2px }\n.c { border-radius: 1px / 1px 2px 1px }\n.d { border-radius: 1px 1px 2px }"}, Want: []string{
			"a.css:1: " + corners, "a.css:2: " + corners, "a.css:3: " + corners, "a.css:4: " + corners,
		}},
		{Name: "four values that differ", Files: map[string]string{"a.css": ".a { padding: 0 1rem 0 calc(1rem + 2px) }\n.b { border-width: 0 1px 0 0 }"}, Want: []string{
			"a.css:1: the values of padding set its left and right apart; use padding-block and padding-inline",
			"a.css:2: the values of border-width set its left and right apart; use border-block-width and border-inline-width",
		}},
	})
}
