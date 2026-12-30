package page

import (
	"slices"
	"strings"
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// shown writes a Doc as one line, with each element's attributes that are always
// there marked by a star.
func shown(n *Node) string {
	if n.Name == "" {
		return strings.TrimSpace(n.Text + inside(n))
	}
	return n.Name + "(" + inside(n) + ")"
}

// inside writes what an element holds, attributes first.
func inside(n *Node) string {
	var parts []string
	for _, a := range n.Attrs() {
		parts = append(parts, shownAttr(n, a))
	}
	for _, kid := range n.kids {
		if text := shown(kid); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

// shownAttr writes one attribute.
func shownAttr(n *Node, a Attr) string {
	if n.Has(a.Name) {
		return a.Name + "*=" + a.Value
	}
	return a.Name + "=" + a.Value
}

func Test0020_1(t *testing.T) {
	for name, c := range map[string]struct{ html, want string }{
		"attributes":         {`<A HREF=/x title='a > b' hidden data-n = "1">Go</A>`, `a(href*=/x title*=a > b hidden*= data-n*=1 Go)`},
		"entities":           {`<a title="&quot;&amp;">`, `a(title*="&)`},
		"a lone less than":   {`<p>1 < 2</p>`, `p(1 < 2)`},
		"comments":           {`a<!-- <b> --><!-->b<!--->c<!-- x --!>d`, `a b c d`},
		"an open comment":    {`a<!-- <b>`, `a`},
		"other declarations": {`<!DOCTYPE html><?xml?></ x><!x>`, `!doctype()`},
		"scripts":            {`<script>if (a<b) "<p>{{"</script><p>`, `script(if (a<b) "<p>{{") p()`},
		"titles":             {`<title><b>{{.Name}}</title><p>`, `title(<b> {{.Name}}) p()`},
		"voids":              {`<p><br/><img>x</p>y`, `p(br() img() x) y`},
		"a slash on a box":   {`<div/>x`, `div(x)`},
		"a slash in a shape": {`<svg><path/><g/>x</svg>`, `svg(path() g() x)`},
		"a stray end":        {`<p>a</b>b</p>c`, `p(a b) c`},
		"an open link":       {`<a>x<a>y`, `a(x) a(y)`},
		"no end":             {`<p title="a`, `p(title*=a)`},
		"an odd equals":      {`<p =a b=>c`, `p(=a*= b*= c)`},
	} {
		t.Run(name, func(t *testing.T) {
			if got := shown(build("a.html", lex("a.html", c.html)).root); got != c.want {
				t.Errorf("\n got %s\nwant %s", got, c.want)
			}
		})
	}
}

func Test0020_2(t *testing.T) {
	for name, c := range map[string]struct{ html, want string }{
		"output":               {`<p>{{ .Name }}</p>`, `p({{ .Name }})`},
		"silent":               {"<p>{{/* <b> }} */}}{{- $x := 1 -}}{{$x = 2}}{{$x:=3}}{{break}}</p>", `p()`},
		"braces in a string":   {"<p>{{print \"}}\\\"\" `}}`}}</p>", "p({{print \"}}\\\"\" `}}`}})"},
		"never closed":         {`<p>{{ a</p>`, `p({{ a)`},
		"another language":     {`<p>{{ it's }}</p>`, `p({{ it's }})`},
		"quotes in a value":    {`<a title="{{index .M "a"}}">`, `a(title*={{index .M "a"}})`},
		"a bare value":         {`<a id=x{{.N}} href={{if .A}}/a{{else}}/b{{end}}>`, `a(id*=x{{.N}} href*={{if .A}}/a{{else}}/b{{end}})`},
		"a name that changes":  {`<a data-{{.N}}="x">`, `a(data-{{.n}}*=x)`},
		"one arm":              {`<a {{if .A}}id=x{{end}} b>`, `a(id=x b*=)`},
		"both arms":            {`<a {{if .A}}id="x" c{{else}}id=y{{end}}>`, `a(id*=x c= id*=y)`},
		"a chain that may end": {`<a {{if .A}}id=x{{else if .B}}id=y{{end}}>`, `a(id=x id=y)`},
		"no space":             {`<a {{if(eq .A 1)}}id=x{{else}}id=y{{end}}>{{iffy}}{{template"b"}}`, `a(id*=x id*=y {{iffy}})`},
		"a whole chain":        {`<a {{if .A}}id=x{{else if .B}}id=y{{else}}id=z{{end}}>`, `a(id*=x id*=y id*=z)`},
		"a stray end":          {`<a {{end}} b>{{end}}{{else}}`, `a(b*=)`},
		"tags in two arms":     {`{{if .A}}<a>{{else}}<b>{{end}}x{{if .A}}</a>{{else}}</b>{{end}}y`, `a(x) b() y`},
	} {
		t.Run(name, func(t *testing.T) {
			if got := shown(build("a.html", lex("a.html", c.html)).root); got != c.want {
				t.Errorf("\n got %s\nwant %s", got, c.want)
			}
		})
	}
}

func Test0020_3(t *testing.T) {
	for name, c := range map[string]struct{ files, want []string }{
		"a file by its name": {
			[]string{`<body>{{template "b.html" .}}</body>`, `<p>b</p>`},
			[]string{"a.html: body(p(b))"},
		},
		"a tag that two files share": {
			[]string{`{{template "top"}}<p>{{template "end"}}`, `{{define "top"}}<body>{{end}}{{define "end"}}</body>{{end}}`},
			[]string{"a.html: body(p())", "b.html: "},
		},
		"a page for each file that fills it": {
			[]string{`<body>{{block "main" .}}none{{end}}</body>`, `{{define "main"}}b{{end}}`, `{{define "main"}}c{{end}}`},
			[]string{"b.html: body(b)", "c.html: body(c)", "b.html: ", "c.html: ", "a.html: none"},
		},
		"a page that fills its own layout": {
			[]string{`{{define "main"}}a{{end}}{{template "all"}}`, `{{define "main"}}b{{end}}{{template "all"}}`, `{{define "all"}}<p>{{template "main"}}{{end}}`},
			[]string{"a.html: p(a)", "b.html: p(b)", "c.html: "},
		},
		"a block that nothing replaces": {
			[]string{`<p>{{block "main" .}}{{if .A}}x{{end}}{{end}}y`}, []string{"a.html: p(x y)"},
		},
		"a template that shows itself": {
			[]string{`{{define "a"}}<p>{{template "a"}}{{end}}`, `{{define "b"}}b{{template "c"}}{{end}}{{define "c"}}c{{template "b"}}{{end}}`},
			[]string{"a.html: ", "a.html: p()", "b.html: ", "b.html: b c"},
		},
		"a define that never ends": {[]string{`x{{define "a"}}`}, []string{"a.html: x", "a.html: "}},
		"a name that no file has":  {[]string{`x{{template "a"}}`}, []string{"a.html: x"}},
	} {
		t.Run(name, func(t *testing.T) {
			var files []kit.File
			for i, text := range c.files {
				files = append(files, kit.File{Path: string(rune('a'+i)) + ".html", Text: text})
			}
			var got []string
			for _, doc := range docs(files) {
				got = append(got, doc.File+": "+shown(doc.root))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

func Test0020_4(t *testing.T) {
	doc := build("a.html", lex("a.html", `<a>
{{if .A}}<b>{{else}}<i>{{if .B}}<u>{{end}}{{end}}
{{range .C}}<p>{{else}}<q>{{end}}`))
	var apart []string
	for _, one := range doc.Elements() {
		for _, other := range Where(doc.Elements(), func(n *Node) bool { return !n.Meets(one) }) {
			apart = append(apart, one.Name+other.Name)
		}
	}
	repeated := Where(doc.Elements(), (*Node).Repeats)[0].Name
	if got := strings.Join(append(apart, repeated), " "); got != "bi bu ib ub pq qp p" {
		t.Errorf("never together, then the first repeated: %s", got)
	}
}

func Test0020_5(t *testing.T) {
	for html, want := range map[string]string{
		`<a> Read <b>more</b>&nbsp;</a>`:                                  "Read more",
		`<a><img alt="Home"><span aria-hidden="true">x</span></a>`:        "Home",
		`<a><svg><title>Close</title></svg></a>`:                          "Close",
		`<a>{{.Name}}{{if .X}}{{end}}</a>`:                                "{{.Name}}",
		`<a aria-label="One" title="Two">Three</a>`:                       "One",
		`<a title="Two"><script>x</script><i hidden>y</i></a>`:            "Two",
		`<a aria-labelledby="b c d">x</a><b id=b>B</b><i id=c>C</i>`:      "B C",
		`<a aria-labelledby="{{.ID}}"></a>`:                               "{{.ID}}",
		`<label for=e>Name</label><input id=e>`:                           "Name",
		`<label>Kind <select><option>x</select></label>`:                  "Kind",
		`<input type=submit>`:                                             "submit",
		`<input type=button value=Go>`:                                    "Go",
		`<input type=image alt=Go>`:                                       "Go",
		`<input value=x placeholder=y>`:                                   "",
		`<label for="">Name</label><input id="">`:                         "",
		`<button><span aria-label="Shut">x</span></button><p>Outside</p>`: "Shut",
	} {
		doc := build("a.html", lex("a.html", html))
		if got := doc.AccessibleName(doc.Elements("a", "input", "select", "button")[0]); got != want {
			t.Errorf("%s: got %q, want %q", html, got, want)
		}
	}
}
