// Package script reads TypeScript for the checks that judge it. It splits a file
// into tokens, so words in a comment or a string never count as code. It then
// finds what the code does with an object's properties.
package script

import (
	"path"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// endings are the names a TypeScript file can have.
var endings = []string{".ts", ".tsx", ".mts", ".cts"}

// assigns is every mark that writes to what stands before it.
var assigns = words("= += -= *= /= %= **= <<= >>= >>>= &= |= ^= &&= ||= ??=")

// opening and closing are the brackets.
var opening, closing = words("( [ { ${"), words(") ] }")

// Rule is a check that judges each TypeScript file on its own.
func Rule(name string, judge func(*Code) []kit.Finding) kit.Check {
	return kit.Check{Name: name, Files: `\.(?:tsx?|[cm]ts)$`, Run: func(repo *kit.Repo) ([]kit.Finding, error) {
		files, err := repo.Files(endings...)
		var found []kit.Finding
		for _, file := range files {
			found = append(found, judge(read(file))...)
		}
		return found, err
	}}
}

// Code is one file's tokens.
type Code struct {
	Path   string
	Tokens []Token
	// pairs is the place of each bracket's other one.
	pairs map[int]int
}

func read(file kit.File) *Code {
	tokens := lex(file.Text, strings.EqualFold(path.Ext(file.Path), ".tsx"))
	return &Code{file.Path, tokens, pair(tokens)}
}

// Finding is what breaks a rule at a token.
func (c *Code) Finding(at int, message, fix string) kit.Finding {
	return kit.Finding{File: c.Path, Line: c.At(at).Line, Message: message, Fix: fix}
}

// At is the token at a place, or an empty mark outside the file.
func (c *Code) At(at int) Token {
	if at < 0 || at >= len(c.Tokens) {
		return Token{Kind: Mark}
	}
	return c.Tokens[at]
}

// Is reports whether the token is this mark.
func (c *Code) Is(at int, mark string) bool { return c.At(at) == Token{Mark, mark, c.At(at).Line} }

// Access is one use of an object's property, as object.name or object["name"].
type Access struct {
	// Object is the last token of the object.
	Object int
	// Name is the property's, or empty when the code works it out.
	Name string
	// At is the name's token.
	At int
	// Next is the token after the access.
	Next int
}

// Accesses lists each use of a property, in order.
func (c *Code) Accesses() []Access {
	var found []Access
	for at := range c.Tokens {
		if a, ok := c.access(at); ok {
			found = append(found, a)
		}
	}
	return found
}

// access is the use that the dot or the bracket at the token starts, if it starts one.
func (c *Code) access(at int) (Access, bool) {
	name := at + 1
	if isDot(c.At(at)) && c.At(name).Kind == Name {
		return Access{at - 1, c.At(name).Value, name, name + 1}, true
	}
	if !c.Is(at, "[") || !c.endsValue(at-1) {
		return Access{}, false
	}
	return c.inBrackets(at), true
}

// inBrackets is the use whose bracket opens at the token.
func (c *Code) inBrackets(at int) Access {
	a := Access{c.beforeDot(at - 1), "", at + 1, c.Close(at) + 1}
	if t := c.At(a.At); a.Next == a.At+2 && t.Kind == Text {
		a.Name = t.Value
	}
	return a
}

// beforeDot is the token before a ?. there, or that token itself.
func (c *Code) beforeDot(at int) int {
	if c.Is(at, "?.") {
		return at - 1
	}
	return at
}

// endsValue reports whether a value can end at the token, so that a bracket after it reads a property.
func (c *Code) endsValue(at int) bool {
	t := c.At(at)
	if t.Kind == Mark {
		return slices.Contains([]string{")", "]", "?."}, t.Value)
	}
	return t.Kind != Name || !beforeValue[t.Value]
}

// Assigned reports whether the code writes to what ends before the token.
func (c *Code) Assigned(at int) bool { return c.At(at).isMark(assigns) }

// Args is the first token of each argument of the call that starts at the token, or none when it starts no call.
func (c *Code) Args(at int) []int {
	if c.Is(at, "?.") {
		at++
	}
	if !c.Is(at, "(") {
		return nil
	}
	return c.Items(at)
}

// Fields is Items for the object literal that starts at the token, and none for any other value.
func (c *Code) Fields(at int) []int {
	if !c.Is(at, "{") {
		return nil
	}
	return c.Items(at)
}

// Items is the first token of each item in the brackets that open at the token.
func (c *Code) Items(open int) []int {
	var items []int
	end := c.Close(open)
	for at, isStart := open+1, true; at < end; at++ {
		if isStart {
			items = append(items, at)
		}
		isStart = c.Is(at, ",")
		at = max(at, c.Close(at))
	}
	return items
}

// Close is the bracket that closes the one at the token, or -1 when none opens there.
func (c *Code) Close(open int) int {
	if end, ok := c.pairs[open]; ok && end > open {
		return end
	}
	return -1
}

// pair finds the other bracket of each. One that nothing closes ends with the file.
func pair(tokens []Token) map[int]int {
	pairs := map[int]int{}
	var open []int
	for at, t := range tokens {
		if t.isMark(opening) {
			open = append(open, at)
			pairs[at] = len(tokens)
		}
		if last := len(open) - 1; last >= 0 && t.isMark(closing) {
			pairs[open[last]], pairs[at] = at, open[last]
			open = open[:last]
		}
	}
	return pairs
}

func (t Token) isMark(set map[string]bool) bool { return t.Kind == Mark && set[t.Value] }

// Key is the name an item of an object literal sets, with its token, or empty when it can't be told.
func (c *Code) Key(item int) (string, int) {
	if c.Is(item, "[") {
		item++
	}
	if t := c.At(item); t.Kind == Text || t.Kind == Name {
		return t.Value, item
	}
	return "", item
}
