package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0023_5(t *testing.T) {
	const fix = " is !important; drop it and put the rule in a later @layer, which wins without it"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "the words elsewhere", Files: map[string]string{"a.css": "/* !important */\n.important { content: '!important'; color: var(--important) }"}},
		{Name: "a declaration", Files: map[string]string{"a.css": ".a {\n  color: red;\n  margin: 0 !important;\n}"}, Want: []string{"a.css:3: margin" + fix}},
		{Name: "spaced and in capitals", Files: map[string]string{"a.css": ".a { margin: 0 ! IMPORTANT }"}, Want: []string{"a.css:1: margin" + fix}},
		{Name: "a custom property", Files: map[string]string{"a.css": ".a { --Gap: 1rem!important; }"}, Want: []string{"a.css:1: --Gap" + fix}},
		{Name: "a rule in a rule", Files: map[string]string{"a.css": ".a {\n@media print {\n&:hover { top: 0 !important }}}"}, Want: []string{"a.css:3: top" + fix}},
		{Name: "a Go template", Files: map[string]string{"a.css.tmpl": "{{if .Wide}}\n.a { width: {{.W}}px !important }\n{{end}}"}, Want: []string{"a.css.tmpl:2: width" + fix}},
		{Name: "a file that is no stylesheet", Files: map[string]string{"a.txt": ".a { margin: 0 !important }"}},
	})
}
