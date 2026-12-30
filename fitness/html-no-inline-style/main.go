// html-no-inline-style keeps every style in a stylesheet.
//
// An inline style beats the stylesheet, so a theme, a wide screen or a print rule
// cannot change it. It also stops a site from blocking injected styles.
package main

import (
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// rule fails each style attribute and each style element.
var rule = page.Rule("html-no-inline-style", func(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Elements() {
		if n.Name == "style" {
			found = append(found, n.Finding("a <style> element holds styles inside the page", "move them to a stylesheet, and load it with <link rel=\"stylesheet\">"))
		}
		for _, a := range n.Attrs("style") {
			found = append(found, n.FindingAt(a, "<"+n.Name+"> has a style attribute", "give it a class, and style the class in a stylesheet"))
		}
	}
	return found
})

func main() { kit.Main(rule) }
