package app

import (
	"cmp"
	"slices"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// linker finds what leads where on one device.
type linker struct {
	diagram *diagram
	moments []*moment
	// first is what the app opens on, and opening the node of the diagram that shows it.
	first   *moment
	opening *node
}

func (l *linker) find(id string) *moment {
	return one(l.moments, func(held *moment) bool { return held.id == id })
}

// follow links each picture to the one before it in the same test.
func (l *linker) follow() {
	for _, one := range l.moments {
		if before := l.find(one.after()); before != nil {
			lead(before, one, l.words(one, before))
		}
	}
}

// words are what to tap for a moment: its WHEN, or what the test tapped when the WHEN says nothing new.
func (l *linker) words(one, before *moment) string {
	if one.fact != nil && !one.moves(before) {
		return cmp.Or(one.fact.words(), tapped(one.step().when))
	}
	return tapped(one.step().when)
}

// moves says whether the picture shows a WHEN of its own, apart from the picture before it.
func (m *moment) moves(before *moment) bool {
	return m.fact.Step != "" && (before == nil || before.step() != m.step())
}

func lead(from, to *moment, says string) {
	if _, held := from.leads.Find(to.id); !held && from != to {
		from.leads = append(from.leads, config.Way{To: to.id, Says: says})
	}
}

// start finds what the app opens on: the first picture of the nearest node to a persona that has one. An app with no
// picture opens on its first requirement.
func (l *linker) start() {
	l.first = l.moments[0]
	line := l.diagram.walk()
	if !l.open(line, func(one *moment) bool { return one.pictured }) {
		l.open(line, func(*moment) bool { return true })
	}
}

func (l *linker) open(line []*node, passes func(*moment) bool) bool {
	there := some(l.moments, passes)
	for _, node := range line {
		if held := one(there, node.has); held != nil {
			l.first, l.opening = held, node
			return true
		}
	}
	return false
}

func (n *node) has(one *moment) bool { return n.shows(one.requirement) }

// arrows links requirements by the arrows between the nodes that name them.
func (l *linker) arrows() {
	if l.opening != nil {
		l.join([]*moment{l.first}, l.opening)
	}
	for _, one := range l.diagram.arrows {
		l.join(l.sources(one.from, nil), one.to)
	}
}

func (l *linker) join(from []*moment, to *node) {
	for _, one := range from {
		for _, other := range l.entries(to) {
			if other != l.first {
				lead(one, other, l.words(other, nil))
			}
		}
	}
}

// sources are what an arrow leaves from: the first picture of its node, or of the nodes before one that has none. A
// persona is no screen, so nothing leaves from one.
func (l *linker) sources(from *node, seen []*node) []*moment {
	if from.persona || slices.Contains(seen, from) {
		return nil
	}
	if own := l.source(from); own != nil {
		return []*moment{own}
	}
	var all []*moment
	for _, before := range l.diagram.before(from) {
		all = append(all, l.sources(before, append(seen, from))...)
	}
	return all
}

func (l *linker) source(from *node) *moment {
	if from.has(l.first) {
		return l.first
	}
	return one(l.moments, func(held *moment) bool { return held.pictured && from.has(held) })
}

// entries are what an arrow into a node leads to, for each thing the node names.
func (l *linker) entries(to *node) []*moment {
	var all []*moment
	for _, name := range to.names {
		only := &node{names: []string{name}}
		all = append(all, entriesOf(some(l.moments, only.has))...)
	}
	return all
}

// entriesOf are the pictures that open a test, or else the first picture, or else the first requirement with none.
func entriesOf(there []*moment) []*moment {
	pictured := some(there, func(one *moment) bool { return one.pictured })
	opens := some(pictured, func(one *moment) bool { return one.after() == "" })
	switch {
	case len(opens) > 0:
		return opens
	case len(pictured) > 0:
		return pictured[:1]
	}
	return there[:min(1, len(there))]
}
