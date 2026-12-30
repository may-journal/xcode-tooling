package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0021_3(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "clear landmarks", Files: map[string]string{"a.html": `<body><nav aria-label="Main"></nav><nav aria-labelledby="b"><h2 id="b">Pages</h2></nav><main></main>`}},
		{Name: "one of two mains", Files: map[string]string{"a.html": `<body>{{if .A}}<main></main>{{else}}<div role="main"></div>{{end}}`}},
		{Name: "a partial", Files: map[string]string{"a.html": `<p>x</p>`}},
		{Name: "no main", Files: map[string]string{"a.html": `<body><main role="presentation"></main>`}, Want: []string{
			"a.html:1: the page has no <main>; put its content in one, apart from the header, the navigation and the footer",
		}},
		{Name: "a second main in a partial", Files: map[string]string{"a.html": `<body><main>{{template "b.html"}}</main>`, "b.html": "\n<main></main>"}, Want: []string{
			"b.html:2: the page has more than one <main>; keep one, and make this a <section>",
		}},
		{Name: "a nav with no name of their own", Files: map[string]string{"a.html": "<nav>Main</nav>\n<nav aria-label=Main></nav>\n<div role=navigation aria-label=main></div>\n<nav aria-label='{{.A}}'></nav><nav aria-label='{{.A}}'></nav>"}, Want: []string{
			"a.html:1: <nav> has no name; say what it leads to in an aria-label",
			"a.html:3: the page has more than one <nav> named \"main\"; give each its own aria-label",
		}},
	})
}
