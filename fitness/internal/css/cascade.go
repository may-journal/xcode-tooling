package css

import "slices"

// Simples cuts a selector for one element into its parts, as a, .b, [c], :hover and ::before.
func Simples(compound []Token) [][]Token {
	var parts [][]Token
	depth := 0
	for i, t := range compound {
		if depth == 0 && startsSimple(compound, i) {
			parts = append(parts, nil)
		}
		last := len(parts) - 1
		parts[last] = append(parts[last], t)
		depth += step(t)
	}
	return parts
}

// startsSimple reports whether a part starts at a token. The second colon of ::before is no start,
// and a name is one only where no mark stands before it.
func startsSimple(compound []Token, i int) bool {
	if i == 0 || compound[i].Kind == Hash || compound[i].IsAny(".", "[", "*") {
		return true
	}
	return !compound[i-1].IsAny(".", ":") && opensPart(compound[i])
}

// opensPart reports whether a token is a name, or the colon of a pseudo-class.
func opensPart(t Token) bool {
	return t.Is(":") || t.Kind == Ident
}

// Element is one element of a selector, with all the selector says before it.
type Element struct{ Before, Own []Token }

// Elements cuts a selector at its combinators, down to the element that gets the style.
func Elements(selector []Token) []Element {
	var found []Element
	depth, start := 0, 0
	for i, t := range selector {
		if depth == 0 && IsCombinator(t) {
			found = appendElement(found, selector, start, i)
			start = i + 1
		}
		depth += step(t)
	}
	return appendElement(found, selector, start, len(selector))
}

func appendElement(found []Element, selector []Token, start, end int) []Element {
	if start == end {
		return found
	}
	return append(found, Element{Trim(selector[:start]), selector[start:end]})
}

// Weight counts the IDs, the classes and the elements of a selector, by which one wins over another.
type Weight [3]int

// WeightOf is the specificity of a selector.
func WeightOf(selector []Token) Weight {
	var sum Weight
	for _, element := range Elements(selector) {
		for _, simple := range Simples(element.Own) {
			for i, count := range weightOfSimple(simple) {
				sum[i] += count
			}
		}
	}
	return sum
}

func weightOfSimple(simple []Token) Weight {
	if simple[0].Kind == Hash {
		return Weight{1, 0, 0}
	}
	if simple[0].Is(":") && len(simple) > 1 {
		return weightOfPseudo(simple[1:])
	}
	if weight, isKnown := weights[simple[0].Text]; isKnown {
		return weight
	}
	return Weight{0, 0, 1}
}

// weights gives what a simple selector weighs by its first token. One that is not here is an element.
var weights = map[string]Weight{".": {0, 1, 0}, "[": {0, 1, 0}, ":": {0, 1, 0}, "*": {}}

// weightOfPseudo follows the one colon. A function that takes selectors weighs as its heaviest.
func weightOfPseudo(name []Token) Weight {
	switch {
	case name[0].Is("where("):
		return Weight{}
	case name[0].IsAny("is(", "not(", "has("):
		return heaviest(Split(name[1 : len(name)-1]))
	case name[0].IsAny(":", "before", "after"):
		return Weight{0, 0, 1}
	}
	return Weight{0, 1, 0}
}

func heaviest(selectors [][]Token) Weight {
	var most Weight
	for _, selector := range selectors {
		if weight := WeightOf(selector); slices.Compare(weight[:], most[:]) > 0 {
			most = weight
		}
	}
	return most
}

// Page lists the stylesheets that share a layer order with this one, which are those of its page.
func (f *File) Page() []*File {
	var page []*File
	for _, other := range f.Set {
		if other.orderer() == f.orderer() {
			page = append(page, other)
		}
	}
	return page
}

// PageLayers lists the layers of the page, from the first to the one that wins.
func (f *File) PageLayers() []string {
	if by := f.orderer(); by != nil {
		return by.LayerNames()
	}
	return nil
}

func (f *File) orderer() *File {
	if by := f.OrderedBy(); len(by) > 0 {
		return by[0]
	}
	return nil
}

// Ahead is above 0 when importance or layers let one declaration win over another, and below 0 when
// it loses. At 0 the selectors decide.
func Ahead(one, other Decl, layers []string) int {
	if one.Important != other.Important {
		return map[bool]int{true: 1, false: -1}[one.Important]
	}
	ahead := one.In.rank(layers) - other.In.rank(layers)
	if one.Important {
		// Among !important rules, the earliest layer wins.
		return -ahead
	}
	return ahead
}

// rank is the place of a rule's layer. A rule in no layer wins over all.
func (r *Rule) rank(layers []string) int {
	name, isIn := r.Layer()
	if !isIn {
		return len(layers) + 1
	}
	if place := slices.Index(layers, name); place >= 0 {
		return place
	}
	return len(layers)
}
