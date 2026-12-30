// html-images keeps every image described and sized.
//
// A screen reader reads the file's name when there is no alt. With no width and
// height, the text below jumps when the image arrives.
package main

import (
	"regexp"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// pixels is a size as HTML takes it, with no unit.
var pixels = regexp.MustCompile(`^[1-9][0-9]*$`)

// rule fails each <img> without its alt text, its width or its height.
var rule = page.Rule("html-images", func(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Elements("img") {
		if !n.Has("alt") {
			found = append(found, n.Finding("<img> has no alt", "say what it shows, or write alt=\"\" for decoration"))
		}
		found = append(found, size(n, "width")...)
		found = append(found, size(n, "height")...)
	}
	return found
})

// size fails an image without one of its two sizes.
func size(n *page.Node, name string) []kit.Finding {
	if !n.Has(name) {
		return []kit.Finding{n.Finding("<img> has no "+name, "give its size in pixels, and scale it in the stylesheet")}
	}
	if value := n.Value(name); !page.IsDynamic(value) && !pixels.MatchString(value) {
		return []kit.Finding{n.Finding("<img> has the "+name+" \""+value+"\"", "write a whole number of pixels, with no unit")}
	}
	return nil
}

func main() { kit.Main(rule) }
