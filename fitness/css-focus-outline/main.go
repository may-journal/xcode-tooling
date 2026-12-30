// css-focus-outline fails a style that removes the focus outline and draws nothing in its place.
//
// A person who uses a keyboard finds their place by the outline. Without one, they cannot tell which
// button a key press will push. A rule without :focus removes it too, unless a focus rule wins.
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
		for _, selector := range lost(file, rule, drawn) {
			found = append(found, file.Find(removal(rule.Decls).Line, css.Spelled(selector)+" loses its focus outline and shows nothing in its place",
				"delete this, or draw an outline, border, background or box-shadow in a :focus-visible rule that wins over it"))
		}
	}
	return found
}

// lost lists the selectors of a rule that show no focus because of it.
func lost(file *css.File, rule *css.Rule, drawn []drawing) [][]css.Token {
	removed := removal(rule.Decls)
	if removed == nil {
		return nil
	}
	return slices.DeleteFunc(rule.Selectors(), func(selector []css.Token) bool {
		return !slices.ContainsFunc(css.Expand(selector), func(one []css.Token) bool {
			gone := placed{*removed, file, one, css.WeightOf(selector)}
			return takesFocus(one) && !slices.ContainsFunc(drawn, func(d drawing) bool { return d.replaces(gone) })
		})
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

// takesFocus reports whether a selector may pick an element that shows focus. None does while another
// element has it.
func takesFocus(selector []css.Token) bool {
	elements := css.Elements(selector)
	last := elements[len(elements)-1]
	around, _ := css.Negated(last.Before)
	return !css.HasState(around, focusStates...) && mayFocus(last.Own)
}

var focusStates = []string{"focus", "focus-visible"}

// mayFocus reports whether one element of a selector may show focus. A disabled control never does,
// nor does a pseudo-element.
func mayFocus(own []css.Token) bool {
	asked, ruledOut := css.Negated(own)
	return !css.HasState(ruledOut, focusStates...) && !css.HasState(asked, "disabled") && !isPart(own)
}

// isPart reports whether a selector for one element names a pseudo-element of it.
func isPart(own []css.Token) bool { return slices.ContainsFunc(css.Simples(own), isPseudoElement) }

func isPseudoElement(simple []css.Token) bool {
	return len(simple) > 1 && simple[0].Is(":") && simple[1].IsAny(":", "before", "after")
}
