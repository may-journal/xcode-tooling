// html-no-script-needed keeps a page whole without its scripts.
//
// A script can fail to load, load late or be blocked. The page must still hold
// its content and lead somewhere, and no script may hold up the first paint.
package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// rule judges the scripts, the links and the main content.
var rule = page.Rule("html-no-script-needed", func(doc *page.Doc) []kit.Finding {
	found := empty(doc)
	for _, n := range doc.Elements("script") {
		found = append(found, blocking(n)...)
	}
	for _, n := range doc.Elements("a") {
		found = append(found, leadsNowhere(n)...)
	}
	return found
})

// scriptTypes are the types that a browser runs at once. Any other holds data.
var scriptTypes = []string{"", "text/javascript", "application/javascript", "text/ecmascript", "application/ecmascript"}

// blocking fails a script that the page waits for.
func blocking(n *page.Node) []kit.Finding {
	if !slices.Contains(scriptTypes, strings.ToLower(n.Value("type"))) {
		return nil
	}
	if len(n.Attrs("src")) == 0 {
		// A browser ignores defer and async on a script with no address.
		return []kit.Finding{n.Finding("an inline <script> blocks the page", "move it to a file that loads with defer, or give it type=\"module\"")}
	}
	if !loadsBeside(n) {
		return []kit.Finding{n.Finding("a <script> with no defer or async blocks the page", "add defer, async or type=\"module\"")}
	}
	return nil
}

// loadsBeside reports whether the page goes on while a script loads. A template
// may write defer in one branch and async in the other.
func loadsBeside(n *page.Node) bool {
	return n.Has("defer") || n.Has("async") || (len(n.Attrs("defer")) > 0 && len(n.Attrs("async")) > 0)
}

// leadsNowhere fails a link that only a script can follow.
func leadsNowhere(n *page.Node) []kit.Finding {
	const fix = "give it a real address, or use a <button> for an action"
	addresses := n.Attrs("href", "xlink:href")
	if len(addresses) == 0 {
		return []kit.Finding{n.Finding("an <a> has no href", fix)}
	}
	var found []kit.Finding
	for _, a := range addresses {
		if address := page.Printed(a.Value); address == "" || address == "#" {
			found = append(found, n.FindingAt(a, "an <a> has the href \""+address+"\", which leads nowhere", fix))
		}
	}
	return found
}

// media are the elements that show something with no text in them.
var media = []string{"img", "svg", "video", "audio", "iframe", "object", "embed", "input", "select", "textarea"}

// empty fails each <main> that shows nothing until a script fills it.
func empty(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Live("main") {
		if !n.Any(needsScript, shows) {
			found = append(found, n.Finding("<main> has no content until a script fills it", "write the content into the page, and let a script add to it"))
		}
	}
	return found
}

// needsScript reports whether a node shows nothing of its own. A <noscript> is an
// apology for the content, and no part of it.
func needsScript(n *page.Node) bool {
	return slices.Contains([]string{"script", "style", "template", "noscript"}, n.Name) || len(n.Attrs("hidden")) > 0
}

// shows reports whether a node is something a person sees.
func shows(n *page.Node) bool {
	return slices.Contains(media, n.Name) || (n.Name == "" && page.Printed(n.Text) != "")
}

func main() { kit.Main(rule) }
