// html-landmarks keeps a page's landmarks clear.
//
// A screen reader jumps to <main>, and lists each <nav> by its name. With two
// mains or a nameless nav, a person cannot tell where a jump leads.
package main

import (
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// rule judges the count of <main> and the name of each <nav>.
var rule = page.Rule("html-landmarks", func(doc *page.Doc) []kit.Finding {
	return append(mains(doc), navigation(doc)...)
})

// landmarks are the elements of one kind, by their tag or by their role.
func landmarks(doc *page.Doc, tag, role string) []*page.Node {
	return page.Where(doc.Live(), func(n *page.Node) bool {
		return n.Role() == role || (n.Name == tag && n.Role() == "")
	})
}

// mains fails a page without exactly one <main>.
func mains(doc *page.Doc) []kit.Finding {
	all := landmarks(doc, "main", "main")
	var found []kit.Finding
	if doc.IsPage() && len(all) == 0 {
		found = append(found, doc.Finding("the page has no <main>", "put its content in one, apart from the header, the navigation and the footer"))
	}
	for _, n := range page.Repeated(all) {
		found = append(found, n.Finding("the page has more than one <main>", "keep one, and make this a <section>"))
	}
	return found
}

// navigation fails each <nav> with no name, or with the name of an earlier one.
func navigation(doc *page.Doc) []kit.Finding {
	named := map[string][]*page.Node{}
	var found []kit.Finding
	for _, n := range landmarks(doc, "nav", "navigation") {
		name := strings.ToLower(doc.GivenName(n))
		named[name] = append(named[name], n)
	}
	for name, same := range named {
		found = append(found, sameName(name, same)...)
	}
	return found
}

// sameName judges the <nav> elements that share a name, which may be none at all. No one
// can tell what an action writes, so two dynamic names may differ.
func sameName(name string, same []*page.Node) []kit.Finding {
	message, fix := "the page has more than one <nav> named \""+name+"\"", "give each its own aria-label"
	switch {
	case name == "":
		message, fix = "<nav> has no name", "say what it leads to in an aria-label"
	case page.IsDynamic(name):
		return nil
	default:
		same = page.Repeated(same)
	}
	var found []kit.Finding
	for _, n := range same {
		found = append(found, n.Finding(message, fix))
	}
	return found
}

func main() { kit.Main(rule) }
