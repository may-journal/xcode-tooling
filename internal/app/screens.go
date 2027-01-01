package app

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
)

// moment is one screen of a device, which is one picture of it.
type moment struct {
	*requirement
	id, group string
	// fact is what the picture's test did, or nil when neither a capture run nor the picture's note tells it.
	fact  *fact
	leads config.Ways
}

func (m *moment) after() string {
	if m.fact == nil {
		return ""
	}
	return m.fact.After
}

// step is the one the picture shows, or the requirement's first.
func (m *moment) step() *step {
	if m.fact != nil {
		if held := m.requirement.step(m.fact.Step); held != nil {
			return held
		}
	}
	return m.steps[0]
}

// screens are what the map shows of one device, with what the app opens on first.
func (a *App) screens(device string, fresh bool) []config.Screen {
	all := a.moments(device, a.shown(device, fresh))
	a.held[device] = all
	if len(a.faults) > 0 || len(all) == 0 {
		return nil
	}
	l := &linker{diagram: a.diagram, moments: all}
	l.follow()
	l.start()
	l.arrows()
	screens := make([]config.Screen, len(all))
	for at, one := range all {
		screens[at] = l.screen(one)
	}
	first := slices.Index(all, l.first)
	screens = slices.Concat(screens[first:first+1], screens[:first], screens[first+1:])
	return forward(screens)
}

// moments are the pictures of each requirement in turn.
func (a *App) moments(device string, names []string) []*moment {
	a.checkNames(device, names)
	var all []*moment
	for _, doc := range a.docs {
		for _, held := range doc.requirements {
			// checkDocs has named it already.
			if len(held.steps) > 0 {
				all = append(all, a.momentsOf(device, names, moment{requirement: held, group: doc.number})...)
			}
		}
	}
	for _, one := range all {
		a.checkFact(device, names, one)
	}
	return all
}

// momentsOf are the pictures of one requirement, each like the bare one.
func (a *App) momentsOf(device string, names []string, bare moment) []*moment {
	var own []*moment
	for _, name := range names {
		if numberOf(name) == bare.number {
			made := bare
			made.id, made.fact = name, a.factOf(device, name)
			own = append(own, &made)
		}
	}
	slices.SortStableFunc(own, inOrder)
	return own
}

// numberOf is the requirement that a picture's name starts with.
func numberOf(name string) string { return momentName.FindStringSubmatch(name)[1] }

// inOrder sorts the pictures of one requirement by their step, then the one that comes after the other.
func inOrder(one, two *moment) int {
	return cmp.Or(
		slices.Compare(numbers(one.step().number), numbers(two.step().number)),
		cmp.Compare(rank(one, two), rank(two, one)),
		strings.Compare(one.id, two.id),
	)
}

func rank(one, other *moment) int {
	if one.after() == other.id {
		return 1
	}
	return 0
}

// numbers are the parts of a step's number, so that 1.10 comes after 1.9.
func numbers(step string) []int {
	var all []int
	for _, part := range strings.Split(step, ".") {
		whole, _ := strconv.Atoi(part)
		all = append(all, whole)
	}
	return all
}

// checkNames names each picture of a requirement that is not there.
func (a *App) checkNames(device string, names []string) {
	for _, name := range names {
		if a.requirement(numberOf(name)) == nil {
			a.faults.add("%s on %s shows %s, which no requirement doc has", name, device, numberOf(name))
		}
	}
}

// checkFact names a step, or a picture before this one, that is not there. A note can be older than the docs, and the
// map does without what is wrong in it.
func (a *App) checkFact(device string, names []string, one *moment) {
	if one.fact == nil {
		return
	}
	wrong := &a.faults
	if a.captures.fact(device, one.id) == nil {
		wrong = &a.old
	}
	if step := one.fact.Step; one.requirement.step(cmp.Or(step, one.steps[0].number)) == nil {
		wrong.add("%s on %s shows step %s, which %s does not have", one.id, device, step, one.number)
		one.fact.Step = ""
	}
	if after := one.after(); !slices.Contains(append(names, ""), after) {
		wrong.add("%s on %s is after %s, which has no picture", one.id, device, after)
		one.fact.After = ""
	}
}

// screen is a moment as the map shows it.
func (l *linker) screen(one *moment) config.Screen {
	said := make([]string, len(one.step().then))
	for at, words := range one.step().then {
		said[at] = sentence(words)
	}
	return config.Screen{
		Words:       config.Words{Title: one.name, Says: strings.Join(said, " ")},
		Name:        one.id,
		Requirement: one.number,
		Group:       one.group,
		Leads:       one.leads,
	}
}

func sentence(words string) string {
	words = capital(words)
	if strings.ContainsAny(words[len(words)-1:], ".!?") {
		return words
	}
	return words + "."
}

// myself is the start of a WHEN that a guest says, with the verb after it.
var myself = regexp.MustCompile(`^I (\S+)`)

// tapped is what to do for a step, such as "Tap Next" for "I tap Next".
func tapped(when string) string {
	found := myself.FindStringSubmatch(when)
	if found == nil || slices.Contains([]string{"am", "was", "have", "had", "can", "will"}, found[1]) {
		return capital(when)
	}
	return capital(strings.TrimPrefix(when, "I "))
}

// forward leaves out each way back to a screen that a reader came through, which the breadcrumbs lead to already.
func forward(screens []config.Screen) []config.Screen {
	tree := journey.Grow(screens)
	for at, node := range tree.Nodes {
		above := node.Above()
		screens[at].Leads = slices.DeleteFunc(slices.Clone(node.Leads), func(way config.Way) bool {
			return slices.ContainsFunc(above, func(up *journey.Node) bool { return up.Name == way.To })
		})
	}
	return screens
}
