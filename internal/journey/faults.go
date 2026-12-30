package journey

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// Frames are the kinds of frame a map can draw.
var Frames = []string{"phone", "fold-closed", "fold-open", "tablet", "window"}

// faults looks for names in the config that nothing answers to.
type faults struct {
	*config.Config
	found []string
}

// Faults names every way, part, layout, frame and requirement in the config that leads nowhere, each once.
func Faults(c *config.Config) []string {
	f := &faults{Config: c}
	f.empty()
	// With no screen or no device there is nothing more to read.
	if len(c.Screens) == 0 || len(c.Devices) == 0 {
		return f.found
	}
	f.names()
	f.changes()
	f.ways()
	f.deadEnds()
	f.parts()
	f.missing()
	f.devices()
	f.layouts()
	f.requirements()
	f.branches()
	for _, device := range c.Devices {
		f.onDevice(device)
	}
	return f.found
}

func (f *faults) add(format string, values ...any) {
	if says := fmt.Sprintf(format, values...); !slices.Contains(f.found, says) {
		f.found = append(f.found, says)
	}
}

func (f *faults) empty() {
	for _, held := range []struct {
		name string
		many int
	}{{"screens", len(f.Screens)}, {"devices", len(f.Devices)}, {"parts", len(f.Parts)}, {"map parts", len(f.Map.Parts)}} {
		if held.many == 0 {
			f.add("the config has no %s", held.name)
		}
	}
}

// plain is a name that is safe as a file, as an address and in the style.
var plain = regexp.MustCompile(`^[A-Za-z0-9][\w-]*$`)

// names looks for a name that can't be a file of its own, and for a screen that is told twice.
func (f *faults) names() {
	for _, screen := range f.Screens {
		f.name(screen.Name)
		if strings.EqualFold(screen.Name, "readme") {
			f.add("%s is the name of the first page; give the screen another", screen.Name)
		}
	}
	for _, device := range f.Devices {
		f.name(device.Name)
	}
	f.twice()
}

func (f *faults) name(name string) {
	if !plain.MatchString(name) {
		f.add("%s is no plain name; use letters, digits, - and _", name)
	}
}

// twice looks for a screen with a picture that is still on the list of the ones without.
func (f *faults) twice() {
	pictured := f.pictured()
	for _, screen := range f.Screens {
		if screen.Missing && slices.Contains(pictured, screen.Name) {
			f.add("%s is in both screens and missing", screen.Name)
		}
	}
}

// changes looks for a layout or a device that changes a screen nobody told of.
func (f *faults) changes() {
	for _, layout := range f.Layouts {
		f.changesOf(layout.Name, layout.Changes)
	}
	for _, device := range f.Devices {
		f.changesOf(device.Name, device.Changes)
	}
}

func (f *faults) changesOf(name string, changes []config.Screen) {
	for _, screen := range changes {
		if place(f.Screens, screen.Name) < 0 {
			f.add("%s changes %s, which does not exist", name, screen.Name)
		}
	}
}

// pictured are the names of the screens that have a picture.
func (f *faults) pictured() []string {
	var names []string
	for _, screen := range f.Screens {
		if !screen.Missing {
			names = append(names, screen.Name)
		}
	}
	return names
}

// ways looks for a way to nowhere, and for a screen that nothing leads to.
func (f *faults) ways() {
	names, ledTo := f.pictured(), map[string]bool{}
	for _, screen := range f.Screens {
		for _, way := range screen.Leads {
			ledTo[way.To] = true
		}
	}
	f.unknown(ledTo, names, "a screen leads to %s, which does not exist")
	f.untouched(names[min(1, len(names)):], ledTo, "nothing leads to %s")
}

// deadEnds looks for a screen that leads nowhere.
func (f *faults) deadEnds() {
	for _, screen := range f.Screens {
		if len(screen.Leads) == 0 && !screen.Missing {
			f.add("%s leads nowhere", screen.Name)
		}
	}
}

// parts looks for a screen that the first page shows and that is not there, and one that it leaves out.
func (f *faults) parts() {
	names, shown := f.pictured(), map[string]bool{}
	for _, part := range f.Parts {
		for _, name := range part.Names {
			shown[name] = true
		}
	}
	f.unknown(shown, names, "a part shows %s, which does not exist")
	f.untouched(names, shown, "%s is on no part of the first page")
}

// unknown adds a fault for each name that is no screen's.
func (f *faults) unknown(named map[string]bool, screens []string, says string) {
	for _, name := range sorted(named) {
		if !slices.Contains(screens, name) {
			f.add(says, name)
		}
	}
}

// untouched adds a fault for each screen that nothing names.
func (f *faults) untouched(screens []string, named map[string]bool, says string) {
	for _, name := range screens {
		if !named[name] {
			f.add(says, name)
		}
	}
}

