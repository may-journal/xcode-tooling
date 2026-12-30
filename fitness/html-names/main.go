// html-names gives every control a name that a screen reader can say.
//
// A button that holds only an icon is read out as "button", and a field with no
// label as "edit text". A placeholder is no name, since it goes once a person
// types.
package main

import (
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// fixes says how to name each kind of control.
var fixes = map[string]string{
	"a":        "write text in it, or give the image in it alt text",
	"button":   "write text in it, or add an aria-label",
	"iframe":   "say what it holds in a title",
	"input":    "add a <label> for it, or an aria-label",
	"select":   "add a <label> for it, or an aria-label",
	"textarea": "add a <label> for it, or an aria-label",
}

// rule fails each control with no name.
var rule = page.Rule("html-names", func(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Elements("a", "button", "iframe", "input", "select", "textarea") {
		if !isHidden(n) && doc.AccessibleName(n) == "" {
			found = append(found, n.Finding("<"+n.Name+"> has no accessible name", fixes[n.Name]))
		}
	}
	return found
})

// isHidden reports whether no one meets the control, as with a hidden input.
func isHidden(n *page.Node) bool {
	return n.Name == "input" && strings.EqualFold(n.Value("type"), "hidden")
}

func main() { kit.Main(rule) }
