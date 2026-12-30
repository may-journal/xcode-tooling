package script

import (
	"strings"
	"testing"
)

// spelled joins the tokens of a script, with each string in brackets and each element as a dot.
func spelled(text string, isJSX bool) string {
	var parts []string
	for _, t := range lex(text, isJSX) {
		switch {
		case t.Kind == Text:
			parts = append(parts, "["+t.Value+"]")
		case t.Value == "":
			parts = append(parts, ".")
		default:
			parts = append(parts, t.Value)
		}
	}
	return strings.Join(parts, " ")
}

func Test0025_7(t *testing.T) {
	for name, c := range map[string]struct{ text, want string }{
		"division":               {"a / b / c[0] / (d) / 2 / 'x'", "a / b / c [ 0 ] / ( d ) / 2 / [x]"},
		"division after a step":  {"i++ / 2; (a)-- / 3; x = ++/[']/.y", "i ++ / 2 ; ( a ) -- / 3 ; x = ++ /[']/ . y"},
		"a pattern":              {"x = /['\"/]\\/`/g; return /'/", "x = /['\"/]\\/`/g ; return /'/"},
		"a pattern by a bracket": {"if (a) /'/.test(b); } /'/.test(c)", "if ( a ) /'/ . test ( b ) ; } /'/ . test ( c )"},
		"a property as keyword":  {"a.return / b / c", "a . return / b / c"},
		"escapes":                {`'it\'s' "a\"b" '\\' c`, `[it's] [a"b] [\] c`},
		"templates in templates": {"`a${`b${c}` + '}'}d` / 2", "[a] ${ [b] ${ c } . + [}] } . / 2"},
		"a plain template":       {"`a\\`$b` + c", "[a`$b] + c"},
		"comments":               {"#!/bin/x '\na // '\n/* ' */ b /* c", "a b"},
		"a string left open":     {"a = 'b\nc = 'd'", "a = [b] c = [d]"},
		"numbers":                {"1.5e-3.a .5 1_000n", "1.5e-3 . a .5 1_000n"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := spelled(c.text, false); got != c.want {
				t.Errorf("\n got %s\nwant %s", got, c.want)
			}
		})
	}
}

func Test0025_8(t *testing.T) {
	for name, c := range map[string]struct{ text, want string }{
		"text in an element":   {"return <p>Don't {a ? <b/> : `c`} // d</p> / 2", "return { a ? . : [c] } . / 2"},
		"attributes":           {`x = <A.B c="d'>" e={f} {...g} h i=<j/> />`, "x = c [d'>] e { f } { ... g } h i ."},
		"fragments":            {"(<><a></a>'</>)", "( . )"},
		"a generic function":   {"const a = <T,>(b: T) => 'c'; const d = <T extends U>(e: T) => 'f'", "const a = < T , > ( b : T ) => [c] ; const d = < T extends U > ( e : T ) => [f]"},
		"a generic type":       {"type A = <T>(b: T) => void; x = <b>'</b>; 'c'", "type A = < T > ( b : T ) => void ; x = . ; [c]"},
		"a comparison":         {"a < b; c > d; 'e'", "a < b ; c > d ; [e]"},
		"an element with type": {"<A<B<C>> d='e'/>", "d [e] ."},
	} {
		t.Run(name, func(t *testing.T) {
			if got := spelled(c.text, true); got != c.want {
				t.Errorf("\n got %s\nwant %s", got, c.want)
			}
		})
	}
}
