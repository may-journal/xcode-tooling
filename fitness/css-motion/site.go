package main

import (
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// site is what the stylesheets of one page say about motion.
type site struct {
	// calmer holds each declaration under reduce, and stops those of them that turn motion off.
	calmer []placed
	stops  []css.Placed
	// tokens holds the values of each custom property.
	tokens map[string][]placed
}

// placed is a declaration with its file.
type placed struct {
	css.Decl
	file *css.File
}

// gather reads the stylesheets that share a layer order with a file, which are those of its page.
func gather(file *css.File) *site {
	s := &site{tokens: map[string][]placed{}}
	for _, other := range file.Page() {
		s.read(other)
	}
	// A fade may read a token, so the tokens that reduce sets back come first.
	s.halt(isStill)
	s.halt(s.isFade)
	return s
}

func (s *site) halt(ends func(css.Decl) bool) {
	for _, decl := range s.calmer {
		if ends(decl.Decl) {
			s.stops = append(s.stops, decl.file.Place(decl.Decl)...)
		}
	}
}

// read keeps the tokens of a file, and what it says under reduce.
func (s *site) read(file *css.File) {
	for _, decl := range file.Decls() {
		one := placed{decl, file}
		if decl.IsCustom() {
			s.tokens[decl.Name] = append(s.tokens[decl.Name], one)
		}
		if isUnder(decl.In, reduce) {
			s.calmer = append(s.calmer, one)
		}
	}
}

// isStopped reports whether, for a person who asked for less, the stops win over a declaration
// on every element it styles.
func (s *site) isStopped(decl placed) bool {
	all := decl.file.Place(decl.Decl)
	return len(all) > 0 && !slices.ContainsFunc(all, func(one css.Placed) bool {
		return !slices.ContainsFunc(s.stops, func(stop css.Placed) bool {
			return kindOf(stop.Decl) == kindOf(one.Decl) && covers(stop, one) && stop.WinsOver(one)
		})
	})
}

// covers reports whether a stop reaches every element of a selector. A * leaves out ::before.
func covers(stop, one css.Placed) bool {
	broad, narrow := lastOf(stop.Selector), lastOf(one.Selector)
	return css.PartOf(broad.Own) == css.PartOf(narrow.Own) &&
		broad.Covers(narrow, func(simple []css.Token) bool { return css.PseudoElement(simple) != "" })
}

func lastOf(selector []css.Token) css.Element {
	elements := css.Elements(selector)
	return elements[len(elements)-1]
}
