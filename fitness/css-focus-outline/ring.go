package main

import (
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// ring is something visible that a parent draws while a field inside it has focus.
type ring struct {
	file *css.File
	// field is what the parent's :has() says of the field, which is nothing in :focus-within.
	field css.Element
}

// rings lists what a page draws on the parent of an element with focus.
func rings(page []css.Placed) []ring {
	var found []ring
	for _, one := range page {
		for _, element := range css.Elements(one.Selector) {
			for _, field := range fieldsIn(element) {
				found = append(found, ring{one.File, field})
			}
		}
	}
	return found
}

// fieldsIn lists the elements whose focus a parent waits for.
func fieldsIn(parent css.Element) []css.Element {
	asked, _ := css.Negated(parent.Own)
	var found []css.Element
	for _, simple := range css.Simples(asked) {
		if css.HasState(simple, "focus-within") {
			found = append(found, css.Element{})
		}
		if len(simple) > 3 && simple[1].Is("has(") {
			found = append(found, focusedIn(simple[2:len(simple)-1])...)
		}
	}
	return found
}

// focusedIn lists the elements with focus in the selectors of a :has().
func focusedIn(list []css.Token) []css.Element {
	var found []css.Element
	for _, selector := range css.Split(list) {
		for _, one := range css.Expand(selector) {
			found = append(found, css.Elements(one)...)
		}
	}
	return slices.DeleteFunc(found, func(e css.Element) bool { return !isFocused(e) })
}

// replaces reports whether a ring may stand for the outline of a field. That is any field of the
// page, or a class in the ring's own file.
func (r ring) replaces(removed css.Placed) bool {
	elements := css.Elements(removed.Selector)
	own := elements[len(elements)-1].Own
	if isField(own) {
		return r.waitsFor(own)
	}
	return r.file == removed.File && isClass(own) && (isField(r.field.Own) || r.waitsFor(own))
}

// waitsFor reports whether the parent asks for nothing of the field that its selector does not say.
func (r ring) waitsFor(own []css.Token) bool {
	return css.Element{Own: r.field.Own}.Covers(css.Element{Own: own}, isPassing)
}

func isField(own []css.Token) bool {
	return len(own) > 0 && own[0].IsAny("input", "textarea", "select")
}

// isClass reports whether a selector names a class and no kind of element.
func isClass(own []css.Token) bool { return own[0].Is(".") }
