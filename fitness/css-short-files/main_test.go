package main

import (
	"strings"
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0023_8(t *testing.T) {
	const long = "; move each component to a file of its own"
	two := func(at, one, other string) string {
		return "a.css:" + at + ": " + one + " and " + other + " are two components, which style nothing of each other; move " + other + " to a file of its own"
	}
	kittest.Table(t, rule, []kittest.Case{
		{Name: "the most lines", Files: map[string]string{"a.css": strings.Repeat("\n", 200)}},
		{Name: "one component with its states", Files: map[string]string{"a.css": ".card { top: 0; h2 { top: 0 } }\n.card__title {}\n.is-open .card {}\n.card.is-wide > p {}\n@media print { .card p {} }"}},
		{Name: "a component with a state of the page", Files: map[string]string{"a.css": "html.busy {}\n.card p {}\n.busy .card {}\n.busy p {}\n:root.dark .card a {}\n.is-open p {}"}},
		{Name: "utilities", Files: map[string]string{"a.css": ".stack > * + * {}\n.stack-wide {}\n.sr-only:not(:focus) {}\n.row {}"}},
		{Name: "elements", Files: map[string]string{"a.css": "a:hover {} nav ul {} main > p {}"}},
		{Name: "a line too many", Files: map[string]string{"a.css": strings.Repeat("\n", 201)}, Want: []string{"a.css:201: the file has 201 lines, and 200 is the most" + long}},
		{Name: "two components", Files: map[string]string{"a.css": ".card p {}\n.card a {}\n.menu {}\n.menu a {}"}, Want: []string{two("3", ".card", ".menu")}},
		{Name: "two components that answer to one state", Files: map[string]string{"a.css": "body.busy {}\n.busy .card p {}\n.busy .menu p {}\n.is-open .card {}\n.is-open .menu {}"}, Want: []string{two("3", ".card", ".menu")}},
		{Name: "two components named by part", Files: map[string]string{"a.css": ".card__title {}\n.menu--wide .menu__item {}"}, Want: []string{two("2", ".card", ".menu")}},
	})
}
