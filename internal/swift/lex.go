// Package swift reads the functions in a Swift file, each with the types around it. It needs no compiler.
package swift

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// kind is what a token is.
type kind int

const (
	mark kind = iota
	word
	text
	// mixed is a string with a value inside it, so nobody knows what it says before it runs.
	mixed
)

// token is one word, string or mark of a file. Comments and spaces are gone.
type token struct {
	kind kind
	says string
}

func (t token) is(says ...string) bool { return t.kind < text && slices.Contains(says, t.says) }

// turn is one more bracket to be in after this token, one fewer, or neither.
func (t token) turn(opens, shuts []string) int {
	switch {
	case t.is(opens...):
		return 1
	case t.is(shuts...):
		return -1
	}
	return 0
}

// lexer walks a file from its start.
type lexer struct {
	source string
	at     int
}

func lex(source string) []token {
	l := &lexer{source: source}
	var all []token
	for l.at < len(l.source) {
		if one, ok := l.next(); ok {
			all = append(all, one)
		}
	}
	return all
}

func (l *lexer) starts(with string) bool { return strings.HasPrefix(l.source[l.at:], with) }

// next reads one token, or passes over a space or a comment.
func (l *lexer) next() (token, bool) {
	if hashes, quotes := l.opens(); quotes > 0 {
		return l.quoted(hashes, quotes), true
	}
	if l.passComment() {
		return token{}, false
	}
	if name := ticked.FindStringSubmatch(l.source[l.at:]); name != nil {
		l.at += len(name[0])
		return token{word, plainName(name)}, true
	}
	letter, size := utf8.DecodeRuneInString(l.source[l.at:])
	if isWord(letter) {
		return token{word, l.word()}, true
	}
	return l.mark(letter, size)
}

// ticked is a name in backticks, which can hold spaces.
var ticked = regexp.MustCompile("^`([^`\n]+)`")

// plainName leaves out the backticks around a name that needs none, as Swift does.
func plainName(name []string) string {
	if strings.ContainsFunc(name[1], func(letter rune) bool { return !isWord(letter) }) {
		return name[0]
	}
	return name[1]
}

// mark reads one mark, and passes over a space.
func (l *lexer) mark(letter rune, size int) (token, bool) {
	if l.starts("->") {
		l.at += 2
		return token{mark, "->"}, true
	}
	l.at += size
	return token{mark, string(letter)}, !unicode.IsSpace(letter)
}

func (l *lexer) passComment() bool {
	switch {
	case l.starts("//"):
		l.passLine()
	case l.starts("/*"):
		l.passBlock()
	default:
		return false
	}
	return true
}

func isWord(letter rune) bool {
	return letter == '_' || unicode.IsLetter(letter) || unicode.IsDigit(letter)
}

func (l *lexer) word() string {
	rest := l.source[l.at:]
	end := strings.IndexFunc(rest, func(letter rune) bool { return !isWord(letter) })
	if end < 0 {
		end = len(rest)
	}
	l.at += end
	return rest[:end]
}

func (l *lexer) passLine() {
	if end := strings.IndexByte(l.source[l.at:], '\n'); end >= 0 {
		l.at += end
		return
	}
	l.at = len(l.source)
}

// passBlock passes a comment, which can hold others.
func (l *lexer) passBlock() {
	for depth := 0; l.at < len(l.source); {
		switch {
		case l.starts("/*"):
			depth++
			l.at += 2
		case l.starts("*/"):
			depth--
			l.at += 2
		default:
			l.at++
		}
		if depth == 0 {
			return
		}
	}
}

// opens is how many # and quotes start a string here, or no quotes when none does.
func (l *lexer) opens() (hashes, quotes int) {
	rest := l.source[l.at:]
	hashes = len(rest) - len(strings.TrimLeft(rest, "#"))
	switch rest = rest[hashes:]; {
	case strings.HasPrefix(rest, `"""`):
		return hashes, 3
	case strings.HasPrefix(rest, `"`):
		return hashes, 1
	}
	return 0, 0
}

// quoted reads a string. One line of text ends with its line, so a stray quote spoils no more than that.
func (l *lexer) quoted(hashes, quotes int) token {
	l.at += hashes + quotes
	guard := strings.Repeat("#", hashes)
	end, escape := strings.Repeat(`"`, quotes)+guard, `\`+guard
	read, from := token{kind: text}, l.at
	for l.goesOn(quotes) {
		switch {
		case l.starts(end):
			read.says = l.source[from:l.at]
			l.at += len(end)
			return read
		case l.starts(escape):
			read.kind = max(read.kind, l.escaped(len(escape)))
		default:
			l.at++
		}
	}
	return token{kind: mixed}
}

// goesOn is whether a string can have more in it.
func (l *lexer) goesOn(quotes int) bool {
	return l.at < len(l.source) && (quotes > 1 || !l.starts("\n"))
}

// escaped passes what an escape stands for. A value makes the string a mixed one.
func (l *lexer) escaped(size int) kind {
	l.at += size
	if l.starts("(") {
		l.passValue()
		return mixed
	}
	l.at = min(l.at+1, len(l.source))
	return text
}

// passValue passes a value inside a string, with its brackets.
func (l *lexer) passValue() {
	for depth := 0; l.at < len(l.source); {
		one, _ := l.next()
		depth += one.turn([]string{"("}, []string{")"})
		if depth == 0 {
			return
		}
	}
}
