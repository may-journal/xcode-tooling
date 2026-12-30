package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// instant is the longest a change may take, in seconds, and still show no motion.
const instant = 0.01

const scroll = "scroll-behavior"

// kinds gives the kind of motion that each property starts or stops.
var kinds = map[string]string{
	"transition": "transition", "transition-duration": "transition", "transition-property": "transition",
	"animation": "animation", "animation-duration": "animation", "animation-name": "animation",
	"animation-timeline": "animation", scroll: scroll,
}

// kindOf is the kind of motion a declaration starts or stops, or "". A custom property is its own.
func kindOf(decl css.Decl) string {
	if decl.IsCustom() {
		return decl.Name
	}
	return kinds[plain(decl)]
}

// plain is a property without the prefix of an older browser.
func plain(decl css.Decl) string { return strings.TrimPrefix(decl.Name, "-webkit-") }

// starts lists the properties that set something in motion with a word.
var starts = map[string]bool{scroll: true, "animation-timeline": true}

// timed lists the properties that hold how long a motion takes, and which parts of each may move.
var timed = map[string]func([]css.Token) bool{
	"transition": isTravel, "transition-duration": anyPart, "animation": anyPart, "animation-duration": anyPart,
}

// moves reports whether a declaration sets something in motion.
func (s *site) moves(decl css.Decl) bool {
	name := plain(decl)
	if name == "transition-duration" && !travels(decl.In) {
		return false
	}
	if starts[name] {
		return !css.IsWide(decl.Value) && !css.Has(decl.Value, "none", "auto")
	}
	return s.anyLasts(css.Split(decl.Value), timed[name])
}

func anyPart([]css.Token) bool { return true }

func (s *site) anyLasts(parts [][]css.Token, counts func([]css.Token) bool) bool {
	return slices.ContainsFunc(parts, func(part []css.Token) bool { return counts != nil && counts(part) && s.lasts(part) })
}

// isTravel reports whether a transition may move something. One of color or opacity alone is a
// fade, which is what a page should show in place of motion.
func isTravel(part []css.Token) bool {
	return !slices.ContainsFunc(css.Top(part), func(t css.Token) bool { return t.IsAny(fades...) })
}

// travels reports whether the properties a rule names for its transition may move something. The last
// declaration that names any decides.
func travels(rule *css.Rule) bool {
	mayMove := true
	for _, decl := range rule.Decls {
		if name := plain(decl); name == "transition-property" || name == "transition" {
			mayMove = !css.Has(css.Top(decl.Value), "none") && slices.ContainsFunc(css.Split(decl.Value), isTravel)
		}
	}
	return mayMove
}

var fades = []string{
	"opacity", "visibility", "color", "background-color", "border-color", "outline-color", "fill", "stroke",
	"text-decoration-color", "box-shadow", "text-shadow", "accent-color", "caret-color",
	"border-block-color", "border-inline-color",
}

// lasts reports whether one part of a value takes time. Its first time is how long it takes, and
// a second one only delays it.
func (s *site) lasts(part []css.Token) bool {
	for i, token := range part {
		if isTime(token) {
			return isLong(token)
		}
		if token.Is("var(") && s.mayTime(css.Vars(part[i:])[0]) {
			return !s.isStilled(css.Vars(part[i:])[0])
		}
	}
	return false
}

// mayTime reports whether a custom property may hold a time. One that no stylesheet sets may.
func (s *site) mayTime(name string) bool {
	return len(s.tokens[name]) == 0 || slices.ContainsFunc(s.tokens[name], holdsTime)
}

func isTime(token css.Token) bool { return token.Unit() == "s" || token.Unit() == "ms" }

// isLong reports whether a time shows. One that a template writes may be any length.
func isLong(token css.Token) bool {
	seconds := token.Amount()
	if token.Unit() == "ms" {
		seconds /= 1000
	}
	return token.Written() || seconds > instant
}

func holdsTime(value placed) bool { return slices.ContainsFunc(value.Value, isTime) }

func holdsLong(value placed) bool {
	return slices.ContainsFunc(value.Value, func(t css.Token) bool { return isTime(t) && isLong(t) })
}

// isStilled reports whether a custom property holds no time for a person who asked for less. Each
// value that does is then only for the others, or is set back under reduce.
func (s *site) isStilled(name string) bool {
	for _, value := range s.tokens[name] {
		if holdsLong(value) && !isUnder(value.In, welcome) && !s.isStopped(value) {
			return false
		}
	}
	return len(s.tokens[name]) > 0
}

// isStill reports whether a declaration sets its kind of motion to nothing.
func isStill(decl css.Decl) bool {
	if kindOf(decl) == "" {
		return false
	}
	if css.Has(css.Top(decl.Value), "none") {
		return true
	}
	if plain(decl) == scroll {
		return css.Has(decl.Value, "auto")
	}
	return holdsTime(placed{Decl: decl}) && !holdsLong(placed{Decl: decl})
}

// isFade reports whether a declaration leaves a transition with nothing that moves.
func (s *site) isFade(decl css.Decl) bool {
	switch decl.Name {
	case "transition":
		return !s.moves(decl)
	case "transition-property":
		return !travels(decl.In)
	}
	return false
}
