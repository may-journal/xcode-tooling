package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_4(t *testing.T) {
	const lost = " loses its outline and shows nothing in its place; delete this, or draw an outline, border, background or box-shadow for the same selector"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "an outline that stays", Files: map[string]string{"a.css": ":focus-visible { outline: 3px solid var(--ink); outline-offset: 0 }"}},
		{Name: "a rule without focus", Files: map[string]string{"a.css": ".a { outline: none } .a:focus .b { outline: 0 } .c:focus-within { outline: 0 }"}},
		{Name: "a replacement in the rule", Files: map[string]string{"a.css": ".a:focus-visible { outline: none; box-shadow: 0 0 0 3px var(--ink) }\n.b:focus { outline: 0; border-color: var(--ink) }"}},
		{Name: "a clear outline for forced colors", Files: map[string]string{"a.css": ".a:focus { outline: 2px solid transparent; box-shadow: 0 0 0 3px var(--ink) }"}},
		{Name: "a replacement on a child", Files: map[string]string{"a.css": ".a:focus-visible { outline: none }\n.a:focus-visible .b { outline: 3px solid }\n.c:focus-visible { outline: none; > .d { outline: 3px solid } }"}},
		{Name: "focus that leaves it to focus-visible", Files: map[string]string{"a.css": ":focus { outline: none }\n:focus-visible { outline: 3px solid }\n.a:focus:not(:focus-visible) { outline: none }"}},
		{Name: "none", Files: map[string]string{"a.css": ".a:focus,\n.b:hover {\n  outline: none;\n}"}, Want: []string{"a.css:3: .a:focus" + lost}},
		{Name: "no width", Files: map[string]string{"a.css": ".a:focus-visible { outline-width: 0px }"}, Want: []string{"a.css:1: .a:focus-visible" + lost}},
		{Name: "an outline drawn first and then removed", Files: map[string]string{"a.css": ".a:focus { outline: 3px solid; outline-style: none }"}, Want: []string{"a.css:1: .a:focus" + lost}},
		{Name: "a replacement that does not show", Files: map[string]string{"a.css": ".a:focus { outline: 0; border: 0; box-shadow: none; background: transparent; border-radius: 4px }"}, Want: []string{"a.css:1: .a:focus" + lost}},
		{Name: "an outline that a stronger rule removes", Files: map[string]string{"a.css": ":focus-visible { outline: 3px solid }\nh1:focus-visible { outline: none }"}, Want: []string{"a.css:2: h1:focus-visible" + lost}},
		{Name: "a nested state", Files: map[string]string{"a.css": ".a {\n  &:is(:focus) { @media (hover) { outline: 0 } }\n}"}, Want: []string{"a.css:2: .a:is(:focus)" + lost}},
	})
}
