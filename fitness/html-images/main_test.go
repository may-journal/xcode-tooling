package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0022_5(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a whole image", Files: map[string]string{"a.html": `<img alt="A cat" width=2 height="10"><img alt width="{{.W}}" height="{{.H}}">`}},
		{Name: "sizes in both arms", Files: map[string]string{"a.html": `<img alt="" {{if .Big}}width=9 height=9{{else}}width=1 height=1{{end}}>`}},
		{Name: "nothing but an address", Files: map[string]string{"a.html": "\n<img src=a.png>"}, Want: []string{
			"a.html:2: <img> has no alt; say what it shows, or write alt=\"\" for decoration",
			"a.html:2: <img> has no height; give its size in pixels, and scale it in the stylesheet",
			"a.html:2: <img> has no width; give its size in pixels, and scale it in the stylesheet",
		}},
		{Name: "a size with a unit", Files: map[string]string{"a.html": `<img alt="" width="100%" height="0">`}, Want: []string{
			"a.html:1: <img> has the height \"0\"; write a whole number of pixels, with no unit",
			"a.html:1: <img> has the width \"100%\"; write a whole number of pixels, with no unit",
		}},
		{Name: "alt text in one arm", Files: map[string]string{"a.html": `<img {{with .Alt}}alt="{{.}}"{{end}} width=1 height=1>`}, Want: []string{
			"a.html:1: <img> has no alt; say what it shows, or write alt=\"\" for decoration",
		}},
	})
}
