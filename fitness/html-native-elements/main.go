// html-native-elements keeps a <div> or a <span> from standing in for a control.
//
// A real button takes focus, answers the keyboard and tells a screen reader what
// it is. A box with a role promises that and does none of it.
package main

import (
	"strconv"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// natives names what to write in place of each role that a person clicks.
var natives = map[string]string{
	"button":           "a <button>",
	"link":             "an <a> with an href",
	"checkbox":         "an <input type=\"checkbox\">",
	"switch":           "an <input type=\"checkbox\" role=\"switch\">",
	"radio":            "an <input type=\"radio\">",
	"option":           "an <option> in a <select>",
	"combobox":         "a <select>, or an <input> with a <datalist>",
	"listbox":          "a <select>",
	"slider":           "an <input type=\"range\">",
	"spinbutton":       "an <input type=\"number\">",
	"searchbox":        "an <input type=\"search\">",
	"textbox":          "an <input> or a <textarea>",
	"tab":              "a <button role=\"tab\">",
	"menuitem":         "a <button role=\"menuitem\">",
	"menuitemcheckbox": "a <button role=\"menuitemcheckbox\">",
	"menuitemradio":    "a <button role=\"menuitemradio\">",
}

// rule fails each box that has a control's role, a click handler or a tab stop.
var rule = page.Rule("html-native-elements", func(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Elements("div", "span") {
		found = append(found, posing(n)...)
	}
	return found
})

// posing is the first thing wrong with one box.
func posing(n *page.Node) []kit.Finding {
	if native, found := natives[n.Role()]; found {
		return []kit.Finding{n.FindingAt(n.Attrs("role")[0], "<"+n.Name+"> has the role "+n.Role(), "use "+native)}
	}
	for _, a := range n.Attrs("onclick") {
		return []kit.Finding{n.FindingAt(a, "<"+n.Name+"> has a click handler", "use a <button>, or an <a> with an href")}
	}
	for _, a := range n.Attrs("tabindex") {
		if isTabStop(a) {
			return []kit.Finding{n.FindingAt(a, "<"+n.Name+"> is a stop for the Tab key", "use a <button> or an <a>, a <section> for a part that scrolls, or tabindex=\"-1\" for a place a script moves focus to")}
		}
	}
	return nil
}

// isTabStop reports whether a tabindex puts its element in the order of the Tab
// key. A negative one only lets a script move focus there, as to a dialog.
func isTabStop(a page.Attr) bool {
	place, err := strconv.Atoi(page.Printed(a.Value))
	return err == nil && place >= 0
}

func main() { kit.Main(rule) }
