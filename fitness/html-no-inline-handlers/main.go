// html-no-inline-handlers keeps scripts out of attributes.
//
// A handler in the page mixes what an element is with what it does. A content
// policy that blocks injected scripts blocks it too, so a site has to choose
// between the two.
package main

import (
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// addresses are the attributes whose value a browser may follow.
var addresses = []string{"href", "xlink:href", "src", "action", "formaction", "data"}

// rule fails each on* attribute and each address that runs a script.
var rule = page.Rule("html-no-inline-handlers", func(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Elements() {
		found = append(found, handlers(n)...)
		found = append(found, scripts(n)...)
	}
	return found
})

// handlers fails each attribute that listens for an event.
func handlers(n *page.Node) []kit.Finding {
	var found []kit.Finding
	for _, a := range n.Attrs() {
		if strings.HasPrefix(a.Name, "on") {
			found = append(found, n.FindingAt(a, "<"+n.Name+"> has an "+a.Name+" attribute", "listen for the event in a script file"))
		}
	}
	return found
}

// scripts fails each address that is a script.
func scripts(n *page.Node) []kit.Finding {
	var found []kit.Finding
	for _, a := range n.Attrs(addresses...) {
		if runsScript(a.Value) {
			found = append(found, n.FindingAt(a, "the "+a.Name+" of <"+n.Name+"> is a javascript: address", "use a real address, or a <button> that a script file listens to"))
		}
	}
	return found
}

// runsScript reports whether a browser takes an address for a script. It drops
// spaces and control characters first, as a browser does.
func runsScript(address string) bool {
	plain := strings.Map(func(r rune) rune {
		if r <= ' ' {
			return -1
		}
		return r
	}, address)
	return strings.HasPrefix(strings.ToLower(plain), "javascript:")
}

func main() { kit.Main(rule) }
