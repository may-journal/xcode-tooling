// ts-no-html-strings keeps HTML out of the strings a script writes.
//
// A string that becomes HTML runs whatever a person typed into it. No other
// check reads the markup in it either, so an image without alt text or a second
// ID gets through. Text goes in with textContent, and elements come from
// createElement or from a <template> the page holds.
package main

import (
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/script"
)

const fix = "set textContent, or build elements with createElement or from a <template>"

var (
	// properties turn the text they are given into HTML.
	properties = []string{"innerHTML", "outerHTML", "srcdoc"}
	// methods turn an argument into HTML.
	methods = []string{"insertAdjacentHTML", "createContextualFragment", "setHTML", "setHTMLUnsafe", "parseHTMLUnsafe"}
	// documents are the names a document goes by.
	documents = []string{"document", "contentDocument", "ownerDocument"}
	// attributes are the names JSX gives to a property that takes HTML.
	attributes = []string{"dangerouslySetInnerHTML", "srcDoc", "srcdoc"}
)

var rule = script.Rule("ts-no-html-strings", func(code *script.Code) []kit.Finding {
	places := attribute(code)
	for _, a := range code.Accesses() {
		if writes(code, a) || calls(code, a) {
			places = append(places, a.At)
		}
		places = append(places, assigned(code, a)...)
	}
	var found []kit.Finding
	for _, at := range places {
		found = append(found, code.Finding(at, code.At(at).Value+" turns a string into HTML", fix))
	}
	return found
})

// attribute is each JSX attribute that takes HTML.
func attribute(code *script.Code) []int {
	var found []int
	for at, token := range code.Tokens {
		if token.Kind == script.Attr && slices.Contains(attributes, token.Value) {
			found = append(found, at)
		}
	}
	return found
}

func writes(code *script.Code, a script.Access) bool {
	return slices.Contains(properties, a.Name) && code.Assigned(a.Next)
}

// calls reports whether the access calls a method with HTML for it to read.
func calls(code *script.Code, a script.Access) bool {
	args := code.Args(a.Next)
	if len(args) == 0 {
		return false
	}
	switch a.Name {
	case "write", "writeln":
		return slices.Contains(documents, code.At(a.Object).Value)
	case "parseFromString":
		return code.At(args[len(args)-1]).Value == "text/html"
	case "setAttribute":
		return code.At(args[0]).Value == "srcdoc"
	}
	return slices.Contains(methods, a.Name)
}

// assigned is each HTML property in the objects that Object.assign copies from.
func assigned(code *script.Code, a script.Access) []int {
	var found []int
	for _, arg := range code.AssignArgs(a) {
		for _, item := range code.Fields(arg) {
			if name, at := code.Key(item); slices.Contains(properties, name) {
				found = append(found, at)
			}
		}
	}
	return found
}

func main() { kit.Main(rule) }
