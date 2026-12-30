package script

import (
	"regexp"
	"slices"
	"strings"
)

var (
	tagText     = regexp.MustCompile(`^<([\p{L}_$][\p{L}\p{N}_$.:-]*|)`)
	genericText = regexp.MustCompile(`^<[\p{L}_$][\p{L}\p{N}_$]*\s*(?:,|=|extends\s)`)
	attrText    = regexp.MustCompile(`^[\p{L}_$][\p{L}\p{N}_$:-]*`)
	typesText   = regexp.MustCompile(`^<(?:[^<>]|=>|<[^<>]*>)*>`)
	valueText   = regexp.MustCompile(`^(?:'[^']*'|"[^"]*")`)
)

// element reads a JSX element. A < that turns out to open none is left as a mark, as in a generic function.
func (l *lexer) element() bool {
	if !l.isJSX || !l.has("<") || l.followsValue() {
		return false
	}
	before := *l
	before.opens = slices.Clone(l.opens)
	if !l.tag() {
		*l = before
		return false
	}
	l.add(Other, "", l.line)
	return true
}

// tag reads one element with everything in it, and reports whether it closes.
func (l *lexer) tag() bool {
	if genericText.MatchString(l.rest()) {
		return false
	}
	name := l.advance(len(tagText.FindString(l.rest())))[1:]
	l.advance(len(typesText.FindString(l.rest())))
	for l.blanks(); !l.has(">"); l.blanks() {
		if l.has("/>") {
			l.advance(2)
			return true
		}
		if !l.attribute() {
			return false
		}
	}
	l.advance(1)
	return l.children(name)
}

func (l *lexer) attribute() bool {
	if l.has("{") {
		l.braced("{")
		return true
	}
	if !l.take(Attr, attrText) {
		return false
	}
	l.blanks()
	if !l.has("=") {
		return true
	}
	l.advance(1)
	l.blanks()
	return l.value()
}

func (l *lexer) value() bool {
	if l.has("{") {
		l.braced("{")
		return true
	}
	if l.has("<") {
		return l.tag()
	}
	if !l.take(Text, valueText) {
		return false
	}
	last := &l.tokens[len(l.tokens)-1]
	last.Value = last.Value[1 : len(last.Value)-1]
	return true
}

// children reads the text, code and elements up to the closing tag, and passes that.
func (l *lexer) children(name string) bool {
	for {
		next := strings.IndexAny(l.rest(), "<{")
		if next < 0 {
			return false
		}
		l.advance(next)
		if l.has("</") {
			closed := l.advance(strings.IndexByte(l.rest()+">", '>') + 1)
			return strings.TrimSpace(strings.Trim(closed, "</>")) == name
		}
		if !l.child() {
			return false
		}
	}
}

func (l *lexer) child() bool {
	if l.has("{") {
		l.braced("{")
		return true
	}
	return l.tag()
}
