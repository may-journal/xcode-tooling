// Package css reads stylesheets into rules and declarations, for the checks beside it to judge.
//
// It follows the CSS Syntax spec as far as a check needs: comments, strings, url(), escapes, nested
// rules, at-rules and custom properties. A stylesheet may also be a Go template. An action that
// writes a value is then part of the name or value it stands in, and any other action is space.
package css

import (
	"regexp"
	"strconv"
	"strings"
)

// Kind says what a token is.
type Kind int

// The kinds of token, in the order the scanner tries them. A comment is no token.
const (
	Comment Kind = iota
	Space
	String
	URL
	Hash
	At
	Number
	Function
	Ident
	Punct
)

// Token is one word of a stylesheet, spelled as the file spells it. A Function holds its open
// parenthesis, and a Number its unit.
type Token struct {
	Kind Kind
	Text string
	Line int
}

const (
	action   = "\\{\\{(?:[^}\"`]|\"(?:\\\\.|[^\"\\\\])*\"|`[^`]*`|\\}[^}])*\\}\\}"
	escape   = `\\(?:[0-9a-fA-F]{1,6}[ \t\n]?|[^\n0-9a-fA-F])`
	starts   = `(?:[A-Za-z_]|[^\x00-\x7F]|` + escape + `|` + action + `)`
	nameText = `(?:[\w-]|[^\x00-\x7F]|` + escape + `|` + action + `)`
	ident    = `(?:--|-?` + starts + `)` + nameText + `*`
)

// Each group is one Kind, in the order above.
var scanner = regexp.MustCompile(`^(?:` + strings.Join([]string{
	`(/\*(?s:.*?)(?:\*/|\z)|<!--|-->)`,
	`([ \t\r\n\f]+)`,
	`("(?:\\(?s:.)|[^"\\\n])*"?|'(?:\\(?s:.)|[^'\\\n])*'?)`,
	`((?i:url)\([ \t\r\n]*(?:` + action + `|` + escape + `|[^\s"'()\\])*[ \t\r\n]*\))`,
	`(#` + nameText + `+)`,
	`(@` + ident + `)`,
	`([+-]?(?:\d+(?:\.\d+)?|\.\d+)(?:[eE][+-]?\d+)?(?:%|` + ident + `)?)`,
	`(` + ident + `\()`,
	`(` + ident + `)`,
	`((?s:.))`,
}, "|") + `)`)

// control matches a template action that writes no value of its own.
var control = regexp.MustCompile(
	`\{\{-?\s*(?:/\*(?s:.*?)\*/|(?:if|else|end|range|with|define|block|template|break|continue)\b` +
		"(?:[^}\"`]|\"(?:\\\\.|[^\"\\\\])*\"|`[^`]*`)*)" + `\s*-?\}\}`)

var notNewline = regexp.MustCompile(`[^\n]`)

func scan(text string) []Token {
	text = control.ReplaceAllStringFunc(text, func(s string) string {
		return notNewline.ReplaceAllString(s, " ")
	})
	var found []Token
	for line := 1; text != ""; {
		kind, word := next(text)
		if kind != Comment {
			found = append(found, Token{kind, word, line})
		}
		line += strings.Count(word, "\n")
		text = text[len(word):]
	}
	return found
}

func next(text string) (Kind, string) {
	groups := scanner.FindStringSubmatch(text)
	for i, word := range groups[1:] {
		if word != "" {
			return Kind(i), word
		}
	}
	return Punct, text[:1]
}

// Is reports whether the token is this keyword, function or punctuation, in any case.
func (t Token) Is(word string) bool {
	return t.Kind != String && strings.EqualFold(t.Text, word)
}

// IsAny reports whether the token is one of the words.
func (t Token) IsAny(words ...string) bool {
	for _, word := range words {
		if t.Is(word) {
			return true
		}
	}
	return false
}

// Written reports whether a template action writes any of the token.
func (t Token) Written() bool { return strings.Contains(t.Text, "{{") }

var number = regexp.MustCompile(`^([+-]?(?:\d+(?:\.\d+)?|\.\d+)(?:[eE][+-]?\d+)?)(.*)$`)

// Unit is the unit of a number, in lower case. A template may write the number itself.
func (t Token) Unit() string {
	if t.Kind == Number {
		return strings.ToLower(number.FindStringSubmatch(t.Text)[2])
	}
	if t.Kind == Ident && t.Written() {
		return strings.ToLower(t.Text[strings.LastIndex(t.Text, "}}")+2:])
	}
	return ""
}

// Amount is the number without its unit, or 0 for any other token.
func (t Token) Amount() float64 {
	if t.Kind != Number {
		return 0
	}
	amount, _ := strconv.ParseFloat(number.FindStringSubmatch(t.Text)[1], 64)
	return amount
}

// IsZero reports whether the token is a number that comes to nothing, in any unit.
func (t Token) IsZero() bool { return t.Kind == Number && t.Amount() == 0 }
