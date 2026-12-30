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
