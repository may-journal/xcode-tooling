package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0025_3(t *testing.T) {
	const ending = ": this is a JavaScript file; write it in TypeScript, and keep what the build makes of it out of git"
	kittest.Table(t, rule, []kittest.Case{
		{Name: "TypeScript, data and names that only look alike", Files: map[string]string{"a.ts": "", "a.tsx": "", "a.json": "{}", "js": "", "a.js.md": ""}},
		{Name: "each kind of JavaScript", Files: map[string]string{"a.js": "", "b.mjs": "", "c/d.cjs": "", "e.jsx": "", "f.min.JS": ""}, Want: []string{
			"a.js" + ending, "b.mjs" + ending, "c/d.cjs" + ending, "e.jsx" + ending, "f.min.JS" + ending,
		}},
	})
}
