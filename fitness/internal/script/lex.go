package script

import (
	"regexp"
	"strings"
)

// Kind is what a token is.
type Kind int

const (
	// Name is an identifier or a keyword.
	Name Kind = iota
	// Text is a string, or the first part of a template, without its quotes.
	Text
	// Other is a number, a regular expression, or the end of a template or an element.
	Other
	// Mark is an operator or a bracket.
	Mark
	// Attr is the name of an attribute in JSX.
	Attr
)

// Token is one word or mark of a script.
type Token struct {
	Kind  Kind
	Value string
	// Line counts from 1.
	Line int
}

var (
	nameText    = regexp.MustCompile(`^#?[\p{L}\p{Nl}$_][\p{L}\p{M}\p{N}\p{Pc}$\x{200c}\x{200d}]*`)
	numberText  = regexp.MustCompile(`^\.?[0-9](?:[eE][+-]|\.[0-9]|[0-9A-Za-z_])*`)
	stringText  = regexp.MustCompile(`^(?:'(?:[^'\\\n]|\\(?s:.))*'?|"(?:[^"\\\n]|\\(?s:.))*"?)`)
	patternText = regexp.MustCompile(`^/(?:[^/\\\[\n]|\\.|\[(?:[^\]\\\n]|\\.)*\])+/[A-Za-z]*`)
	markText    = regexp.MustCompile(`^(?:>>>=|\.\.\.|===|!==|\*\*=|<<=|>>=|&&=|\|\|=|\?\?=|=>|[=!<>+\-*/%&|^]=|&&|\|\||\?\?|\?\.|\+\+|--|(?s:.))`)
	blankText   = regexp.MustCompile(`^(?:[\s\x{feff}\x{a0}]+|//[^\n]*|/\*(?s:.*?)(?:\*/|\z))`)
	escaped     = regexp.MustCompile(`\\(?s:(.))`)
)

// beforeValue is every keyword that a value follows, so a slash there starts a regular expression.
var beforeValue = words("return typeof case do else in of instanceof new void delete throw yield await default extends")

// takesCondition is every keyword whose brackets hold a condition, which is no value.
var takesCondition = words("if while for with")

func words(list string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(list) {
		set[word] = true
	}
	return set
}

// lexer splits one script. It knows no grammar, only what tells a string, a comment, a regular expression and JSX apart.
type lexer struct {
	text string
	at   int
	line int
	// isJSX is whether the file may hold elements.
	isJSX  bool
	tokens []Token
	// opens holds, for each open round bracket, whether it holds a condition.
	opens []bool
	// closedCondition is whether the last round bracket to close held one.
	closedCondition bool
}

func lex(text string, isJSX bool) []Token {
	l := &lexer{text: text, line: 1, isJSX: isJSX}
	if l.has("#!") {
		l.advance(len(l.rest()[:strings.IndexByte(l.rest()+"\n", '\n')]))
	}
	l.code(false)
	return l.tokens
}

func (l *lexer) rest() string { return l.text[l.at:] }

func (l *lexer) has(prefix string) bool { return strings.HasPrefix(l.rest(), prefix) }

// advance moves past n bytes, or to the end.
func (l *lexer) advance(n int) string {
	passed := l.rest()[:min(n, len(l.rest()))]
	l.at += len(passed)
	l.line += strings.Count(passed, "\n")
	return passed
}

func (l *lexer) add(kind Kind, value string, line int) {
	l.tokens = append(l.tokens, Token{kind, value, line})
}

// take adds the text that the pattern finds here, if any.
func (l *lexer) take(kind Kind, pattern *regexp.Regexp) bool {
	line, found := l.line, pattern.FindString(l.rest())
	if found != "" {
		l.add(kind, l.advance(len(found)), line)
	}
	return found != ""
}

func (l *lexer) blanks() {
	for found := blankText.FindString(l.rest()); found != ""; found = blankText.FindString(l.rest()) {
		l.advance(len(found))
	}
}

// braces is how much deeper each brace takes the code.
var braces = map[byte]int{'{': 1, '}': -1}

