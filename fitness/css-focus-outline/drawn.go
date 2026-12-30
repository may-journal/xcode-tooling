package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// drawing is something visible that a stylesheet draws while an element has focus.
type drawing struct {
	css.Placed
	// focused is the element with focus.
	focused css.Element
	// isApart is true for what a child or a pseudo-element draws.
	isApart bool
}

// drawings lists what a page draws for an element with focus.
func drawings(page []css.Placed) []drawing {
	var found []drawing
	for _, one := range page {
		elements := css.Elements(one.Selector)
		if at := slices.IndexFunc(elements, isFocused); at >= 0 {
			own := elements[at]
			found = append(found, drawing{one, own, at < len(elements)-1 || css.PartOf(own.Own) != ""})
		}
	}
	return found
}

// visible lists all that the stylesheets of a page draw, for each selector.
func visible(file *css.File) []css.Placed {
	var found []css.Placed
	for _, other := range file.Page() {
		for _, decl := range other.Decls() {
			if isDrawing(decl.Name) && isVisible(decl) {
				found = append(found, other.Place(decl)...)
			}
		}
	}
	return found
}

// isFocused reports whether a selector picks an element while a keyboard may have put focus there.
func isFocused(element css.Element) bool {
	asked, ruledOut := css.Negated(element.Own)
	return hasFocus(asked) && !hasFocus(ruledOut)
}

// isPassing reports whether a part of a selector says nothing of which element it is.
func isPassing(simple []css.Token) bool { return hasFocus(simple) || css.PseudoElement(simple) != "" }

func isDrawing(property string) bool {
	return slices.Contains(drawn, property) || strings.HasPrefix(property, "border") && !slices.ContainsFunc(
		[]string{"radius", "collapse", "spacing"}, func(end string) bool { return strings.HasSuffix(property, end) })
}

var drawn = []string{
	"outline", "box-shadow", "background", "background-color", "background-image",
	"text-decoration", "text-decoration-line",
}

// isVisible reports whether a value shows. An outline that reverts is the browser's own.
func isVisible(decl css.Decl) bool {
	top := css.Top(decl.Value)
	if css.IsWide(top) {
		return decl.Name == "outline" && top[0].IsAny("revert", "revert-layer")
	}
	return !css.Has(top, "none", "transparent") && !isEmpty(top) && !isThin(decl.Name, top)
}

// isEmpty reports whether a value holds nothing, or a lone zero.
func isEmpty(top []css.Token) bool { return len(top) == 0 || len(top) == 1 && top[0].IsZero() }

// isThin reports whether every number of a value is zero, as in 0 solid blue. In a background they place
// the picture, so they say nothing there.
func isThin(name string, top []css.Token) bool {
	numbers := slices.DeleteFunc(slices.Clone(top), func(t css.Token) bool { return t.Kind != css.Number })
	return len(numbers) > 0 && !strings.HasPrefix(name, "background") &&
		!slices.ContainsFunc(numbers, func(t css.Token) bool { return !t.IsZero() })
}

// replaces reports whether a drawing shows focus on every element that lost its outline. An outline
// on the element itself must also win over the one that is gone.
func (d drawing) replaces(removed css.Placed) bool {
	elements := css.Elements(removed.Selector)
	return d.focused.Covers(elements[len(elements)-1], isPassing) && (d.isApart || d.Name != "outline" || d.WinsOver(removed))
}
