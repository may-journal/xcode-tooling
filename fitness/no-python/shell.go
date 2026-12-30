package main

import (
	"regexp"
	"slices"
	"strings"
)

// word is one word of a command, without its quotes.
type word struct {
	text string
	line int
}

var (
	// hereDoc is the start of a block of text for a command, with its last line's name.
	hereDoc = regexp.MustCompile(`^<<-?[ \t]*(\\?[\w.!-]+|'[^'\n]*'|"[^"\n]*")`)
	// plain is text with no meaning to the shell.
	plain     = regexp.MustCompile("^[^\\s'\"`$\\\\;&|()<>#]+")
	parameter = regexp.MustCompile(`^\$\{[^{}]*(?:\{[^{}]*\}[^{}]*)*\}`)
	single    = regexp.MustCompile(`^\$?'[^']*'?`)
	joint     = regexp.MustCompile(`^\\\n`)
	space     = regexp.MustCompile(`^[ \t\r]+`)
	separator = regexp.MustCompile(`^(?:;;|;&|[;&|])`)
	comment   = regexp.MustCompile(`^#[^\n]*`)
	// math is a sum, which holds no command.
	math = regexp.MustCompile(`^\$?\(\([^\n]*?\)\)`)
	// choice is a pattern's own brackets, as in [[ $x =~ ^(a|b)$ ]].
	choice = regexp.MustCompile(`^\([^()\n]*\)`)
)

// splitter breaks a shell script into its commands. A command inside another, as in $(...), comes out on its own.
type splitter struct {
	text     string
	at       int
	line     int
	commands [][]word
	words    []word
	// part is the word so far, and isOpen is whether there is one, since "" is a word too.
	part   strings.Builder
	isOpen bool
	from   int
	// isPattern is whether the text is a pattern of a case, up to its bracket.
	isPattern bool
	// blocks are the texts that start on the next line, one for each here-document.
	blocks []block
}

type block struct {
	last string
	// isPlain is whether the shell leaves the text as it is.
	isPlain bool
	// isScript is whether a shell reads the text as commands.
	isScript bool
}

func split(text string, line int) [][]word {
	s := &splitter{text: text, line: line}
	s.list("")
	return s.commands
}

func (s *splitter) rest() string { return s.text[s.at:] }

func (s *splitter) has(prefix string) bool { return strings.HasPrefix(s.rest(), prefix) }

func (s *splitter) advance(n int) string {
	passed := s.rest()[:min(n, len(s.rest()))]
	s.at += len(passed)
	s.line += strings.Count(passed, "\n")
	return passed
}

// keep adds text to the word.
func (s *splitter) keep(text string) {
	if !s.isOpen {
		s.isOpen, s.from = true, s.line
	}
	s.part.WriteString(text)
}

func (s *splitter) endWord() {
	if !s.isOpen {
		return
	}
	s.words = append(s.words, word{s.part.String(), s.from})
	s.part.Reset()
	s.isOpen = false
	if s.isWord(1, "esac") {
		s.isPattern = false
	}
	if s.isWord(1, "in") && s.isWord(3, "case") {
		s.words, s.isPattern = nil, true
	}
}

// isWord reports whether the word this far from the end is this text.
func (s *splitter) isWord(fromEnd int, text string) bool {
	at := len(s.words) - fromEnd
	return at >= 0 && s.words[at].text == text
}

func (s *splitter) endCommand() {
	s.endWord()
	if len(s.words) > 0 && !s.isPattern {
		s.commands = append(s.commands, s.words)
	}
	s.words = nil
}

// list reads commands to the end, or past the mark that closes them.
func (s *splitter) list(closer string) {
	for s.rest() != "" {
		if s.ends(closer) {
			s.advance(len(closer))
			break
		}
		s.next()
	}
	s.endCommand()
}

// ends reports whether the closing mark is here, and is no end of a pattern.
func (s *splitter) ends(closer string) bool {
	if !s.closes(closer) {
		return false
	}
	s.endWord()
	return !s.isPattern
}

// inside reads the commands of a substitution, and comes back to the word it stands in.
func (s *splitter) inside(open, closer string) {
	inner := &splitter{text: s.text, at: s.at + len(open), line: s.line}
	inner.list(closer)
	s.commands = append(s.commands, inner.commands...)
	s.at, s.line = inner.at, inner.line
}

func (s *splitter) next() {
	for _, read := range []func() bool{s.lineEnd, s.blank, s.mark, s.function, s.choice, s.bracket, s.quote, s.substitution, s.here} {
		if read() {
			return
		}
	}
	s.keep(s.advance(max(1, len(plain.FindString(s.rest())))))
}

// skip passes what the pattern finds here, if any.
func (s *splitter) skip(pattern *regexp.Regexp) bool { return s.find(pattern) != "" }

func (s *splitter) find(pattern *regexp.Regexp) string {
	return s.advance(len(pattern.FindString(s.rest())))
}

