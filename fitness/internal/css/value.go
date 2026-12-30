package css

import "strings"

// Trim drops the space around tokens.
func Trim(tokens []Token) []Token {
	for len(tokens) > 0 && tokens[0].Kind == Space {
		tokens = tokens[1:]
	}
	for len(tokens) > 0 && tokens[len(tokens)-1].Kind == Space {
		tokens = tokens[:len(tokens)-1]
	}
	return tokens
}

// Text spells tokens out, with one space wherever the file has any.
func Text(tokens []Token) string {
	var words strings.Builder
	for _, t := range tokens {
		if t.Kind == Space {
			t.Text = " "
		}
		words.WriteString(t.Text)
	}
	return words.String()
}

// Top is the tokens outside every bracket. A function is one of them, without what it holds.
func Top(tokens []Token) []Token {
	var found []Token
	depth := 0
	for _, t := range tokens {
		if depth == 0 && t.Kind != Space {
			found = append(found, t)
		}
		depth += step(t)
	}
	return found
}

// Split cuts tokens at each comma outside every bracket.
func Split(tokens []Token) [][]Token {
	var parts [][]Token
	for {
		before, after, found := cut(tokens, ",")
		if len(before) > 0 {
			parts = append(parts, before)
		}
		if !found {
			return parts
		}
		tokens = after
	}
}

// Words cuts tokens at each space outside every bracket.
func Words(tokens []Token) [][]Token {
	var words [][]Token
	depth, start := 0, 0
	for i, t := range tokens {
		if depth == 0 && t.Kind == Space {
			words = grow(words, tokens[start:i])
			start = i + 1
		}
		depth += step(t)
	}
	return grow(words, tokens[start:])
}

func grow(words [][]Token, word []Token) [][]Token {
	if len(word) == 0 {
		return words
	}
	return append(words, word)
}

// Before is the tokens in front of a mark that is outside every bracket, or all of them.
func Before(tokens []Token, mark string) []Token {
	before, _, _ := cut(tokens, mark)
	return before
}

// Has reports whether one of the tokens is one of the words.
func Has(tokens []Token, words ...string) bool {
	for _, t := range tokens {
		if t.IsAny(words...) {
			return true
		}
	}
	return false
}

// Vars lists the custom properties a value reads.
func Vars(tokens []Token) []string {
	var names []string
	for i, t := range tokens {
		if t.Is("var(") {
			names = append(names, firstWord(tokens[i+1:]))
		}
	}
	return names
}

// firstWord is the first token that is no space, or "".
func firstWord(tokens []Token) string {
	if tokens = Trim(tokens); len(tokens) > 0 {
		return tokens[0].Text
	}
	return ""
}

// IsWide reports whether a value is a keyword that any property takes.
func IsWide(tokens []Token) bool {
	return len(tokens) == 1 && tokens[0].IsAny("inherit", "initial", "unset", "revert", "revert-layer")
}
