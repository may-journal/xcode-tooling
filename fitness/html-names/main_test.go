package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0022_6(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "named controls", Files: map[string]string{"a.html": `<button>Go</button><a href="/"><img alt="Home"></a><label>Name <input></label>
			<label for="k">Kind</label><select id="k"></select><textarea aria-label="Notes"></textarea><iframe title="Map"></iframe>
			<input type="hidden"><input type="submit"><button>{{.Label}}</button>`}},
		{Name: "a label in another partial", Files: map[string]string{"a.html": `{{template "label"}}<input id="n">`, "b.html": `{{define "label"}}<label for="n">Name</label>{{end}}`}},
		{Name: "nameless controls", Files: map[string]string{"a.html": "<button><svg></svg></button>\n<a href='/'><img alt=''></a>\n<input placeholder='Name'>\n<select><option>x</select>\n<textarea>x</textarea>\n<iframe></iframe>"}, Want: []string{
			"a.html:1: <button> has no accessible name; write text in it, or add an aria-label",
			"a.html:2: <a> has no accessible name; write text in it, or give the image in it alt text",
			"a.html:3: <input> has no accessible name; add a <label> for it, or an aria-label",
			"a.html:4: <select> has no accessible name; add a <label> for it, or an aria-label",
			"a.html:5: <textarea> has no accessible name; add a <label> for it, or an aria-label",
			"a.html:6: <iframe> has no accessible name; say what it holds in a title",
		}},
	})
}