func (s *splitter) lineEnd() bool {
	if !s.has("\n") {
		return false
	}
	s.endCommand()
	s.advance(1)
	s.readBlocks()
	return true
}

// blank passes spaces, comments and line ends that a backslash joins.
func (s *splitter) blank() bool {
	if s.skip(joint) || !s.isOpen && s.skip(comment) {
		return true
	}
	if !s.skip(space) {
		return false
	}
	s.endWord()
	return true
}

// mark reads what ends a command.
func (s *splitter) mark() bool {
	if s.isOutput() {
		s.keep(s.advance(1))
		return true
	}
	found := s.find(separator)
	if found == "" {
		return false
	}
	s.endCommand()
	// Two of them end one arm of a case, and a pattern follows.
	s.isPattern = s.isPattern || len(found) == 2
	return true
}

// isOutput reports whether an & joins two outputs, as in 2>&1, and ends no command.
func (s *splitter) isOutput() bool { return s.has("&>") || s.has("&") && s.follows("<>") }

// follows reports whether the last byte is one of these.
func (s *splitter) follows(marks string) bool {
	return s.at > 0 && strings.IndexByte(marks, s.text[s.at-1]) >= 0
}

// function passes the empty brackets after a function's name, which is no command.
func (s *splitter) function() bool {
	if !s.has("()") {
		return false
	}
	s.words, s.isOpen = nil, false
	s.part.Reset()
	s.advance(2)
	return true
}

func (s *splitter) choice() bool {
	pattern := math
	if s.isChoice() {
		pattern = choice
	}
	found := s.find(pattern)
	if found != "" {
		s.keep(found)
	}
	return found != ""
}

func (s *splitter) bracket() bool {
	if s.has(")") {
		s.endCommand()
		s.isPattern = false
		s.advance(1)
		return true
	}
	if !s.has("(") {
		return false
	}
	if s.isPattern {
		s.advance(1)
		return true
	}
	s.endCommand()
	s.inside("(", ")")
	return true
}

// isChoice reports whether a bracket belongs to a pattern, since it stands in a word or a test.
func (s *splitter) isChoice() bool {
	if !choice.MatchString(s.rest()) {
		return false
	}
	isTest := slices.ContainsFunc(s.words, func(w word) bool { return w.text == "[[" })
	return isTest || s.isOpen && !s.follows("=<>")
}

func (s *splitter) quote() bool {
	if found := single.FindString(s.rest()); found != "" {
		s.keep(strings.Trim(strings.TrimPrefix(found, "$"), "'"))
		s.advance(len(found))
		return true
	}
	if s.has(`\`) {
		s.keep(s.advance(2)[1:])
		return true
	}
	if !s.has(`"`) {
		return false
	}
	s.keep("")
	s.advance(1)
	s.double(`"`)
	s.advance(1)
	return true
}

// double reads text where only a backslash and a substitution mean something.
func (s *splitter) double(end string) {
	for s.rest() != "" && !s.closes(end) {
		if s.substitution() {
			continue
		}
		if s.has(`\`) {
			s.advance(1)
		}
		s.keep(s.advance(1))
	}
}

func (s *splitter) closes(end string) bool { return end != "" && s.has(end) }

func (s *splitter) substitution() bool {
	if found := s.find(parameter) + s.find(math); found != "" {
		s.keep(found)
		return true
	}
	for open, closer := range map[string]string{"$(": ")", "`": "`"} {
		if s.has(open) {
			s.keep("$")
			s.inside(open, closer)
			return true
		}
	}
	return false
}

// here notes a here-document, whose text starts on the next line.
func (s *splitter) here() bool {
	if s.has("<<<") {
		s.keep(s.advance(3))
		return true
	}
	found := hereDoc.FindStringSubmatch(s.rest())
	if found == nil {
		return false
	}
	s.endWord()
	s.advance(len(found[0]))
	last := strings.Trim(found[1], `\'"`)
	reader := len(s.words) > 0 && shells[base(s.words[0].text)]
	s.blocks = append(s.blocks, block{last, last != found[1], reader})
	return true
}

func (s *splitter) readBlocks() {
	for _, b := range s.blocks {
		line := s.line
		text := s.advance(s.length(b))
		if b.isScript {
			s.commands = append(s.commands, split(text, line)...)
		} else if !b.isPlain {
			inner := &splitter{text: text, line: line}
			inner.double("")
			s.commands = append(s.commands, inner.commands...)
		}
		s.advance(strings.IndexByte(s.rest()+"\n", '\n') + 1)
	}
	s.blocks = nil
}

// length is how many bytes come before the block's last line.
func (s *splitter) length(b block) int {
	size := 0
	for line := range strings.Lines(s.rest()) {
		if strings.TrimSpace(line) == b.last {
			break
		}
		size += len(line)
	}
	return size
}
