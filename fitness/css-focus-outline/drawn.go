package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// drawing is something visible that a stylesheet draws for one selector.
type drawing struct {
	selector string
	property string
	line     int
}

// drawings lists all that a file draws.
func drawings(file *css.File) []drawing {
	var found []drawing
	for _, decl := range file.Decls() {
		if !isDrawing(decl.Name) || !isVisible(decl.Value) {
			continue
		}
		for _, selector := range decl.In.Selectors() {
			found = append(found, drawing{css.Spelled(selector), decl.Name, decl.Line})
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

func isVisible(value []css.Token) bool {
	top := css.Top(value)
	if len(top) == 0 || css.IsWide(top) || css.Has(top, "none", "transparent") {
		return false
	}
	return len(top) > 1 || !top[0].IsZero()
}

var focus = regexp.MustCompile(`:focus\b(-visible)?`)

// isReplaced reports whether something is drawn on the element that lost its outline, or on its child.
// A :focus may leave that to :focus-visible.
func isReplaced(selector []css.Token, removed *css.Decl, drawn []drawing) bool {
	own := css.Spelled(selector)
	visible := focus.ReplaceAllString(own, ":focus-visible")
	return slices.ContainsFunc(drawn, func(d drawing) bool {
		return d.replaces(own, removed) || d.replaces(visible, removed)
	})
}

func (d drawing) replaces(selector string, removed *css.Decl) bool {
	rest, isOn := strings.CutPrefix(d.selector, selector)
	if !isOn {
		return false
	}
	// An outline on the element itself counts only when it comes after the one that removes it.
	if rest == "" {
		return d.property != "outline" || d.line > removed.Line
	}
	return strings.ContainsAny(rest[:1], " >+~") || strings.HasPrefix(rest, "::")
}
