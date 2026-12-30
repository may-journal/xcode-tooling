package css

import (
	"slices"
	"strings"
)

// Placed is a declaration for one selector, with all that decides whether it wins over another.
type Placed struct {
	Decl
	File     *File
	Selector []Token
	// Weight is that of the selector as written, with its :is() and :where().
	Weight Weight
}

// Place gives a declaration once for each selector it applies to, with every list written out.
func (f *File) Place(decl Decl) []Placed {
	var found []Placed
	for _, selector := range decl.In.Selectors() {
		for _, one := range Expand(selector) {
			found = append(found, Placed{decl, f, one, WeightOf(selector)})
		}
	}
	return found
}

// WinsOver follows the cascade: importance and layers, then the selector, then the place. No
// stylesheet says which of two files loads first, so there it wins.
func (p Placed) WinsOver(other Placed) bool {
	if ahead := Ahead(p.Decl, other.Decl, p.File.PageLayers()); ahead != 0 {
		return ahead > 0
	}
	if p.Weight != other.Weight {
		return slices.Compare(p.Weight[:], other.Weight[:]) > 0
	}
	return p.File != other.File || p.place > other.place
}

// Covers reports whether an element asks for nothing that another does not, so that it matches all
// the other matches. The parts that skip picks do not count.
func (e Element) Covers(other Element, skip func(simple []Token) bool) bool {
	if len(e.Before) > 0 && Spelled(e.Before) != Spelled(other.Before) {
		return false
	}
	asked := traits(other.Own, skip)
	return !slices.ContainsFunc(traits(e.Own, skip), func(trait string) bool { return !slices.Contains(asked, trait) })
}

func traits(own []Token, skip func([]Token) bool) []string {
	var found []string
	for _, simple := range Simples(own) {
		if !simple[0].Is("*") && !skip(simple) {
			found = append(found, Text(simple))
		}
	}
	return found
}

// PseudoElement is the name of the pseudo-element that a simple selector picks, or "".
func PseudoElement(simple []Token) string {
	word := strings.ToLower(Text(simple))
	if name, isPart := strings.CutPrefix(word, "::"); isPart {
		return name
	}
	if word == ":before" || word == ":after" {
		return word[1:]
	}
	return ""
}

// PartOf is the pseudo-element that a selector picks, or "" for the element itself.
func PartOf(own []Token) string {
	for _, simple := range Simples(own) {
		if name := PseudoElement(simple); name != "" {
			return name
		}
	}
	return ""
}
