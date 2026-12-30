package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_3(t *testing.T) {
	const (
		px    = " is in px, which ignores the text size the reader chose"
		paper = " is in a unit of paper, which ignores the text size the reader chose"
		fix   = "; use rem or em, or a clamp() that starts and ends in them"
	)
	kittest.Table(t, rule, []kittest.Case{
		{Name: "relative sizes", Files: map[string]string{"a.css": ".a { font-size: 1.2rem } .b { font-size: 90% } .c { font-size: larger } .d { font-size: clamp(2rem, 5vw, 4rem) } .e { font-size: calc(1rem + 1vw) }"}},
		{Name: "a token", Files: map[string]string{"a.css": ":root { --title: 2rem; --bar: 52px } .a { font-size: var(--title); height: var(--bar) }"}},
		{Name: "a shorthand", Files: map[string]string{"a.css": ".a { font: 600 1rem/20px serif } .b { font: inherit } .c { font: var(--title)/1.5 serif }"}},
		{Name: "paper", Files: map[string]string{"a.css": "@media print { body { font-size: 11pt } }"}},
		{Name: "px", Files: map[string]string{"a.css": ".a {\n  font-size: 17PX;\n}"}, Want: []string{"a.css:2: the font size 17PX" + px + fix}},
		{Name: "px in a clamp", Files: map[string]string{"a.css": ".a { font-size: clamp(52px, 6vw, 4rem) }"}, Want: []string{"a.css:1: the font size clamp(52px, 6vw, 4rem)" + px + fix}},
		{Name: "px in a shorthand", Files: map[string]string{"a.css": ".a { font:\n 17px/1.47 serif }"}, Want: []string{"a.css:1: the font size 17px" + px + fix}},
		{Name: "px in a token", Files: map[string]string{"a.css": ":root {\n--title: 34px }\n.a { font-size: var(--title) }"}, Want: []string{"a.css:2: the font size --title, 34px," + px + fix}},
		{Name: "px after a template's number", Files: map[string]string{"a.css.tmpl": ".a { font-size: {{.Size}}px }"}, Want: []string{"a.css.tmpl:1: the font size {{.Size}}px" + px + fix}},
		{Name: "points on a screen", Files: map[string]string{"a.css": ".a { font-size: 12pt }"}, Want: []string{"a.css:1: the font size 12pt" + paper + fix}},
		{Name: "the window alone", Files: map[string]string{"a.css": ".a { font-size: 5vw }"}, Want: []string{"a.css:1: the font size 5vw follows the window alone, so zoom does not make it larger" + fix}},
	})
}
