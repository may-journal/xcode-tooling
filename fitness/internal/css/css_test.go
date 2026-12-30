package css

import (
	"slices"
	"strings"
	"testing"
)

func parse(t *testing.T, text string) *File {
	t.Helper()
	file, err := Parse("a.css", text)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func Test0023_1(t *testing.T) {
	cases := map[string]struct {
		css  string
		want string
	}{
		"a comment is no space":         {"a{top/**/:1px/* ; } */;left:2px}", "top=1px left=2px"},
		"a string holds any mark":       {`a{content:"};{\"";top:0}`, `content="};{\"" top=0`},
		"a bare address holds a ;":      {"a{background:url(data:x;y,{z}/*q*/);top:0}", "background=url(data:x;y,{z}/*q*/) top=0"},
		"a custom property holds a {}":  {"a{--x:{a:b;c:d};--Y:;top:0}", "--x={a:b;c:d} --Y= top=0"},
		"a pseudo-class is no property": {"a{b:hover{top:0}color:red}", "color=red top=0"},
		"a missing ) ends with its {}":  {"a{top:calc(1px}b{left:0}", "top=calc(1px left=0"},
		"a comment that never ends":     {"a{top:0}/* b{left:0}", "top=0"},
		"text without a colon":          {"a{oops;top:0}", "top=0"},
		"a template writes a value":     {"a{width:{{printf \"%d}\" .W}}px;{{if .X}}top:0{{end}}}", "width={{printf \"%d}\" .W}}px top=0"},
		"a template comment":            {"{{/* a{ */}}a{top:0}", "top=0"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, decl := range parse(t, c.css).Decls() {
				got = append(got, decl.Name+"="+Text(decl.Value))
			}
			if strings.Join(got, " ") != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func Test0023_2(t *testing.T) {
	file := parse(t, ".a, .b:is(p, q) { &:hover > i {} .c & {} @media print { + u {} } }\n@keyframes k { 50% {} }")
	var got []string
	for _, rule := range file.Rules() {
		for _, selector := range rule.Selectors() {
			got = append(got, Spelled(selector))
		}
	}
	want := []string{
		".a", ".b:is(p, q)", ".a:hover>i", ".b:is(p, q):hover>i", ".c .a", ".c .b:is(p, q)",
		".a", ".b:is(p, q)", ".a+u", ".b:is(p, q)+u",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
	checkWeights(t)
	checkExpand(t)
}

func checkWeights(t *testing.T) {
	t.Helper()
	for selector, want := range map[string]Weight{
		"#a .b[c]:hover p::before":            {1, 3, 2},
		"*:where(#a) > :not(.b, #c d)":        {1, 0, 1},
		":is(a, .b):nth-child(2n + 1):before": {0, 2, 1},
	} {
		if got := WeightOf(scan(selector)); got != want {
			t.Errorf("%s weighs %v, want %v", selector, got, want)
		}
	}
}

func Test0023_3(t *testing.T) {
	file := parse(t, "/* one\n two */\na {\n  content: 'a\\\nb';\n  top: 0;\n}\n")
	if file.Lines != 7 || file.Decls()[1].Line != 6 {
		t.Errorf("%d lines, with top on line %d", file.Lines, file.Decls()[1].Line)
	}
}

func Test0023_4(t *testing.T) {
	for css, want := range map[string]string{
		"a{}\nb{":    "a.css:2: the block that opens here never closes; add its }",
		"a{}\n\n } ": "a.css:3: this } closes no block; remove it",
	} {
		if _, err := Parse("a.css", css); err == nil || err.Error() != want {
			t.Errorf("%q gives %v, want %s", css, err, want)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add("a{b:c;d{e:f}}@media x{}#{{.y}}")
	f.Fuzz(func(t *testing.T, text string) {
		if file, err := Parse("a.css", text); err == nil {
			file.Decls()
		}
	})
}

func checkExpand(t *testing.T) {
	t.Helper()
	for selector, want := range map[string]string{
		"a:hover":                         "a:hover",
		".x > :is(a, .n b):where(.c, #d)": ".x>a.c, .x>a#d, .x>.n b.c, .x>.n b#d",
		"i:not(:is(a, b)):is(:is(.c), p)": "i:not(:is(a, b)).c, i:not(:is(a, b))p",
	} {
		var got []string
		for _, one := range Expand(scan(selector)) {
			got = append(got, Spelled(one))
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("%s gives %q, want %s", selector, got, want)
		}
	}
}
