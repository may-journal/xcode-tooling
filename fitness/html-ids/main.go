// html-ids keeps every ID unique, and every reference to one alive.
//
// A label, a description or a link that points at a missing ID does nothing, and
// nothing on the page shows that. With an ID used twice, only the first counts.
//
// An ID that a template action writes is known only by the text around it. It is
// never taken for a repeat, and a reference that could match it passes.
package main

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// references are the attributes that hold IDs.
var references = []string{
	"for", "form", "headers", "list", "popovertarget", "commandfor",
	"aria-activedescendant", "aria-controls", "aria-describedby", "aria-details",
	"aria-errormessage", "aria-flowto", "aria-labelledby", "aria-owns",
}

// rule judges each ID and each reference.
var rule = page.Rule("html-ids", func(doc *page.Doc) []kit.Finding {
	return append(repeats(doc), dead(doc)...)
})

// holder is where an ID must be unique: the page, or one <template>.
type holder struct {
	id string
	in *page.Node
}

// repeats fails each ID that one page shows twice.
func repeats(doc *page.Doc) []kit.Finding {
	same := map[holder][]*page.Node{}
	for _, n := range doc.Elements() {
		for _, id := range plainIDs(n) {
			at := holder{id, n.Within("template")}
			same[at] = append(same[at], n)
		}
	}
	var found []kit.Finding
	for at, nodes := range same {
		for _, n := range page.Repeated(nodes) {
			found = append(found, n.Finding(repeated(at.id, n, nodes[0]), "give each element its own ID, or use a class"))
		}
	}
	return found
}

// idsOf are the IDs of an element, one for each branch that writes its own.
func idsOf(n *page.Node) []string {
	var ids []string
	for _, a := range n.Attrs("id") {
		if id := page.Printed(a.Value); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// plainIDs are the IDs of an element that no action writes.
func plainIDs(n *page.Node) []string {
	return slices.DeleteFunc(idsOf(n), page.IsDynamic)
}

// repeated says how an ID comes to be there twice.
func repeated(id string, n, first *page.Node) string {
	switch {
	case n.Repeats():
		return fmt.Sprintf("the ID %q sits in a {{range}}, which repeats it", id)
	case n.File == first.File && n.Line == first.Line:
		return fmt.Sprintf("the ID %q is on the page more than once", id)
	}
	return fmt.Sprintf("the ID %q is also at %s:%d", id, first.File, first.Line)
}

// dead fails each reference to an ID that no element has.
func dead(doc *page.Doc) []kit.Finding {
	var ids []string
	for _, n := range doc.Around() {
		ids = append(ids, idsOf(n)...)
	}
	var found []kit.Finding
	for _, n := range doc.Elements() {
		for _, a := range n.Attrs() {
			found = append(found, deadIn(n, a, ids)...)
		}
	}
	return found
}

// deadIn fails each ID of one attribute that ids lacks.
func deadIn(n *page.Node, a page.Attr, ids []string) []kit.Finding {
	var found []kit.Finding
	for _, target := range targets(a) {
		if !slices.ContainsFunc(ids, func(id string) bool { return couldMatch(target, id) }) {
			found = append(found, n.FindingAt(a, fmt.Sprintf("the %s of <%s> points at the ID %q, which no element has", a.Name, n.Name, target), "fix the ID, or add the element"))
		}
	}
	return found
}

// targets are the IDs that an attribute points at.
func targets(a page.Attr) []string {
	value := page.Printed(a.Value)
	if slices.Contains(references, a.Name) {
		return slices.DeleteFunc(page.Words(value), isAction)
	}
	if fragment, found := strings.CutPrefix(value, "#"); found && isLink(a.Name) && !leadsToTop(fragment) {
		return []string{decoded(fragment)}
	}
	return nil
}

// isAction reports whether an action writes the whole ID, which no one can know.
func isAction(word string) bool {
	return strings.HasPrefix(word, "{{") && strings.HasSuffix(word, "}}")
}

// isLink reports whether an attribute is a link's address.
func isLink(name string) bool {
	return name == "href" || name == "xlink:href"
}

// leadsToTop reports whether a fragment works with no ID. The last kind points at
// words on the page.
func leadsToTop(fragment string) bool {
	return fragment == "" || strings.EqualFold(fragment, "top") || strings.HasPrefix(fragment, ":~:") || isAction(fragment)
}

// decoded is a fragment as an ID spells it.
func decoded(fragment string) string {
	if plain, err := url.PathUnescape(fragment); err == nil {
		return plain
	}
	return fragment
}

// couldMatch reports whether two IDs may be the same once each action has run.
func couldMatch(one, other string) bool {
	switch {
	case !page.IsDynamic(one) && !page.IsDynamic(other):
		return one == other
	case !page.IsDynamic(one):
		return fits(one, other)
	case !page.IsDynamic(other):
		return fits(other, one)
	}
	return true
}

// fits reports whether a plain ID starts and ends as a dynamic one does.
func fits(plain, dynamic string) bool {
	start := dynamic[:strings.Index(dynamic, "{{")]
	end := dynamic[strings.LastIndex(dynamic, "}}")+2:]
	return len(plain) >= len(start)+len(end) && strings.HasPrefix(plain, start) && strings.HasSuffix(plain, end)
}

func main() { kit.Main(rule) }
