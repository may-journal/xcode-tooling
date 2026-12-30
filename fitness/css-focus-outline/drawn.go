package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// placed is a declaration for one selector of a file.
type placed struct {
	css.Decl
	file     *css.File
	selector []css.Token
	// weight is that of the selector as written, with its :is() and :where().
	weight css.Weight
}

// drawing is something visible that a stylesheet draws while an element has focus.
type drawing struct {
	placed
	// around is what the selector says before the element with focus, and own what it says of it.
	around string
	own    []string
	// isApart is true for what a child or a pseudo-element draws.
	isApart bool
}

// drawings lists all that the stylesheets of a page draw for an element with focus.
func drawings(file *css.File) []drawing {
	var found []drawing
	for _, other := range file.Page() {
		for _, decl := range other.Decls() {
			if isDrawing(decl.Name) && isVisible(decl) {
				found = append(found, drawingsOf(other, decl)...)
			}
		}
	}
	return found
}

func drawingsOf(file *css.File, decl css.Decl) []drawing {
	var found []drawing
	for _, selector := range decl.In.Selectors() {
		for _, one := range css.Expand(selector) {
			found = appendDrawing(found, placed{decl, file, one, css.WeightOf(selector)})
		}
	}
	return found
}

func appendDrawing(found []drawing, one placed) []drawing {
	elements := css.Elements(one.selector)
	at := slices.IndexFunc(elements, isFocused)
	if at < 0 {
		return found
	}
	own := elements[at].Own
	return append(found, drawing{one, css.Spelled(elements[at].Before), traits(own), at < len(elements)-1 || isPart(own)})
}

// isFocused reports whether a selector picks an element while a keyboard may have put focus there.
func isFocused(element css.Element) bool {
	asked, ruledOut := css.Negated(element.Own)
	return css.HasState(asked, focusStates...) && !css.HasState(ruledOut, focusStates...)
}

// traits lists what a selector says of one element, apart from its focus and its pseudo-elements.
func traits(own []css.Token) []string {
	var found []string
	for _, simple := range css.Simples(own) {
		if !css.HasState(simple, focusStates...) && !isPseudoElement(simple) && !simple[0].Is("*") {
			found = append(found, css.Text(simple))
		}
	}
	return found
}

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
	return !css.Has(top, "none", "transparent") && !isZero(top)
}

func isZero(top []css.Token) bool { return len(top) == 0 || len(top) == 1 && top[0].IsZero() }

// replaces reports whether a drawing shows focus on every element that lost its outline. An outline
// on the element itself must also win over the one that is gone.
func (d drawing) replaces(removed placed) bool {
	return d.covers(removed.selector) && (d.isApart || d.Name != "outline" || d.wins(removed))
}

// covers reports whether a drawing's selector asks for nothing more than another, except for focus.
func (d drawing) covers(selector []css.Token) bool {
	elements := css.Elements(selector)
	last := elements[len(elements)-1]
	if d.around != "" && d.around != css.Spelled(last.Before) {
		return false
	}
	asked := traits(last.Own)
	return !slices.ContainsFunc(d.own, func(trait string) bool { return !slices.Contains(asked, trait) })
}

// wins follows the cascade: importance and layers, then the selector, then the place. No stylesheet
// says which of two files loads first, so there a drawing counts as later.
func (d drawing) wins(removed placed) bool {
	if ahead := css.Ahead(d.Decl, removed.Decl, d.file.PageLayers()); ahead != 0 {
		return ahead > 0
	}
	one, other := d.weight, removed.weight
	if one != other {
		return slices.Compare(one[:], other[:]) > 0
	}
	return d.file != removed.file || d.Line > removed.Line
}
