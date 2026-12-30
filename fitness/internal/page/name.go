package page

import (
	"slices"
	"strings"
)

// AccessibleName is what a screen reader calls the element, or empty. It follows
// the order a browser does: aria-labelledby, aria-label, a <label>, alt or
// value, the content, and title.
func (d *Doc) AccessibleName(n *Node) string {
	for _, source := range []func(*Node) string{
		d.labelledBy,
		func(n *Node) string { return n.Value("aria-label") },
		d.label,
		ownName,
		Text,
		func(n *Node) string { return n.Value("title") },
	} {
		if name := source(n); name != "" {
			return name
		}
	}
	return ""
}

// GivenName is the name an element gets from its own attributes, whatever it holds.
func (d *Doc) GivenName(n *Node) string {
	return cmpOr(cmpOr(d.labelledBy(n), n.Value("aria-label")), n.Value("title"))
}

// labelledBy is the text of each element that aria-labelledby names. A dynamic
// ID counts as a name, since no one can follow it.
func (d *Doc) labelledBy(n *Node) string {
	ids := n.Value("aria-labelledby")
	if IsDynamic(ids) {
		return ids
	}
	var names []string
	for _, id := range strings.Fields(ids) {
		if named := d.byID(id); named != nil {
			names = append(names, cmpOr(named.Value("aria-label"), Text(named)))
		}
	}
	return strings.TrimSpace(strings.Join(names, " "))
}

// cmpOr is the first text that is not empty.
func cmpOr(first, second string) string {
	if first != "" {
		return first
	}
	return second
}

// byID is the first element with an ID, or nil.
func (d *Doc) byID(id string) *Node {
	at := slices.IndexFunc(d.elements, func(n *Node) bool { return id != "" && n.Value("id") == id })
	if at < 0 {
		return nil
	}
	return d.elements[at]
}

// labelled are the elements that a <label> can name.
var labelled = []string{"input", "select", "textarea", "button", "meter", "progress", "output"}

// label is the text of the <label> around the element, or of one that points at
// it.
func (d *Doc) label(n *Node) string {
	if !slices.Contains(labelled, n.Name) {
		return ""
	}
	for _, l := range d.Elements("label") {
		if text := Text(l); text != "" && points(l, n) {
			return text
		}
	}
	return ""
}

// points reports whether a <label> names n, by its place or by its ID.
func points(label, n *Node) bool {
	id := n.Value("id")
	return n.Within("label") == label || (id != "" && label.Value("for") == id)
}

// ownName is the name an element's own attributes give it. A submit or a reset
// has one from the browser.
func ownName(n *Node) string {
	if n.Name != "input" {
		return ""
	}
	kind := strings.ToLower(n.Value("type"))
	switch kind {
	case "submit", "reset":
		return cmpOr(n.Value("value"), kind)
	case "button":
		return n.Value("value")
	case "image":
		return n.Value("alt")
	}
	return ""
}

// silent are the elements whose content is no part of a name.
var silent = []string{"script", "style", "template", "noscript", "iframe", "select", "textarea"}

// Text is the text inside an element, with the alt text of its images.
func Text(n *Node) string {
	if slices.Contains(silent, n.Name) {
		return ""
	}
	var said []string
	for _, kid := range n.kids {
		if text := spoken(kid); text != "" {
			said = append(said, text)
		}
	}
	return strings.Join(said, " ")
}

// spoken is what a node adds to the name of the element around it.
func spoken(n *Node) string {
	switch {
	case n.Name == "":
		return strings.Join(strings.Fields(Printed(n.Text)), " ")
	case strings.EqualFold(n.Value("aria-hidden"), "true") || len(n.Attrs("hidden")) > 0:
		return ""
	case n.Name == "img":
		return cmpOr(n.Value("aria-label"), n.Value("alt"))
	}
	return cmpOr(n.Value("aria-label"), Text(n))
}
