// html-native-elements keeps a <div> or a <span> from standing in for a control.
//
// A real button takes focus, answers the keyboard and tells a screen reader what
// it is. A box with a role promises that and does none of it.
package main

import (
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

// rule fails each box that has a control's role or takes focus.
var rule = page.Rule("html-native-elements", func(doc *page.Doc) []kit.Finding {
	var found []kit.Finding
	for _, n := range doc.Elements("div", "span") {
		found = append(found, posing(n)...)
	}
	return found
})

// posing is what is wrong with one box, its role first.
func posing(n *page.Node) []kit.Finding {
	if native, found := natives[n.Role()]; found {
		return []kit.Finding{n.FindingAt(n.Attrs("role")[0], "<"+n.Name+"> has the role "+n.Role(), "use "+native)}
	}
	for _, a := range n.Attrs("tabindex") {
		return []kit.Finding{n.FindingAt(a, "<"+n.Name+"> has a tabindex", "use a <button> or an <a>, or a <section> for a part that scrolls or takes focus")}
	}
	return nil
}

func main() { kit.Main(rule) }