// missing looks at each screen with no picture yet that is from another one.
func (f *faults) missing() {
	names := f.pictured()
	for _, screen := range f.Screens {
		if screen.From == "" {
			continue
		}
		if !slices.Contains(names, screen.From) {
			f.add("%s is from %s, which does not exist", screen.Name, screen.From)
		}
		if screen.Tap == "" {
			f.add("%s is from %s, but lacks tap", screen.Name, screen.From)
		}
	}
}

func (f *faults) devices() {
	for _, device := range f.Devices {
		if known := device.Frame == "" || slices.Contains(Frames, device.Frame); !known {
			f.add("%s has the frame %s, which is none of %s", device.Name, device.Frame, strings.Join(Frames, ", "))
		}
		if f.LayoutOf(device).Name != device.Layout {
			f.add("%s has the layout %s, which does not exist", device.Name, device.Layout)
		}
	}
}

// layouts looks for a screen a layout replaces, or puts in its place, that is not there.
func (f *faults) layouts() {
	names := f.pictured()
	for _, layout := range f.Layouts {
		for _, pair := range layout.Instead {
			f.replaced(names, layout.Name, pair)
		}
	}
	first := f.Devices[0]
	for _, pair := range f.LayoutOf(first).Instead {
		f.add("%s is the first device, whose screens the pages show, so %s can't put another in place of %s", first.Name, first.Layout, pair.To)
	}
}

func (f *faults) replaced(names []string, layout string, pair config.Way) {
	for _, name := range []string{pair.To, pair.Says} {
		if !slices.Contains(names, name) {
			f.add("%s puts %s for another, but it does not exist", layout, name)
		}
	}
}

func (f *faults) requirements() {
	numbers := map[string]bool{}
	for _, screens := range f.told() {
		for _, screen := range screens {
			numbers[screen.Requirement] = true
		}
	}
	delete(numbers, "")
	for _, number := range sorted(numbers) {
		if _, ok := FindRequirement(f.Paths.Requirements, number); !ok {
			f.add("no requirement is numbered %s", number)
		}
	}
}

// told is every screen as the config tells it, then as each device does.
func (f *faults) told() [][]config.Screen {
	all := [][]config.Screen{f.Screens}
	for _, device := range f.Devices {
		all = append(all, WithMissing(f.Config, device))
	}
	return all
}

// branches looks for a branch of the map that no way leads to straight from the first screen, on any device.
func (f *faults) branches() {
	straight := f.straight()
	for _, part := range f.Map.Parts {
		for _, name := range part.Names {
			switch {
			case place(f.Screens, name) < 0:
				f.add("the map part %s has %s, which does not exist", part.Title, name)
			case !straight[name]:
				f.add("the map part %s has %s, which the first screen does not lead to", part.Title, name)
			}
		}
	}
}

func (f *faults) straight() map[string]bool {
	straight := map[string]bool{}
	for _, device := range f.Devices {
		if first := Grow(WithMissing(f.Config, device)).First; first != nil {
			for _, name := range first.branches() {
				straight[name] = true
			}
		}
	}
	return straight
}

// onDevice looks at the ways and branches of one device's screens, and for a screen it can't reach.
func (f *faults) onDevice(device config.Device) {
	tree := Grow(OnDevice(f.Config, device))
	if tree.First == nil {
		f.add("%s has no screens", device.Name)
	}
	for _, node := range tree.Nodes {
		f.waysOn(device, tree, node)
		f.branchesOn(device, node)
		if !tree.Reached(node) {
			f.add("no branch reaches %s on %s", node.Name, device.Name)
		}
	}
}

func (f *faults) waysOn(device config.Device, tree Tree, node *Node) {
	for _, way := range node.Leads {
		if tree.Find(way.To) == nil && !f.toldOf(node.Name, way.To) {
			f.add("%s leads to %s on %s, which is not there", node.Name, way.To, device.Name)
		}
	}
}

// toldOf says whether a way to nowhere is in the screen itself, so it is named already.
func (f *faults) toldOf(name, to string) bool {
	if at := place(f.Screens, name); at >= 0 && place(f.Screens, to) < 0 {
		_, told := f.Screens[at].Leads.Find(to)
		return told
	}
	return false
}

func (f *faults) branchesOn(device config.Device, node *Node) {
	for _, name := range node.Branches {
		if _, ok := node.Leads.Find(name); !ok {
			f.add("%s branches to %s on %s, but does not lead there", node.Name, name, device.Name)
		}
	}
}

func sorted(names map[string]bool) []string {
	list := make([]string, 0, len(names))
	for name := range names {
		list = append(list, name)
	}
	sort.Strings(list)
	return list
}
