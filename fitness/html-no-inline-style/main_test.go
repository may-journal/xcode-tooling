package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0022_1(t *testing.T) {
	const (
		element   = "a <style> element holds styles inside the page; move them to a stylesheet, and load it with <link rel=\"stylesheet\">"
		attribute = " has a style attribute; give it a class, and style the class in a stylesheet"
	)
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a class", Files: map[string]string{"a.html": `<link rel="stylesheet" href="a.css"><p class="style" data-style="x">style="x"</p><!-- <p style="x"> -->`}},
		{Name: "an attribute", Files: map[string]string{"a.html": "<p>\n<b\n STYLE=''>"}, Want: []string{"a.html:3: <b>" + attribute}},
		{Name: "an element", Files: map[string]string{"a.html": "<head>\n<style>p{}</style>"}, Want: []string{"a.html:2: " + element}},
		{Name: "one arm of a template", Files: map[string]string{"a.gohtml": `<p {{if .Wide}}style="width: {{.W}}"{{end}}>`}, Want: []string{"a.gohtml:1: <p>" + attribute}},
		{Name: "a partial that two pages show", Files: map[string]string{
			"a.html": `{{template "p"}}`, "b.html": `{{template "p"}}`, "p.html": `{{define "p"}}<i style="x">{{end}}`,
		}, Want: []string{"p.html:1: <i>" + attribute}},
		{Name: "a script that writes one", Files: map[string]string{"a.html": `<script type="module">x = '<p style="a">'</script>`}},
	})
}