// code reads tokens to the end, or to the brace that closes an open one.
func (l *lexer) code(isNested bool) {
	depth := 0
	for l.blanks(); l.rest() != ""; l.blanks() {
		depth += braces[l.rest()[0]]
		if isNested && depth < 0 {
			return
		}
		l.token()
	}
}

func (l *lexer) token() {
	for _, read := range []func() bool{l.quoted, l.template, l.word, l.pattern, l.element} {
		if read() {
			return
		}
	}
	l.mark()
}

func (l *lexer) quoted() bool {
	if !l.take(Text, stringText) {
		return false
	}
	last := &l.tokens[len(l.tokens)-1]
	quote := last.Value[:1]
	last.Value = unescape(strings.TrimSuffix(last.Value[1:], quote))
	return true
}

func unescape(text string) string { return escaped.ReplaceAllString(text, "$1") }

func (l *lexer) word() bool { return l.take(Name, nameText) || l.take(Other, numberText) }

func (l *lexer) pattern() bool { return !l.followsValue() && l.take(Other, patternText) }

// template reads a template, with the code in it between a pair of marks for each.
func (l *lexer) template() bool {
	if !l.has("`") {
		return false
	}
	line := l.line
	l.advance(1)
	l.add(Text, l.chunk(), line)
	hasCode := l.has("${")
	for l.has("${") {
		l.braced("${")
		l.chunk()
	}
	l.advance(1)
	if hasCode {
		l.add(Other, "", l.line)
	}
	return true
}

// chunk is a template's own text up to its end or its next piece of code.
func (l *lexer) chunk() string {
	start := l.at
	for l.rest() != "" && !l.has("`") && !l.has("${") {
		if l.has(`\`) {
			l.advance(1)
		}
		l.advance(1)
	}
	return unescape(l.text[start:l.at])
}

// braced reads the code between an opening mark and its brace.
func (l *lexer) braced(open string) {
	l.add(Mark, open, l.line)
	l.advance(len(open))
	l.code(true)
	l.add(Mark, "}", l.line)
	l.advance(1)
}

func (l *lexer) mark() {
	if l.isAssertion() {
		l.advance(1)
		return
	}
	follows := len(l.tokens) - 1
	l.take(Mark, markText)
	switch l.tokens[len(l.tokens)-1].Value {
	case "(":
		l.opens = append(l.opens, l.isWord(follows, takesCondition))
	case ")":
		l.close()
	}
}

// isAssertion reports whether a ! only tells the compiler that a value is there.
func (l *lexer) isAssertion() bool { return l.has("!") && !l.has("!=") && l.followsValue() }

func (l *lexer) close() {
	if last := len(l.opens) - 1; last >= 0 {
		l.closedCondition = l.opens[last]
		l.opens = l.opens[:last]
	}
}

// isWord reports whether the token is one of the keywords, and no property of that name.
func (l *lexer) isWord(at int, set map[string]bool) bool {
	if at < 0 || l.tokens[at].Kind != Name || !set[l.tokens[at].Value] {
		return false
	}
	return at == 0 || !isDot(l.tokens[at-1])
}

func isDot(t Token) bool { return t.Kind == Mark && (t.Value == "." || t.Value == "?.") }

// followsValue reports whether a value ends here, so that a slash divides it and a < compares it.
func (l *lexer) followsValue() bool { return l.endsValue(len(l.tokens) - 1) }

// endsValue reports whether the token at a place ends a value. After one, ++ and -- are part of it.
func (l *lexer) endsValue(at int) bool {
	for at >= 0 && l.tokens[at].isStep() {
		at--
	}
	if at < 0 {
		return false
	}
	if t := l.tokens[at]; t.Kind == Mark {
		return l.closesValue(t.Value)
	}
	return !l.isWord(at, beforeValue)
}

func (t Token) isStep() bool { return t.Kind == Mark && (t.Value == "++" || t.Value == "--") }

func (l *lexer) closesValue(mark string) bool {
	return mark == "]" || mark == ")" && !l.closedCondition
}
