package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0021_4(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "live references", Files: map[string]string{"a.html": `<body><label for="a">A</label><input id="a" aria-describedby="b c"><p id="b">B</p><p id="c">C</p>
			<a href="#b">B</a><a href="#top">Up</a><a href="#">x</a><a href="/x#gone">x</a><template><p id="a"></p></template>`}},
		{Name: "an ID in each arm", Files: map[string]string{"a.html": `<body>{{if .A}}<p id="a"></p>{{else}}<b id="a"></b>{{end}}`}},
		{Name: "IDs that actions write", Files: map[string]string{"a.html": `<body>{{range .All}}<label for="row-{{ .ID }}">x</label><input id="row-{{ .ID }}">{{end}}
			<a href="#row-1">1</a><p aria-controls="{{ .Any }}" aria-owns="{{if .A}}x{{else}}y{{end}}"></p>`}},
		{Name: "a fragment that points into its page", Files: map[string]string{"a.html": `<button aria-controls="list"></button>`, "b.html": `<body><ul id="list"></ul>`}},
		{Name: "repeats", Files: map[string]string{"a.html": "<body><p id=a></p>\n<p id=a></p>\n{{range .All}}<p id=b></p>{{end}}{{template \"b.html\"}}{{template \"b.html\"}}", "b.html": `<p id=c></p>`}, Want: []string{
			"a.html:2: the ID \"a\" is also at a.html:1; give each element its own ID, or use a class",
			"a.html:3: the ID \"b\" sits in a {{range}}, which repeats it; give each element its own ID, or use a class",
			"b.html:1: the ID \"c\" is on the page more than once; give each element its own ID, or use a class",
		}},
		{Name: "dead references", Files: map[string]string{"a.html": "<body><label for=x>A</label>\n<p id=a aria-labelledby='a y'></p>\n<a href='#z%20z'>x</a>\n<p id='row-{{.ID}}' aria-owns='rows'></p>", "b.html": `<p id="x">`}, Want: []string{
			"a.html:1: the for of <label> points at the ID \"x\", which no element has; fix the ID, or add the element",
			"a.html:2: the aria-labelledby of <p> points at the ID \"y\", which no element has; fix the ID, or add the element",
			"a.html:3: the href of <a> points at the ID \"z z\", which no element has; fix the ID, or add the element",
			"a.html:4: the aria-owns of <p> points at the ID \"rows\", which no element has; fix the ID, or add the element",
		}},
	})
}
