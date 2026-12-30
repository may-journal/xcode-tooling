// css-short-files fails a stylesheet that is long, or that holds two components.
//
// A short file named for its component is easy to find, to read whole and to delete. A long one
// gathers rules that nobody dares to touch.
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

const maxLines = 200

var rule = css.Check("css-short-files", judge)

func main() { kit.Main(rule) }

func judge(file *css.File) []kit.Finding {
	var found []kit.Finding
	if file.Lines > maxLines {
		found = append(found, file.Find(maxLines+1, fmt.Sprintf("the file has %d lines, and %d is the most", file.Lines, maxLines),
			"move each component to a file of its own"))
	}
	whole := components(file)
	for _, other := range whole[min(1, len(whole)):] {
		found = append(found, file.Find(other.line, fmt.Sprintf("%s and %s are two components, which style nothing of each other", whole[0].name, other.name),
			"move "+other.name+" to a file of its own"))
	}
	return found
}

// component is a group of classes that style each other's elements.
type component struct {
	name    string
	line    int
	classes map[string]bool
	// hasParts is false for a utility, a class that styles one element alone.
	hasParts bool
}

// components lists the groups of classes in a file, without its utilities.
func components(file *css.File) []*component {
	pageStates := statesOfPage(file)
	var groups []*component
	for _, rule := range file.Rules() {
		for _, selector := range rule.Selectors() {
			groups = join(groups, read(selector, rule.Line, pageStates))
		}
	}
	return slices.DeleteFunc(groups, func(c *component) bool { return !c.hasParts })
}

// statesOfPage are the classes that sit on the page itself, as in html.is-loading. Such a class
// says how the page is, and one component after another may answer to it.
func statesOfPage(file *css.File) map[string]bool {
	states := map[string]bool{}
	for _, rule := range file.Rules() {
		for _, selector := range rule.Selectors() {
			for _, element := range css.Elements(selector) {
				addStates(states, element.Own)
			}
		}
	}
	return states
}

// addStates adds the classes of one element, when it is the page.
func addStates(states map[string]bool, element []css.Token) {
	if len(element) == 0 || !(element[0].IsAny("html", "body") || css.HasState(element, "root")) {
		return
	}
	for _, class := range classes(element) {
		states[class] = true
	}
}

// isState reports whether a class names a state by its first word.
func isState(class string) bool {
	return strings.HasPrefix(class, "is-") || strings.HasPrefix(class, "has-")
}

// read makes a component of one selector. One that names no class but a state
// styles bare elements, and is no component.
func read(selector []css.Token, line int, pageStates map[string]bool) *component {
	one := &component{line: line, classes: map[string]bool{}}
	own := slices.DeleteFunc(classes(selector), func(class string) bool { return pageStates[class] || isState(class) })
	for _, class := range own {
		block, part, _ := strings.Cut(class, "__")
		block, _, _ = strings.Cut(block, "--")
		one.classes[block] = true
		one.hasParts = one.hasParts || part != "" || selectsInside(selector)
		if one.name == "" {
			one.name = "." + block
		}
	}
	return one
}

func classes(selector []css.Token) []string {
	var found []string
	for i, token := range selector {
		if i > 0 && selector[i-1].Is(".") && token.Kind == css.Ident {
			found = append(found, token.Text)
		}
	}
	return found
}

// selectsInside reports whether a selector goes from one element to another it names. A utility
// such as .stack > * + * names none.
func selectsInside(selector []css.Token) bool {
	subject := css.Subject(selector)
	return len(subject) > 0 && len(subject) < len(selector) && !subject[0].Is("*")
}

// join adds a component to the groups, and makes one group of all that share a class with it.
func join(groups []*component, one *component) []*component {
	var kept []*component
	for _, group := range groups {
		if !group.shares(one) {
			kept = append(kept, group)
			continue
		}
		one.absorb(group)
	}
	kept = append(kept, one)
	slices.SortStableFunc(kept, func(a, b *component) int { return a.line - b.line })
	return kept
}

func (c *component) shares(other *component) bool {
	for class := range other.classes {
		if c.classes[class] {
			return true
		}
	}
	return false
}

// absorb adds an earlier component to this one, which then goes by its name and line.
func (c *component) absorb(other *component) {
	if other.line <= c.line {
		c.name, c.line = other.name, other.line
	}
	for class := range other.classes {
		c.classes[class] = true
	}
	c.hasParts = c.hasParts || other.hasParts
}
