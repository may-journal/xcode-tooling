package page

import (
	"slices"
	"strings"
)

// kind is what a token is.
type kind int

const (
	kindText kind = iota
	kindStart
	kindEnd
	kindAction
)

// Doctype is the name of a <!doctype> element.
const Doctype = "!doctype"

// token is one piece of a file.
type token struct {
	kind kind
	// name is a tag's name in lowercase.
	name string
	// text is a text's content, a doctype's words or an action as written.
	text   string
	attrs  attrs
	closed bool
	action action
	file   string
	line   int
}

// lexer walks one file.
type lexer struct {
	file, src string
	pos       int
	// line is the line of the offset seen, both of which only grow.
	line, seen int
	tokens     []token
}

// lex reads a file into tokens. It leaves comments out.
func lex(file, src string) []token {
	l := &lexer{file: file, src: src, line: 1}
	for l.pos < len(src) {
		l.next()
	}
	return l.tokens
}

// next reads the token at pos.
func (l *lexer) next() {
	if l.action() || l.markup() {
		return
	}
	l.words(len(l.src))
}

// lineAt is the line of an offset that is no smaller than any asked before.
func (l *lexer) lineAt(pos int) int {
	l.line += strings.Count(l.src[l.seen:pos], "\n")
	l.seen = pos
	return l.line
}

// add keeps a token that starts at pos.
func (l *lexer) add(pos int, t token) {
	t.file, t.line = l.file, l.lineAt(pos)
	l.tokens = append(l.tokens, t)
}

// action reads the action at pos, when one starts there.
func (l *lexer) action() bool {
	end := actionEnd(l.src, l.pos)
	if end < 0 {
		return false
	}
	text := l.src[l.pos:end]
	if read := readAction(text); read.verb != verbSilent {
		l.add(l.pos, token{kind: kindAction, text: text, action: read})
	}
	l.pos = end
	return true
}

// words reads text up to the next markup or action, or up to limit.
func (l *lexer) words(limit int) {
	start := l.pos
	l.pos++
	for l.pos < limit && !l.breaks() {
		l.pos++
	}
	l.add(start, token{kind: kindText, text: l.src[start:l.pos]})
}

// breaks reports whether text stops at pos.
func (l *lexer) breaks() bool {
	return l.src[l.pos] == '<' || actionEnd(l.src, l.pos) > 0
}

// markup reads the tag, doctype or comment at pos, when one starts there.
func (l *lexer) markup() bool {
	rest := l.src[l.pos:]
	switch {
	case isTagStart(rest, "<"):
		l.startTag()
	case isTagStart(rest, "</"):
		l.endTag()
	case strings.HasPrefix(rest, "<!--"):
		l.comment()
	case isDeclaration(rest):
		l.declaration()
	default:
		return false
	}
	return true
}

// isDeclaration reports whether text is a doctype, or what a browser takes for a
// comment.
func isDeclaration(text string) bool {
	return slices.ContainsFunc([]string{"<!", "<?", "</"}, func(open string) bool { return strings.HasPrefix(text, open) })
}

// isTagStart reports whether text is open and then a letter.
func isTagStart(text, open string) bool {
	return strings.HasPrefix(text, open) && len(text) > len(open) && isLetter(text[len(open)])
}

// isLetter reports whether b is an ASCII letter.
func isLetter(b byte) bool {
	b |= 0x20
	return 'a' <= b && b <= 'z'
}

// comment skips a comment, which <!--> and <!---> also are, and which runs to
// the file's end when nothing closes it.
func (l *lexer) comment() {
	// The opening dashes may be the closing ones.
	ends := []int{after(l.src, l.pos+2, "-->"), after(l.src, l.pos+4, "--!>")}
	ends = slices.DeleteFunc(ends, func(end int) bool { return end < 0 })
	l.pos = slices.Min(append(ends, len(l.src)))
}

// declaration reads a doctype, or skips what a browser takes for a comment.
func (l *lexer) declaration() {
	start := l.pos
	l.pos = after(l.src, start, ">")
	if l.pos < 0 {
		l.pos = len(l.src)
	}
	text := strings.TrimSuffix(l.src[start:l.pos], ">")
	if len(text) >= 9 && strings.EqualFold(text[:9], "<!doctype") {
		l.add(start, token{kind: kindStart, name: Doctype, text: strings.TrimSpace(text[9:])})
	}
}

// tagName reads the name at pos.
func (l *lexer) tagName() string {
	start := l.pos
	for l.pos < len(l.src) && !strings.ContainsRune(" \t\r\n\f/>", rune(l.src[l.pos])) {
		l.pos++
	}
	return strings.ToLower(l.src[start:l.pos])
}

// startTag reads a start tag, and the text of an element that holds no tags.
func (l *lexer) startTag() {
	start := l.pos
	l.pos++
	t := token{kind: kindStart, name: l.tagName()}
	line := l.lineAt(start)
	t.attrs, t.closed = l.attributes()
	t.file, t.line = l.file, line
	l.tokens = append(l.tokens, t)
	l.content(t.name)
}

// endTag reads an end tag, whose attributes mean nothing.
func (l *lexer) endTag() {
	start := l.pos
	l.pos += 2
	name := l.tagName()
	line := l.lineAt(start)
	l.attributes()
	l.tokens = append(l.tokens, token{kind: kindEnd, name: name, file: l.file, line: line})
}

// Elements whose content holds no tags. The second kind is a program's text, so
// its actions are part of it.
var (
	plainText = []string{"title", "textarea"}
	rawText   = []string{"script", "style", "iframe", "noembed", "noframes", "xmp"}
)

// content reads what a plain or raw element holds, up to its end tag.
func (l *lexer) content(name string) {
	switch {
	case slices.Contains(rawText, name):
		l.raw(l.closing(name))
	case slices.Contains(plainText, name):
		l.plain(l.closing(name))
	}
}

// raw keeps everything up to end as one text.
func (l *lexer) raw(end int) {
	if end > l.pos {
		l.add(l.pos, token{kind: kindText, text: l.src[l.pos:end]})
		l.pos = end
	}
}

// plain reads text and actions up to end, and tags are text to it.
func (l *lexer) plain(end int) {
	for l.pos < end {
		if !l.action() {
			l.untilAction(end)
		}
	}
}

// untilAction reads text up to the next action or end.
func (l *lexer) untilAction(end int) {
	start := l.pos
	l.pos++
	for l.pos < end && actionEnd(l.src, l.pos) < 0 {
		l.pos++
	}
	l.add(start, token{kind: kindText, text: l.src[start:l.pos]})
}

// closing is the offset of the next end tag of name, or the file's end.
func (l *lexer) closing(name string) int {
	for at := l.pos; at < len(l.src); at++ {
		if l.src[at] == '<' && closes(l.src[at:], name) {
			return at
		}
	}
	return len(l.src)
}

// closes reports whether text starts with the end tag of name.
func closes(text, name string) bool {
	size := len(name) + 2
	if len(text) <= size || text[1] != '/' {
		return false
	}
	return strings.EqualFold(text[2:size], name) && strings.ContainsRune(" \t\r\n\f/>", rune(text[size]))
}
