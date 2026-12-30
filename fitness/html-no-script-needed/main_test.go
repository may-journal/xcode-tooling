package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0022_3(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a whole page", Files: map[string]string{"a.html": `<script src=a.js defer></script><script type=module>x</script>
			<script type="application/ld+json">{}</script><main><h1>Hi</h1></main><a href="/b">b</a><a href="#c">c</a><a href="{{.URL}}">d</a>`}},
		{Name: "scripts that do not block", Files: map[string]string{"a.html": `<script src=a.js async></script><script type="importmap">{}</script><script type=module src=a.js></script>
			<script src=a.js {{if .Early}}async{{else}}defer{{end}}></script>`}},
		{Name: "content from a template", Files: map[string]string{"a.html": `<main>{{.Body}}</main>`, "b.html": `<main>{{template "c"}}</main>{{define "c"}}<img>{{end}}`}},
		{Name: "a main for a script to fill", Files: map[string]string{"a.html": "<body>\n<main><div id=app> </div><p hidden>x</p><noscript>Turn it on</noscript><script type=module>x</script><!-- x --></main>"}, Want: []string{
			"a.html:2: <main> has no content until a script fills it; write the content into the page, and let a script add to it",
		}},
		{Name: "a main that only sets a variable", Files: map[string]string{"a.html": `<main>{{$x:=1}}</main>`}, Want: []string{
			"a.html:1: <main> has no content until a script fills it; write the content into the page, and let a script add to it",
		}},
		{Name: "scripts that block", Files: map[string]string{"a.html": "<script src=a.js></script>\n<script src=b.js></script>\n<script async>x</script>\n<script src=a.js {{if .Slow}}defer{{end}}></script>"}, Want: []string{
			"a.html:1: a <script> with no defer or async blocks the page; add defer, async or type=\"module\"",
			"a.html:2: a <script> with no defer or async blocks the page; add defer, async or type=\"module\"",
			"a.html:3: an inline <script> blocks the page; move it to a file that loads with defer, or give it type=\"module\"",
			"a.html:4: a <script> with no defer or async blocks the page; add defer, async or type=\"module\"",
		}},
		{Name: "links that lead nowhere", Files: map[string]string{"a.html": "<a>x</a>\n<a href=' # '>x</a>\n<a href>x</a>"}, Want: []string{
			"a.html:1: an <a> has no href; give it a real address, or use a <button> for an action",
			"a.html:2: an <a> has the href \"#\", which leads nowhere; give it a real address, or use a <button> for an action",
			"a.html:3: an <a> has the href \"\", which leads nowhere; give it a real address, or use a <button> for an action",
		}},
	})
}
