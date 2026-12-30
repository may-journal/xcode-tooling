package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_5(t *testing.T) {
	const (
		fix    = " also moves for a person who asked for less motion; move it into @media (prefers-reduced-motion: no-preference), or turn it off for this selector under reduce"
		slide  = ".a { transition: transform 1s }\n"
		calm   = "@media (prefers-reduced-motion: reduce) "
		layers = "@layer base, calm;\n@layer base { .a, .b::before { transition: top 1s } }\n"
	)
	kittest.Table(t, rule, []kittest.Case{
		{Name: "motion where it is welcome", Files: map[string]string{"a.css": "@media (hover) and (prefers-reduced-motion: no-preference) { .a { transition: all 1s; animation: spin 1s } html { scroll-behavior: smooth } }\n@media not (prefers-reduced-motion: reduce) { .b { transition: top 1s } }\n.c { @media (prefers-reduced-motion:no-preference) { transition: top 1s } }"}},
		{Name: "no motion", Files: map[string]string{"a.css": ".a { transition: none; animation: none; scroll-behavior: auto; transition-delay: 1s; transition-duration: 0s; animation: inherit }\n.b { transition: visibility 0s 1s, top 0s 1s }"}},
		{Name: "a fade", Files: map[string]string{"a.css": ".a { transition: opacity .3s, background-color .3s var(--ease) }\n.b { transition-property: color; transition-duration: 1s }"}},
		{Name: "a fade named in the shorthand", Files: map[string]string{"a.css": ".a { transition: opacity; transition-duration: 1s }\n.b { transition: none; transition-duration: 1s }"}},
		{Name: "a query that turns the question around", Files: map[string]string{"a.css": slide + "@media screen and (not (prefers-reduced-motion: no-preference)) { .a { transition: none } }\n@media screen and (not (prefers-reduced-motion: reduce)) { .b { transition: top 1s } }"}},
		{Name: "the same selector under reduce", Files: map[string]string{"a.css": slide + calm + "{ .a { transition: none } }\n.b { animation: spin 1s; " + calm + "{ animation: none } }"}},
		{Name: "a fade in its place", Files: map[string]string{"a.css": slide + calm + "{ .a { transition: opacity .3s } }"}},
		{Name: "every element in a later layer", Files: map[string]string{"a.css": layers + "@layer calm { " + calm + "{ *, *::before { transition: none } } }"}},
		{Name: "every element in another file", Files: map[string]string{"a.css": slide, "b.css": calm + "{ * { transition-duration: 0.01ms !important } }"}},
		{Name: "a token that reduce sets back", Files: map[string]string{"a.css": ":root { --fast: .2s; --ease: ease-out }\n" + calm + "{ :root { --fast: 0s } }\n.a { transition: transform var(--ease) var(--fast) }"}},
		{Name: "a token with time only where welcome", Files: map[string]string{"a.css": ":root { --fast: 0s } @media (prefers-reduced-motion: no-preference) { :root { --fast: .2s } }\n.a { animation: spin var(--fast) }"}},
		{Name: "a list under reduce", Files: map[string]string{"a.css": ".a, .c .b { transition: top 1s }\n" + calm + "{ :is(.a, .c .b) { transition: none } }\n:where(.d, .e) { animation: spin 1s }\n" + calm + "{ :where(.d), .e { animation: none } }"}},
		{Name: "a broader selector that wins", Files: map[string]string{"a.css": "p.a { animation: spin 1s }\nhtml { scroll-behavior: smooth }\n" + calm + "{ .a { animation: none !important } * { scroll-behavior: auto !important } }"}},
		{Name: "a list too light to win", Files: map[string]string{"a.css": slide + calm + "{ :where(.a, .b) { transition: none } }"}, Want: []string{"a.css:1: transition" + fix}},
		{Name: "a broader selector too light to win", Files: map[string]string{"a.css": "p.a { transition: top 1s }\n" + calm + "{ .a { transition: none } }"}, Want: []string{"a.css:1: transition" + fix}},
		{Name: "a list that leaves one out", Files: map[string]string{"a.css": ":is(.a, .b) { transition: top 1s }\n" + calm + "{ :is(.a, .c) { transition: none } }"}, Want: []string{"a.css:1: transition" + fix}},
		{Name: "each kind", Files: map[string]string{"a.css": ".a {\ntransition: top 1s;\nanimation: spin 1s;\nanimation-timeline: scroll();\nscroll-behavior: smooth;\ntransition-duration: 20ms }"}, Want: []string{
			"a.css:2: transition" + fix, "a.css:3: animation" + fix, "a.css:4: animation-timeline" + fix,
			"a.css:5: scroll-behavior" + fix, "a.css:6: transition-duration" + fix}},
		{Name: "a stop for the wrong people", Files: map[string]string{"a.css": slide + "@media screen and (not (prefers-reduced-motion: reduce)) { .a { transition: none } }"}, Want: []string{"a.css:1: transition" + fix}},
		{Name: "a fade that a later line replaces", Files: map[string]string{"a.css": ".a { transition: opacity; transition-property: top; transition-duration: 1s }"}, Want: []string{"a.css:1: transition-duration" + fix}},
		{Name: "all that may move", Files: map[string]string{"a.css": ".a { transition: .3s }\n.b { transition: opacity 1s, top 1s }"}, Want: []string{"a.css:1: transition" + fix, "a.css:2: transition" + fix}},
		{Name: "a query that asks something else too", Files: map[string]string{"a.css": "@media (prefers-reduced-motion: no-preference), print { " + slide + "}\n.b { transition: top 1s }\n@media (prefers-reduced-motion: reduce) and (hover) { .b { transition: none } }"}, Want: []string{
			"a.css:1: transition" + fix, "a.css:3: transition" + fix}},
		{Name: "a rule that loses to the motion", Files: map[string]string{"a.css": calm + "{ .a { transition: none } * { transition: none } }\n" + slide}, Want: []string{"a.css:2: transition" + fix}},
		{Name: "a rule that misses a pseudo-element", Files: map[string]string{"a.css": layers + "@layer calm { " + calm + "{ * { transition: none } } }"}, Want: []string{"a.css:2: transition" + fix}},
		{Name: "another kind under reduce", Files: map[string]string{"a.css": slide + calm + "{ .a { animation: none } }"}, Want: []string{"a.css:1: transition" + fix}},
		{Name: "a token that nothing sets", Files: map[string]string{"a.css": ".a { transition: top var(--time) }"}, Want: []string{"a.css:1: transition" + fix}},
		{Name: "a token that only other people see", Files: map[string]string{"a.css": ":root { --fast: .2s }\n.a { transition: top var(--fast) }"}, Want: []string{"a.css:2: transition" + fix}},
	})
}
