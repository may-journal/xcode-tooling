package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// site is what the stylesheets of one page say about motion.
type site struct {
	order []string
	// calmer holds each declaration under reduce, and stops those of them that turn motion off.
	calmer []placed
	stops  []placed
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
	if by := orderer(file); by != nil {
		s.order = by.LayerNames()
	}
	for _, other := range file.Set {
		if orderer(other) == orderer(file) {
			s.read(other)
		}
	}
	// A fade may read a token, so the tokens that reduce sets back come first.
	s.halt(isStill)
	s.halt(s.isFade)
	return s
}

func (s *site) halt(ends func(css.Decl) bool) {
	for _, decl := range s.calmer {
		if ends(decl.Decl) {
			s.stops = append(s.stops, decl)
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

func orderer(file *css.File) *css.File {
	if by := file.OrderedBy(); len(by) > 0 {
		return by[0]
	}
	return nil
}

// isStopped reports whether, for a person who asked for less, the stops win over a declaration
// on every element it styles.
func (s *site) isStopped(decl placed) bool {
	selectors := decl.In.Selectors()
	for _, selector := range selectors {
		if !slices.ContainsFunc(s.stops, func(stop placed) bool { return s.wins(stop, decl, selector) }) {
			return false
		}
	}
	return len(selectors) > 0
}

// wins follows the cascade: first !important, then the layer, then the selector, then the place.
func (s *site) wins(stop, decl placed, selector []css.Token) bool {
	if kindOf(stop.Decl) != kindOf(decl.Decl) || !covers(stop.In, selector) {
		return false
	}
	if ahead := s.ahead(stop, decl); ahead != 0 {
		return ahead > 0
	}
	return isSame(stop.In, selector) && isLater(stop, decl)
}

// ahead is above 0 when importance or layers let a stop win, below 0 when it loses, or else 0.
func (s *site) ahead(stop, decl placed) int {
	if stop.Important != decl.Important {
		return map[bool]int{true: 1, false: -1}[stop.Important]
	}
	if stop.Important {
		// Among !important rules, the earliest layer wins.
		return s.rank(decl.In) - s.rank(stop.In)
	}
	return s.rank(stop.In) - s.rank(decl.In)
}

// isLater reports whether a stop comes after a declaration. Two files load in an order that no
// stylesheet states, so there it counts as later.
func isLater(stop, decl placed) bool { return stop.file != decl.file || stop.Line >= decl.Line }

// rank is the place of a rule's layer, where a higher one wins and a rule in no layer wins over all.
func (s *site) rank(rule *css.Rule) int {
	name, isIn := rule.Layer()
	if !isIn {
		return len(s.order) + 1
	}
	if place := slices.Index(s.order, name); place >= 0 {
		return place
	}
	return len(s.order)
}

// covers reports whether a rule reaches every element of a selector, by the same selector or by *.
func covers(rule *css.Rule, selector []css.Token) bool {
	return isSame(rule, selector) || hasSelector(rule, everything(selector)...)
}

func isSame(rule *css.Rule, selector []css.Token) bool {
	return hasSelector(rule, css.Spelled(selector))
}

func hasSelector(rule *css.Rule, spelled ...string) bool {
	return slices.ContainsFunc(rule.Selectors(), func(one []css.Token) bool {
		return slices.Contains(spelled, css.Spelled(one))
	})
}

var pseudoElement = regexp.MustCompile(`::[\w-]+|:(?:before|after)\b`)

// everything lists the selectors that match all a selector does. A * leaves out ::before.
func everything(selector []css.Token) []string {
	pseudo := pseudoElement.FindString(css.Text(css.Subject(selector)))
	if pseudo == "" {
		return []string{"*"}
	}
	name := strings.TrimLeft(pseudo, ":")
	return []string{"*::" + name, "::" + name, "*:" + name, ":" + name}
}
