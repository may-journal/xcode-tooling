package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0021_2(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "an outline", Files: map[string]string{"a.html": `<body><h1>A</h1><h2>B</h2><h3>C</h3><h2>D</h2><template><h1>E</h1></template>`}},
		{Name: "one of two titles", Files: map[string]string{"a.html": `<body>{{if .New}}<h1>New</h1>{{else}}<h1>Edit</h1>{{end}}<h2>B</h2>`}},
		{Name: "a partial with no title", Files: map[string]string{"a.html": `<h3>C</h3><h4>D</h4>`}},
		{Name: "a layout with the title in each page", Files: map[string]string{
			"a.html": "<html>\n{{template \"main\"}}", "b.html": `{{define "main"}}<h1>B</h1>{{end}}`, "c.html": `{{define "main"}}<p>{{end}}`,
		}, Want: []string{"c.html:1: the page has no <h1>; add one that says what the page is"}},
		{Name: "no title", Files: map[string]string{"a.html": "\n<html><body><h2>B</h2>"}, Want: []string{
			"a.html:2: the page has no <h1>; add one that says what the page is",
		}},
		{Name: "two titles", Files: map[string]string{"a.html": "<body><h1>A</h1>\n<h1>B</h1>", "b.html": `<body>{{range .All}}<h1>{{.}}</h1>{{end}}`}, Want: []string{
			"a.html:2: the page has more than one <h1>; keep the one that names the page, and make this an <h2>",
			"b.html:1: the page has more than one <h1>; keep the one that names the page, and make this an <h2>",
		}},
		{Name: "a level left out", Files: map[string]string{"a.html": "<body><h2>Z</h2><h1>A</h1>\n<h3>B</h3>\n<p role=heading aria-level=5>C</p><p role=heading>D</p>"}, Want: []string{
			"a.html:1: <h2> comes before the <h1>; start the page with its <h1>, or make this plain text",
			"a.html:2: <h3> follows <h1>; make it an <h2>, and size it in the stylesheet",
			"a.html:3: <h5> follows <h3>; make it an <h4>, and size it in the stylesheet",
		}},
	})
}
