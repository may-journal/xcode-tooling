// html-headings keeps a page's headings in outline order.
//
// People who use a screen reader move from heading to heading. A second <h1>, or
// a level left out, reads as a part of the page that is missing.
package main

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// rule judges the count of <h1> and the order of every heading. A fragment holds
// only some of a page's headings, so only their order counts there.
var rule = page.Rule("html-headings", func(doc *page.Doc) []kit.Finding {
	headings := page.Where(doc.Live(), func(n *page.Node) bool { return level(n) > 0 })
	tops := page.Where(headings, func(n *page.Node) bool { return level(n) == 1 })
	var found []kit.Finding
	if doc.IsPage() && len(tops) == 0 {
		found = append(found, doc.Finding("the page has no <h1>", "add one that says what the page is"))
	}
	for _, n := range page.Repeated(tops) {
		found = append(found, n.Finding("the page has more than one <h1>", "keep the one that names the page, and make this an <h2>"))
	}
	for i, n := range headings {
		found = append(found, outOfOrder(n, headings[:i], len(tops) > 0)...)
	}
	return found
})

// level is a heading's level, or 0 for any other element.
func level(n *page.Node) int {
	if n.Role() == "heading" {
		if given, err := strconv.Atoi(n.Value("aria-level")); err == nil {
			return given
		}
		return 2
	}
	return slices.Index([]string{"h1", "h2", "h3", "h4", "h5", "h6"}, n.Name) + 1
}

// outOfOrder judges a heading by the one before it on the same page.
func outOfOrder(n *page.Node, earlier []*page.Node, hasTop bool) []kit.Finding {
	own := level(n)
	earlier = page.Where(earlier, n.Meets)
	if len(earlier) == 0 {
		if hasTop && own > 1 {
			return []kit.Finding{n.Finding(fmt.Sprintf("<h%d> comes before the <h1>", own), "start the page with its <h1>, or make this plain text")}
		}
		return nil
	}
	if last := level(earlier[len(earlier)-1]); own > last+1 {
		return []kit.Finding{n.Finding(fmt.Sprintf("<h%d> follows <h%d>", own, last), fmt.Sprintf("make it an <h%d>, and size it in the stylesheet", last+1))}
	}
	return nil
}

func main() { kit.Main(rule) }
