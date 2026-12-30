package css

import "regexp"

// IsStyle reports whether a rule has a selector. A keyframe's 50% is no selector.
func (r *Rule) IsStyle() bool {
	return r.At == "" && !r.Inside("keyframes", "-webkit-keyframes", "-moz-keyframes")
}

// Style is the style rule whose elements a rule's declarations apply to, or nil. In a style rule,
// a nested @media applies to the same elements.
func (r *Rule) Style() *Rule { return r.Above((*Rule).IsStyle) }

// Selectors lists the rule's selectors in full, each with the selector it nests in.
func (r *Rule) Selectors() [][]Token {
	style := r.Style()
	if style == nil {
		return nil
	}
	own := Split(style.Prelude)
	outer := style.Parent.Selectors()
	if outer == nil {
		return own
	}
	var full [][]Token
	for _, parent := range outer {
		for _, selector := range own {
			full = append(full, nest(parent, selector))
		}
	}
	return full
}

func nest(parent, selector []Token) []Token {
	var full []Token
	if !Has(selector, "&") {
		full = append(append(full, parent...), Token{Kind: Space, Text: " "})
		return append(full, selector...)
	}
	for _, t := range selector {
		if t.Is("&") {
			full = append(full, parent...)
		} else {
			full = append(full, t)
		}
	}
	return full
}

var besideCombinator = regexp.MustCompile(` ?([>+~]) ?`)

// Spelled is a selector with its spaces made regular, so two of the same meaning compare equal.
func Spelled(selector []Token) string {
	return besideCombinator.ReplaceAllString(Text(Trim(selector)), "$1")
}

// Subject is the last part of a selector, which names the element that gets the style.
func Subject(selector []Token) []Token {
	depth, start := 0, 0
	for i, t := range selector {
		if depth == 0 && IsCombinator(t) {
			start = i + 1
		}
		depth += step(t)
	}
	return selector[start:]
}

// IsCombinator reports whether a token stands between two elements of a selector.
func IsCombinator(t Token) bool { return t.Kind == Space || t.IsAny(">", "+", "~") }

// Negated parts what a selector asks for from what its :not() rules out.
func Negated(selector []Token) (asked, ruledOut []Token) { return Part(selector, "not(") }

// Part takes each call of one function out of a selector, and gives what is left and what was taken.
func Part(selector []Token, function string) (left, taken []Token) {
	depth := 0
	for _, t := range selector {
		if depth == 0 && !t.Is(function) {
			left = append(left, t)
			continue
		}
		taken = append(taken, t)
		depth += step(t)
	}
	return left, taken
}

// HasState reports whether a selector names one of the pseudo-classes, written without a colon.
func HasState(selector []Token, states ...string) bool {
	for i, t := range selector {
		if i > 0 && selector[i-1].Is(":") && t.IsAny(states...) {
			return true
		}
	}
	return false
}
