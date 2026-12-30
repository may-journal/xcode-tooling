// Package journey tells an app's screens as each device shows them, and as a tree of what leads where.
package journey

import (
	"regexp"
	"slices"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// OnDevice is the screens of one device that have a picture. Its layout and then the device change what each one says.
func OnDevice(c *config.Config, device config.Device) []config.Screen {
	layout := c.LayoutOf(device)
	var there []config.Screen
	for _, screen := range c.Screens {
		if _, gone := layout.Instead.Find(screen.Name); gone || screen.Missing {
			continue
		}
		there = append(there, own(moved(screen, layout.Instead), layout.Changes, device))
	}
	return there
}

// WithMissing is a device's screens, then the ones with no picture yet, each on the ways of the one it is from.
func WithMissing(c *config.Config, device config.Device) []config.Screen {
	there, instead := OnDevice(c, device), c.LayoutOf(device).Instead
	for _, screen := range c.Screens {
		if !screen.Missing {
			continue
		}
		screen = own(screen, nil, device)
		if from := place(there, standsIn(instead, screen.From)); from >= 0 {
			there[from] = leading(there[from], screen)
		}
		there = append(there, screen)
	}
	return there
}

// leading is a screen with a way on to a missing one, which the map draws too.
func leading(from, to config.Screen) config.Screen {
	from.Leads = with(from.Leads, config.Way{To: to.Name, Says: to.Tap})
	if from.Branches != nil {
		from.Branches = append(slices.Clone(from.Branches), to.Name)
	}
	return from
}

// moved is a screen whose ways lead to what stands in for a screen the device lacks.
func moved(screen config.Screen, instead config.Ways) config.Screen {
	var leads config.Ways
	for _, way := range screen.Leads {
		way.To = standsIn(instead, way.To)
		if _, held := leads.Find(way.To); !held && way.To != screen.Name {
			leads = append(leads, way)
		}
	}
	screen.Leads = leads
	screen.Branches = movedNames(screen, instead)
	return screen
}

func movedNames(screen config.Screen, instead config.Ways) []string {
	if screen.Branches == nil {
		return nil
	}
	// A list with nothing left in it draws nothing, and no list at all draws every way.
	branches := []string{}
	for _, name := range screen.Branches {
		name = standsIn(instead, name)
		if name != screen.Name && !slices.Contains(branches, name) {
			branches = append(branches, name)
		}
	}
	return branches
}

func standsIn(instead config.Ways, name string) string {
	if other, ok := instead.Find(name); ok {
		return other
	}
	return name
}

// own is a screen with what the layout and then the device change in it, in the device's words.
func own(screen config.Screen, layout []config.Screen, device config.Device) config.Screen {
	for _, changes := range [][]config.Screen{layout, device.Changes} {
		if at := place(changes, screen.Name); at >= 0 {
			screen = changed(screen, changes[at])
		}
	}
	screen.Says, screen.Tap = Spoken(screen.Says, device), Spoken(screen.Tap, device)
	leads := make(config.Ways, len(screen.Leads))
	for at, way := range screen.Leads {
		leads[at] = config.Way{To: way.To, Says: Spoken(way.Says, device)}
	}
	screen.Leads = leads
	return screen
}

// changed is a screen with each thing the change names in place of its own. New ways on join the ones it has.
func changed(screen, change config.Screen) config.Screen {
	screen.Title = orElse(change.Title, screen.Title)
	screen.Says = orElse(change.Says, screen.Says)
	screen.Requirement = orElse(change.Requirement, screen.Requirement)
	screen.Tap = orElse(change.Tap, screen.Tap)
	if change.Branches != nil {
		screen.Branches = change.Branches
	}
	for _, way := range change.Leads {
		screen.Leads = with(screen.Leads, way)
	}
	return screen
}

func orElse(words, usual string) string {
	if words != "" {
		return words
	}
	return usual
}

// with is the ways with one more, or with its words in place of what the way to that screen said.
func with(leads config.Ways, way config.Way) config.Ways {
	leads = slices.Clone(leads)
	for at := range leads {
		if leads[at].To == way.To {
			leads[at] = way
			return leads
		}
	}
	return append(leads, way)
}

// place is where a screen stands among some, or less than 0.
func place(screens []config.Screen, name string) int {
	return slices.IndexFunc(screens, func(screen config.Screen) bool { return screen.Name == name })
}

var word = regexp.MustCompile(`\w+`)

// Spoken is the text with each word the device says in place of another, such as click for tap.
func Spoken(text string, device config.Device) string {
	return word.ReplaceAllStringFunc(text, func(one string) string { return standsIn(device.Swaps, one) })
}
