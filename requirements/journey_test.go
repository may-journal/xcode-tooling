package requirements

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
)

// screen is a screen that leads to others.
func screen(name string, to ...string) config.Screen {
	made := config.Screen{Name: name}
	for _, one := range to {
		made.Leads = append(made.Leads, config.Way{To: one, Says: "Tap " + one})
	}
	return made
}

// spot is where a screen stands on the map: the one it hangs from, its column and its depth.
type spot struct {
	up     string
	column float64
	depth  int
}

// treeCases are small journeys, each with where its screens stand. A parent is over the middle of its children.
var treeCases = map[string]struct {
	screens []config.Screen
	want    map[string]spot
}{
	"one screen": {
		[]config.Screen{screen("top", "a"), screen("a", "top")},
		map[string]spot{"a": {"top", 0, 0}},
	},
	"two beside each other": {
		[]config.Screen{screen("top", "a", "b"), screen("a"), screen("b", "a")},
		map[string]spot{"a": {"top", 0, 0}, "b": {"top", 1, 0}},
	},
	"a parent over three": {
		[]config.Screen{screen("top", "a"), screen("a", "b", "c", "d"), screen("b"), screen("c"), screen("d")},
		map[string]spot{"a": {"top", 1, 0}, "b": {"a", 0, 1}, "c": {"a", 1, 1}, "d": {"a", 2, 1}},
	},
	"children that push the next one away": {
		[]config.Screen{screen("top", "a", "b"), screen("a", "c", "d"), screen("b", "e"), screen("c"), screen("d"), screen("e")},
		map[string]spot{"a": {"top", 0.5, 0}, "b": {"top", 2, 0}, "d": {"a", 1, 1}, "e": {"b", 2, 1}},
	},
}

// standsWhere fails the test for each screen that stands somewhere else.
func standsWhere(t *testing.T, screens []config.Screen, want map[string]spot) {
	t.Helper()
	tree := journey.Grow(screens)
	journey.Lay(tree.First.Children)
	for name, want := range want {
		node := tree.Find(name)
		if got := (spot{node.Up.Name, node.Column, node.Depth}); got != want {
			t.Errorf("%s stands at %+v, want %+v", name, got, want)
		}
	}
}

// faultCases are configs with one thing wrong in how each is written, and how a run names it.
var faultCases = map[string]struct{ body, want string }{
	"a key that is not there": {`{}`, "the config lacks app"},
	"text that is empty":      {`{"app": " "}`, "the config has a app that is not text"},
	"a width under 1":         {`{"devices": {"phone": {"width": 0}}}`, "phone has a width that is not a whole number over 0"},
	"a crop with one side":    {`{"devices": {"phone": {"crop": [5]}}}`, "phone has a crop that is not a width and a height"},
	"a screen that is a list": {`{"screens": {"list": []}}`, "list is not an object"},
	"a way with no words":     {`{"screens": {"list": {"leads": {"note": null}}}}`, "list has a leads that is not an object of text"},
	"a part with no list":     {`{"parts": [{"screens": "list"}]}`, "part 1 has a screens that is not a list of text"},
	"a change that is no text": {
		`{"layouts": {"wide": {"screens": {"list": {"says": 1}}}}}`, "list on wide has a says that is not text",
	},
	"ink with no dark color": {`{"map": {"ink": {"light": "gray"}}}`, "ink lacks dark"},
}

// namesFault fails the test unless reading the config names the fault.
func namesFault(t *testing.T, body, want string) {
	t.Helper()
	app := appCheckout(t, map[string]string{"journey.json": body})
	_, faults, err := config.Load(filepath.Join(app, "journey.json"))
	mustDo(t, err)
	if !slices.Contains(faults, want) {
		t.Errorf("faults are %q, want %q among them", faults, want)
	}
}

// nameCases are swaps in the sample's config that give a name nothing answers to, and how a run names each.
var nameCases = map[string]struct {
	swaps []string
	want  string
}{
	"a screen with a picture that is missing too": {
		[]string{`"missing": {`, `"missing": { "paper": { "title": "Paper", "says": "Three.", "requirement": "0101.7" },`},
		"paper is in both screens and missing",
	},
	"a layout that changes no screen": {
		[]string{"\"screens\": {\n        \"list\": {\n          \"says\"", "\"screens\": {\n        \"find\": {\n          \"says\""},
		"wide changes find, which does not exist",
	},
	"a key nothing reads":             {[]string{`"layout": "wide"`, `"layouts": "wide"`}, "computer has layouts, which nothing reads"},
	"a label nothing reads":           {[]string{`"devices": {`, `"labels": { "bak": "Back" }, "devices": {`}, "labels has bak, which nothing reads"},
	"a screen that is a path":         {[]string{`"paper"`, `"settings/paper"`}, "settings/paper is no plain name"},
	"a screen that is the first page": {[]string{`"paper"`, `"readme"`}, "readme is the name of the first page"},
	"a device that is a path":         {[]string{`"computer": {`, `"../computer": {`}, "../computer is no plain name"},
	"pages outside the app":           {[]string{`"docs/journey"`, `"/tmp/pages"`}, "paths has a pages that is outside the app"},
	"a first device that lacks a screen": {
		[]string{`"frame": "phone", "width": 804`, `"frame": "phone", "layout": "small", "width": 804`,
			`"layouts": {`, `"layouts": { "small": { "title": "Small", "says": "No search.", "instead": { "search": "list" } },`},
		"phone is the first device, whose screens the pages show, so small can't put another in place of search",
	},
}

// branchCases are the branches of a screen on a device whose layout puts write in place of note.
var branchCases = map[string][]string{
	"a branch to the screen itself": {"note"},
	"a list with nothing in it":     {},
}

// drawsNoBranch fails the test when a screen that lists no branch it can use still has one on the map.
func drawsNoBranch(t *testing.T, branches []string) {
	t.Helper()
	leads := config.Ways{{To: "note", Says: "Tap Done"}, {To: "list", Says: "Go back"}, {To: "paper", Says: "Tap Paper"}}
	list, write := screen("list", "write"), config.Screen{Name: "write", Leads: leads, Branches: branches}
	c := &config.Config{
		Screens: []config.Screen{list, write, screen("note"), screen("paper")},
		Layouts: []config.Layout{{Name: "wide", Instead: config.Ways{{To: "note", Says: "write"}}}},
	}
	tree := journey.Grow(journey.OnDevice(c, config.Device{Name: "computer", Layout: "wide"}))
	if children := tree.Find("write").Children; len(children) > 0 {
		t.Errorf("the map draws %s under write, which lists no branch to it", children[0].Name)
	}
}
