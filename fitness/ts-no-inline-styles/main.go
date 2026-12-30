// ts-no-inline-styles keeps every style in a stylesheet.
//
// A style that a script sets beats every rule in the stylesheet. A theme, a
// print rule or a person's own setting can't change it then. A script sets a class
// or a custom property, such as --progress, and the stylesheet decides the rest.
package main

import (
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/script"
)

const fix = "set a class, or a custom property with style.setProperty(\"--name\", value)"

// setters are the methods that set one property of a style by its name.
var setters = map[string]bool{"setProperty": true, "set": true}

var rule = script.Rule("ts-no-inline-styles", func(code *script.Code) []kit.Finding {
	j := &judge{code: code, styles: names(code)}
	for _, a := range code.Accesses() {
		j.access(a)
	}
	for at, token := range code.Tokens {
		if token.Kind == script.Attr && token.Value == "style" {
			j.attribute(at)
		}
	}
	return j.found
})

// judge holds one file, the names it gives to a style, and what breaks the rule.
type judge struct {
	code   *script.Code
	styles map[string]bool
	found  []kit.Finding
}

func (j *judge) fail(at int, what string) {
	j.found = append(j.found, j.code.Finding(at, what+" sets a style from script", fix))
}

func (j *judge) access(a script.Access) {
	if j.isStyle(a.Object) {
		j.member(a)
	}
	if a.Name == "style" && j.setsText(a.Next) {
		j.fail(a.At, "this string")
	}
	if args := j.code.Args(a.Next); len(args) > 0 {
		j.call(a, args[0])
	}
}

// call judges a method that may write a style, by its first argument.
func (j *judge) call(a script.Access, first int) {
	if takesStyle(a.Name, j.code.At(first)) {
		j.fail(a.At, a.Name)
	}
	if len(j.code.AssignArgs(a)) > 0 && j.isStyle(j.code.End(first)) {
		j.fail(a.At, "Object.assign")
	}
}

// member judges what the code does with a property of a style.
func (j *judge) member(a script.Access) {
	if j.code.Assigned(a.Next) {
		j.fail(a.At, strings.TrimSuffix("style."+a.Name, "."))
	}
	args := j.code.Args(a.Next)
	if len(args) > 0 && setters[a.Name] && !j.isCustom(args[0]) {
		j.fail(a.At, a.Name)
	}
}

// takesStyle reports whether a call writes the style attribute.
func takesStyle(method string, first script.Token) bool {
	return method == "setAttribute" && first.Kind == script.Text && strings.EqualFold(first.Value, "style")
}

// setsText reports whether a string of declarations is assigned here, which an element takes as its whole style.
func (j *judge) setsText(at int) bool {
	value := j.code.At(at + 1)
	return j.code.Assigned(at) && value.Kind == script.Text && strings.Contains(value.Value, ":")
}

// isStyle reports whether the value that ends at the token is an element's style.
func (j *judge) isStyle(at int) bool {
	if j.code.Is(at, ")") {
		return j.isStyle(j.code.Inner(at))
	}
	if a, ok := j.code.AccessAt(at); ok {
		return a.Name == "style" || a.Name == "attributeStyleMap"
	}
	return j.styles[j.code.At(at).Value]
}

// isCustom reports whether a property's name is a custom one, as text or as a constant of this file.
func (j *judge) isCustom(at int) bool {
	token := j.code.At(at)
	if token.Kind == script.Name {
		token = j.code.Constant(token.Value)
	}
	return token.Kind == script.Text && strings.HasPrefix(token.Value, "--")
}

// attribute judges the style of a JSX element, whose object may hold custom properties alone.
func (j *judge) attribute(at int) {
	open := at + 2
	if !j.code.Is(at+1, "{") || !j.code.Is(open, "{") {
		j.fail(at, "the style attribute")
		return
	}
	for _, item := range j.code.Items(open) {
		if name, key := j.code.Key(item); !strings.HasPrefix(name, "--") {
			j.fail(key, "the style attribute")
		}
	}
}

// names lists what the file calls a style it keeps, as in const { style } = element.
func names(code *script.Code) map[string]bool {
	found := map[string]bool{}
	for _, a := range code.Accesses() {
		if name, ok := code.Named(a); ok && a.Name == "style" {
			found[name] = true
		}
	}
	for _, name := range code.Unpacked("style") {
		found[name] = true
	}
	return found
}

func main() { kit.Main(rule) }
