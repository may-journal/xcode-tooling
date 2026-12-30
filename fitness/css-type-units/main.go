// css-type-units fails a font size that ignores the text size a reader chose.
//
// A size in px stays the same when a person sets larger text in the browser. A size from the window
// alone stays the same when they zoom.
package main

import (
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

const fix = "use rem or em, or a clamp() that starts and ends in them"

var rule = css.Check("css-type-units", judge)

func main() { kit.Main(rule) }

func judge(file *css.File) []kit.Finding {
	var found []kit.Finding
	tokens := map[string]bool{}
	for _, decl := range file.Decls() {
		size := sizeOf(decl)
		if wrong := misfit(size, isPrinted(decl.In)); wrong != "" {
			found = append(found, file.Find(decl.Line, "the font size "+css.Text(size)+wrong, fix))
		}
		for _, word := range css.Words(size) {
			if word[0].Is("var(") {
				tokens[css.Vars(word)[0]] = true
			}
		}
	}
	return append(found, inTokens(file, tokens)...)
}

// inTokens finds a fixed size in a custom property that this file reads as a font size.
func inTokens(file *css.File, tokens map[string]bool) []kit.Finding {
	var found []kit.Finding
	for _, decl := range file.Decls() {
		if !decl.IsCustom() || !tokens[decl.Name] {
			continue
		}
		if wrong := misfit(css.Before(decl.Value, "/"), isPrinted(decl.In)); wrong != "" {
			found = append(found, file.Find(decl.Line, "the font size "+decl.Name+", "+css.Text(decl.Value)+","+wrong, fix))
		}
	}
	return found
}

// sizeOf is the font size a declaration sets. In the font shorthand it stands before the line height,
// and it may be any of the custom properties there.
func sizeOf(decl css.Decl) []css.Token {
	if decl.Name == "font-size" {
		return decl.Value
	}
	if decl.Name != "font" {
		return nil
	}
	front := css.Before(decl.Value, "/")
	for _, word := range css.Words(front) {
		if slices.ContainsFunc(word, isLength) {
			return word
		}
	}
	return front
}

func isLength(token css.Token) bool { return token.Unit() != "" && token.Unit() != "deg" }

// misfit says what is wrong with a font size, or "".
func misfit(size []css.Token, isPrint bool) string {
	switch {
	case uses(size, "px"):
		return " is in px, which ignores the text size the reader chose"
	case isPrint:
		return ""
	case uses(size, paper...):
		return " is in a unit of paper, which ignores the text size the reader chose"
	case !mayGrow(size):
		return " follows the window alone, so zoom does not make it larger"
	}
	return ""
}

// mayGrow reports whether zoom makes a size larger, as it does unless the window alone sets it.
func mayGrow(size []css.Token) bool {
	return !uses(size, window...) || uses(size, relative...) || len(css.Vars(size)) > 0
}

func uses(size []css.Token, units ...string) bool {
	return slices.ContainsFunc(size, func(t css.Token) bool {
		return t.Unit() != "" && slices.Contains(units, t.Unit())
	})
}

var (
	paper    = []string{"pt", "pc", "in", "cm", "mm", "q"}
	relative = []string{"rem", "em", "%", "ch", "rch", "ex", "rex", "cap", "rcap", "ic", "ric", "lh", "rlh"}
	window   = []string{
		"vw", "vh", "vi", "vb", "vmin", "vmax", "svw", "svh", "svi", "svb", "svmin", "svmax",
		"lvw", "lvh", "lvi", "lvb", "lvmin", "lvmax", "dvw", "dvh", "dvi", "dvb", "dvmin", "dvmax",
		"cqw", "cqh", "cqi", "cqb", "cqmin", "cqmax",
	}
)

// isPrinted reports whether a rule is for paper alone, where a point is a real size.
func isPrinted(rule *css.Rule) bool {
	return rule.Inside("page") || rule.Above(func(r *css.Rule) bool {
		return r.At == "media" && len(css.Split(r.Prelude)) == 1 && r.Prelude[0].Is("print")
	}) != nil
}
