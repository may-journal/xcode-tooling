package page

import (
	"html"
	"slices"
	"strconv"
	"strings"
)

// The verbs of a template action. Every other action that prints is an output.
const (
	verbIf       = "if"
	verbRange    = "range"
	verbWith     = "with"
	verbElse     = "else"
	verbEnd      = "end"
	verbDefine   = "define"
	verbBlock    = "block"
	verbTemplate = "template"
	verbOutput   = "output"
	// verbSilent prints nothing: a comment, an assignment, a break or a continue.
	verbSilent = "silent"
)

// openers are the verbs that an {{end}} closes.
var openers = []string{verbIf, verbRange, verbWith, verbDefine, verbBlock}

// verbs are the words that mean a verb when they start an action.
var verbs = append([]string{verbElse, verbEnd, verbTemplate}, openers...)

// action is one {{ }}.
type action struct {
	verb string
	// name is the template that define, block or template names.
	name string
	// chained marks {{else if}} and {{else with}}, after which no arm may run.
	chained bool
}

// actionEnd returns the offset just past the action that starts at pos, or -1
// when none starts there or it never closes.
func actionEnd(src string, pos int) int {
	if !strings.HasPrefix(src[pos:], "{{") {
		return -1
	}
	if end := quotedEnd(src, pos+2); end > 0 {
		return end
	}
	// Text for another kind of template may hold one lone quote.
	if at := strings.Index(src[pos:], "}}"); at > 0 {
		return pos + at + 2
	}
	return -1
}

// quotedEnd finds the }} past pos that sits in no string and no comment.
func quotedEnd(src string, pos int) int {
	for pos < len(src) {
		if strings.HasPrefix(src[pos:], "}}") {
			return pos + 2
		}
		next := skipQuoted(src, pos)
		if next < 0 {
			return -1
		}
		pos = next
	}
	return -1
}

// skipQuoted returns the offset past the string, comment or single byte at pos,
// or -1 for one that never closes.
func skipQuoted(src string, pos int) int {
	switch {
	case strings.HasPrefix(src[pos:], "/*"):
		return after(src, pos+2, "*/")
	case src[pos] == '`':
		return after(src, pos+1, "`")
	case src[pos] == '"' || src[pos] == '\'':
		return stringEnd(src, pos)
	}
	return pos + 1
}

// after returns the offset past the next mark from pos on, or -1.
func after(src string, pos int, mark string) int {
	at := strings.Index(src[pos:], mark)
	if at < 0 {
		return -1
	}
	return pos + at + len(mark)
}

// stringEnd returns the offset past the string that the quote at pos opens.
func stringEnd(src string, pos int) int {
	for at := pos + 1; at < len(src); at++ {
		switch src[at] {
		case '\\':
			at++
		case src[pos]:
			return at + 1
		}
	}
	return -1
}

// readAction reads the text of one action, braces included.
func readAction(text string) action {
	inner := strings.TrimSuffix(strings.TrimPrefix(text, "{{"), "}}")
	inner = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(inner, "-"), "-"))
	word, rest, _ := strings.Cut(inner, " ")
	if slices.Contains(verbs, word) {
		rest = strings.TrimSpace(rest)
		return action{verb: word, name: quotedName(rest), chained: word == verbElse && rest != ""}
	}
	if isSilent(inner) {
		return action{verb: verbSilent}
	}
	return action{verb: verbOutput}
}

// quotedName is the string that starts text, or empty.
func quotedName(text string) string {
	quoted, err := strconv.QuotedPrefix(text)
	if err != nil {
		return ""
	}
	name, _ := strconv.Unquote(quoted)
	return name
}

// isSilent reports whether an action prints nothing.
func isSilent(inner string) bool {
	if inner == "" || inner == "break" || inner == "continue" {
		return true
	}
	return strings.HasPrefix(inner, "/*") || isAssignment(inner)
}

// isAssignment reports whether an action only sets a variable.
func isAssignment(inner string) bool {
	if !strings.HasPrefix(inner, "$") {
		return false
	}
	_, rest, _ := strings.Cut(inner, " ")
	rest = strings.TrimSpace(rest)
	return strings.HasPrefix(rest, ":=") || strings.HasPrefix(rest, "= ")
}

// Printed is the text a value shows, trimmed. An action that prints stays as it
// is written, and any other goes.
func Printed(value string) string {
	var out strings.Builder
	for pos := 0; pos < len(value); {
		end := actionEnd(value, pos)
		if end < 0 {
			out.WriteByte(value[pos])
			pos++
			continue
		}
		if prints(readAction(value[pos:end])) {
			out.WriteString(value[pos:end])
		}
		pos = end
	}
	return strings.TrimSpace(html.UnescapeString(out.String()))
}

// prints reports whether an action puts text on the page.
func prints(a action) bool {
	return a.verb == verbOutput || a.verb == verbTemplate
}

// IsDynamic reports whether an action writes some of the value.
func IsDynamic(value string) bool {
	return strings.Contains(value, "{{")
}
