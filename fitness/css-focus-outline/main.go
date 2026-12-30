// css-focus-outline fails a style that removes the focus outline and draws nothing in its place.
//
// A person who uses a keyboard finds their place by the outline. Without one, they cannot tell which
// button a key press will push. A rule without :focus removes it too, unless a focus rule wins.
//
// A parent may draw the outline of a field, through :focus-within or :has(:focus-visible). No stylesheet
// says which parent holds which field. For an input, a textarea or a select, the check takes any such
// parent on the page. For a class it takes one in the same file, though the class may be on no field.
//
// In .a, #b { &:focus-visible {} }, a browser gives both selectors the weight of #b. The check weighs
// each on its own, so it may fail a rule that wins.
package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.Check("css-focus-outline", judge)

func main() { kit.Main(rule) }

func judge(file *css.File) []kit.Finding {
	var found []kit.Finding
	page := visible(file)
	shown := signs{drawings(page), rings(page)}
	for _, rule := range file.Rules() {
		for _, selector := range lost(file, rule, shown) {
			found = append(found, file.Find(removal(rule.Decls).Line, css.Spelled(selector)+" loses its focus outline and shows nothing in its place",
				"delete this, or draw an outline, border, background or box-shadow in a :focus-visible rule that wins over it"))
		}
	}
	return found
}

// lost lists the selectors of a rule that show no focus because of it.
func lost(file *css.File, rule *css.Rule, shown signs) [][]css.Token {
	removed := removal(rule.Decls)
	if removed == nil {
		return nil
	}
	return slices.DeleteFunc(rule.Selectors(), func(selector []css.Token) bool {
		return !slices.ContainsFunc(css.Expand(selector), func(one []css.Token) bool {
			gone := css.Placed{Decl: *removed, File: file, Selector: one, Weight: css.WeightOf(selector)}
			return takesFocus(one) && !shown.replace(gone)
		})
	})
}

// signs is all that shows a person where the focus is.
type signs struct {
	drawn []drawing
	rings []ring
}

func (s signs) replace(removed css.Placed) bool {
	return slices.ContainsFunc(s.drawn, func(d drawing) bool { return showsWhere(d.Placed, removed) && d.replaces(removed) }) ||
		slices.ContainsFunc(s.rings, func(r ring) bool { return showsWhere(r.Placed, removed) && r.replaces(removed) })
}

// showsWhere reports whether a drawing is there on every screen that loses the outline. One in a media
// query is there for some, unless the outline goes in that query too.
func showsWhere(drawn, removed css.Placed) bool {
	lost := queries(removed.In)
	return !slices.ContainsFunc(queries(drawn.In), func(query string) bool { return !slices.Contains(lost, query) })
}

// queries lists the media queries around a rule, apart from those that every screen meets.
func queries(rule *css.Rule) []string {
	var found []string
	for ; rule != nil; rule = rule.Parent {
		query := strings.ToLower(css.Text(rule.Prelude))
		if rule.At == "media" && !slices.Contains([]string{"all", "screen", "only screen"}, query) {
			found = append(found, query)
		}
	}
	return found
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

// takesFocus reports whether a selector may pick an element that shows focus. None does while another
// element has it.
func takesFocus(selector []css.Token) bool {
	elements := css.Elements(selector)
	last := elements[len(elements)-1]
	around, _ := css.Negated(last.Before)
	return !hasFocus(around) && mayFocus(last.Own)
}

// hasFocus reports whether a selector asks for focus on the element itself, and not on one inside it.
func hasFocus(selector []css.Token) bool {
	own, _ := css.Part(selector, "has(")
	return css.HasState(own, "focus", "focus-visible")
}

// mayFocus reports whether one element of a selector may show focus. A disabled control never does,
// nor does a pseudo-element.
func mayFocus(own []css.Token) bool {
	asked, ruledOut := css.Negated(own)
	return !hasFocus(ruledOut) && !css.HasState(asked, "disabled") && css.PartOf(own) == ""
}
