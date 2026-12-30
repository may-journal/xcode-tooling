// css-focus-outline fails a focus style that removes the outline and draws nothing in its place.
//
// A person who uses a keyboard finds their place by the outline. Without one, they cannot tell which
// button a key press will push.
package main

import (
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.Check("css-focus-outline", judge)

func main() { kit.Main(rule) }

func judge(file *css.File) []kit.Finding {
	var found []kit.Finding
	drawn := drawings(file)
	for _, rule := range file.Rules() {
		for _, selector := range lost(rule, drawn) {
			found = append(found, file.Find(removal(rule.Decls).Line, css.Spelled(selector)+" loses its outline and shows nothing in its place",
				"delete this, or draw an outline, border, background or box-shadow for the same selector"))
		}
	}
	return found
}

// lost lists the selectors of a rule that show no focus because of it.
func lost(rule *css.Rule, drawn []drawing) [][]css.Token {
	removed := removal(rule.Decls)
	if removed == nil {
		return nil
	}
	return slices.DeleteFunc(rule.Selectors(), func(selector []css.Token) bool {
		return !isFocused(selector) || isReplaced(selector, removed, drawn)
	})
}

// removal is the declaration that leaves a rule with no outline, or nil. The last one counts.
func removal(decls []css.Decl) *css.Decl {
	gone := map[string]*css.Decl{}
	for _, decl := range decls {
		for _, part := range parts[decl.Name] {
			gone[part] = nil
			if isNothing(decl.Value) {
				gone[part] = &decl
			}
		}
	}
	if gone["style"] != nil {
		return gone["style"]
	}
	return gone["width"]
}

// parts is what each property sets that can take an outline away.
var parts = map[string][]string{
	"outline":       {"style", "width"},
	"outline-style": {"style"},
	"outline-width": {"width"},
}

// isNothing reports whether an outline's value has no style or no width.
func isNothing(value []css.Token) bool {
	return slices.ContainsFunc(css.Top(value), func(t css.Token) bool { return t.Is("none") || t.IsZero() })
}

// isFocused reports whether a selector picks an element while it has focus. A
// :focus:not(:focus-visible) is the state where a browser shows no outline either.
func isFocused(selector []css.Token) bool {
	asked, ruledOut := css.Negated(css.Subject(selector))
	return css.HasState(asked, "focus", "focus-visible") && !css.HasState(ruledOut, "focus-visible")
}
