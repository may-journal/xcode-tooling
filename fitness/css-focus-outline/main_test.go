package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0024_4(t *testing.T) {
	const lost = " loses its focus outline and shows nothing in its place; delete this, or draw an outline, border, background or box-shadow in a :focus-visible rule that wins over it"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "an outline that stays", Files: map[string]string{"a.css": ":focus-visible { outline: 3px solid var(--ink); outline-offset: 0 }"}},
		{Name: "elements that show no focus", Files: map[string]string{"a.css": ".a:focus .b { outline: 0 } .c::after { outline: 0 } .d:disabled { outline: 0 } .e:not(:focus-visible) { outline: 0 }"}},
		{Name: "a bare rule that a focus rule wins over", Files: map[string]string{"a.css": "* { outline: 0 }\n.nav .a:hover { outline: none }\n.b { outline: none }\n:focus-visible { outline: 3px solid }\n.nav .a:focus-visible { box-shadow: 0 0 0 3px }"}},
		{Name: "a bare rule in an earlier layer", Files: map[string]string{
			"a.css": "@layer reset, focus;\n@layer reset { button:hover { outline: none } }", "b.css": "@layer focus { :focus-visible { outline: 3px solid } }"}},
		{Name: "a bare rule that the browser's outline wins over", Files: map[string]string{"a.css": "button { outline: 0 }\nbutton:focus-visible { outline: revert }"}},
		{Name: "a list in :is()", Files: map[string]string{"a.css": "a, button { outline: none }\n:is(a, button):focus-visible { outline: 3px solid }\n.b { outline: 0 }\n.b:is(:focus, :focus-visible) { outline: 3px solid }"}},
		{Name: "a list in a list", Files: map[string]string{"a.css": "button { outline: 0 }\n.nav a { outline: 0 }\n:is(:where(button, p), .nav a):focus-visible { outline: 3px solid }"}},
		{Name: "a :where() that still wins", Files: map[string]string{"a.css": ":where(a, button) { outline: 0 }\n:where(button):focus-visible { outline: 3px solid }\n:where(a:focus-visible) { outline: 3px solid }"}},
		{Name: "a :where() that is too light", Files: map[string]string{"a.css": "button { outline: 0 }\n:where(a, button:focus-visible) { outline: 3px solid }"}, Want: []string{"a.css:1: button" + lost}},
		{Name: "an :is() as heavy as its heaviest", Files: map[string]string{"a.css": ":is(#a, button) { outline: 0 }\nbutton:focus-visible, #a:focus-visible { outline: 3px solid }"}, Want: []string{"a.css:1: :is(#a, button)" + lost}},
		{Name: "a list that leaves one out", Files: map[string]string{"a.css": ":is(a, button) { outline: 0 }\n:is(a, p):focus-visible { outline: 3px solid }"}, Want: []string{"a.css:1: :is(a, button)" + lost}},
		{Name: "a ring on the parent of a field", Files: map[string]string{
			"reset.css": "input, textarea.wide, select:focus { outline: none }", "field.css": ".field:focus-within { border-color: var(--ink) }"}},
		{Name: "a ring on the parent that has the field", Files: map[string]string{
			"a.css": "input { outline: 0 }\n.box { outline: 0 }\nlabel:has(.icon):has(> :is(input, .box):focus-visible) .ring { box-shadow: 0 0 0 3px }"}},
		{Name: "a ring on the parent of a class", Files: map[string]string{"a.css": ".text { outline: 0 }\n.field:has(input:focus-visible) { outline: 3px solid }"}},
		{Name: "a ring on the parent of what is no field", Files: map[string]string{"a.css": "* { outline: 0 }\nbutton.x { outline: 0 }\na { outline: 0 }\n.field:focus-within { outline: 3px solid }"}, Want: []string{
			"a.css:1: *" + lost, "a.css:2: button.x" + lost, "a.css:3: a" + lost}},
		{Name: "a ring in another file than the class", Files: map[string]string{"a.css": ".text { outline: 0 }", "b.css": ".field:focus-within { outline: 3px solid }"}, Want: []string{"a.css:1: .text" + lost}},
		{Name: "a ring that does not show", Files: map[string]string{"a.css": "input { outline: 0 }\n.field:focus-within { outline: 3px solid transparent; box-shadow: none; color: red }"}, Want: []string{"a.css:1: input" + lost}},
		{Name: "a ring for another field", Files: map[string]string{"a.css": "input { outline: 0 }\n.field:has(select:focus-visible) { outline: 3px solid }\n.menu:not(:focus-within) { outline: 3px solid }"}, Want: []string{"a.css:1: input" + lost}},
		{Name: "a field that loses its outline while its parent has it", Files: map[string]string{"a.css": ".field:has(:focus-visible) input { outline: 0 }"}, Want: []string{"a.css:1: .field:has(:focus-visible) input" + lost}},
		{Name: "bare rules", Files: map[string]string{"a.css": "* { outline: 0 }\n.before { outline: none; box-shadow: 0 1px 3px }\n.before.wide:focus-visible { outline: 3px solid }"}, Want: []string{"a.css:1: *" + lost, "a.css:2: .before" + lost}},
		{Name: "a bare rule that wins by weight, place or force", Files: map[string]string{
			"a.css": ":focus-visible { outline: 3px solid }\n.a { outline: 0 }\n.b .c { outline: 0 }\nb { outline: 0 !important }",
		}, Want: []string{"a.css:2: .a" + lost, "a.css:3: .b .c" + lost, "a.css:4: b" + lost}},
		{Name: "a bare rule in a later layer", Files: map[string]string{"a.css": "@layer one, two; @layer one { :focus-visible { outline: 3px solid } }\n@layer two { button { outline: 0 } }"}, Want: []string{"a.css:2: button" + lost}},
		{Name: "a replacement in the rule", Files: map[string]string{"a.css": ".a:focus-visible { outline: none; box-shadow: 0 0 0 3px var(--ink) }\n.b:focus { outline: 0; border-color: var(--ink) }"}},
		{Name: "a clear outline for forced colors", Files: map[string]string{"a.css": ".a:focus { outline: 2px solid transparent; box-shadow: 0 0 0 3px var(--ink) }"}},
		{Name: "a replacement on a child", Files: map[string]string{"a.css": ".a:focus-visible { outline: none }\n.a:focus-visible .b { outline: 3px solid }\n.c:focus-visible { outline: none; > .d { outline: 3px solid } }"}},
		{Name: "focus that leaves it to focus-visible", Files: map[string]string{"a.css": ":focus { outline: none }\n:focus-visible { outline: 3px solid }\n.a:focus:not(:focus-visible) { outline: none }"}},
		{Name: "a ring that only some screens draw", Files: map[string]string{"a.css": "button { outline: none }\n@media (forced-colors: active) { :focus-visible { outline: 3px solid !important } .field:focus-within { outline: 3px solid } }\ninput { outline: 0 }"}, Want: []string{"a.css:1: button" + lost, "a.css:3: input" + lost}},
		{Name: "a ring on every screen that loses one", Files: map[string]string{"a.css": "@media (hover) { .a { outline: 0 } .a:focus-visible { outline: 3px solid } }\nb { outline: 0 }\n@media screen { @supports selector(:focus-visible) { b:focus-visible { outline: 3px solid } } }"}},
		{Name: "a border with no width", Files: map[string]string{"a.css": "a { outline: none }\na:focus-visible { border: 0 solid blue }"}, Want: []string{"a.css:1: a" + lost}},
		{Name: "a border on one side, or a picture", Files: map[string]string{"a.css": "a { outline: none }\na:focus-visible { border-width: 0 0 2px }\nb { outline: none }\nb:focus-visible { background: url(ring.svg) 0 0 }"}},
		{Name: "none", Files: map[string]string{"a.css": ".a:focus,\n.b:hover {\n  outline: none;\n}"}, Want: []string{"a.css:3: .a:focus" + lost, "a.css:3: .b:hover" + lost}},
		{Name: "no width", Files: map[string]string{"a.css": ".a:focus-visible { outline-width: 0px }"}, Want: []string{"a.css:1: .a:focus-visible" + lost}},
		{Name: "two rules on one line", Files: map[string]string{"a.css": ".a { outline: 0 } .a:focus { outline: 3px solid } .b:focus { outline: 3px solid } .b:focus { outline: 0 }"}, Want: []string{"a.css:1: .b:focus" + lost}},
		{Name: "an outline drawn first and then removed", Files: map[string]string{"a.css": ".a:focus { outline: 3px solid; outline-style: none }"}, Want: []string{"a.css:1: .a:focus" + lost}},
		{Name: "a replacement that does not show", Files: map[string]string{"a.css": ".a:focus { outline: 0; border: 0; box-shadow: none; background: transparent; border-radius: 4px }"}, Want: []string{"a.css:1: .a:focus" + lost}},
		{Name: "an outline that a stronger rule removes", Files: map[string]string{"a.css": ":focus-visible { outline: 3px solid }\nh1:focus-visible { outline: none }"}, Want: []string{"a.css:2: h1:focus-visible" + lost}},
		{Name: "a nested state", Files: map[string]string{"a.css": ".a {\n  &:is(:focus) { @media (hover) { outline: 0 } }\n}"}, Want: []string{"a.css:2: .a:is(:focus)" + lost}},
	})
}
