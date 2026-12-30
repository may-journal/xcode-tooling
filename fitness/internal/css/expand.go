package css

import "slices"

// Expand lists the selectors that one with :is() or :where() stands for, so :is(a, b):hover gives
// a:hover and b:hover. Their weight is still that of the whole.
func Expand(selector []Token) [][]Token {
	start := listStart(selector)
	if start < 0 {
		return [][]Token{selector}
	}
	end := start + 1 + closing(selector[start+1:])
	var full [][]Token
	for _, one := range Split(selector[start+2 : end]) {
		full = append(full, Expand(splice(selector[:start], one, selector[min(end+1, len(selector)):]))...)
	}
	return full
}

// listStart is the colon of the first :is() or :where() outside every other function, or -1.
func listStart(selector []Token) int {
	depth := 0
	for i, t := range selector {
		if depth == 0 && i > 0 && t.IsAny("is(", "where(") {
			return i - 1
		}
		depth += step(t)
	}
	return -1
}

// closing is the place of the bracket that closes the first token, or the end.
func closing(tokens []Token) int {
	depth := 0
	for i, t := range tokens {
		if depth += step(t); depth == 0 {
			return i
		}
	}
	return len(tokens)
}

// splice puts a selector in place of the list that held it. What it says before its own element
// goes in front of the element that the list describes.
func splice(head, one, tail []Token) []Token {
	own, last := Subject(head), Subject(one)
	return slices.Concat(head[:len(head)-len(own)], one[:len(one)-len(last)], own, last, tail)
}
