package requirements

import (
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

// spot is where a screen stands on the map: the one it hangs from, its column and its row.
type spot struct {
	up     string
	column float64
	row    int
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
	"more than a row holds": {
		[]config.Screen{screen("top", "a", "b", "c", "d", "e", "f"), screen("a", "g"), screen("b"), screen("c"), screen("d"), screen("e"), screen("f"), screen("g")},
		map[string]spot{"e": {"top", 4, 0}, "g": {"a", 0, 1}, "f": {"top", 0, 2}},
	},
}

// standsWhere fails the test for each screen that stands somewhere else.
func standsWhere(t *testing.T, screens []config.Screen, want map[string]spot) {
	t.Helper()
	tree := journey.Grow(screens)
	led, lone := tree.Group("")
	journey.Lay(led, lone)
	for name, want := range want {
		node := tree.Find(name)
		if got := (spot{node.Up.Name, node.Column, node.Row}); got != want {
			t.Errorf("%s stands at %+v, want %+v", name, got, want)
		}
	}
}

// nameCases are one text swapped in a file of the sample, and how a run names what is wrong then.
var nameCases = map[string]struct {
	file, old, broken string
	code              int
	want              string
}{
	"an arrow to a doc that is gone": {"docs/architecture/05-user-journey.md", "Req 0103", "Req 0190", 78, "names 0190, which no requirement doc has"},
	"an arrow to one removed":        {"docs/architecture/05-user-journey.md", "Req 0102", "Req 0101.5", 78, "names 0101.5, which no requirement doc has"},
	"a line that is no diagram":      {"docs/architecture/05-user-journey.md", "notes --> look", "notes ~> look", 78, `has "notes ~> look", which this can't read`},
	"a diagram with no requirement":  {"docs/architecture/05-user-journey.md", "Req 0", "See 0", 78, "names a requirement"},
	"a step nobody can see":          {"docs/requirements/0104-see-it-outside.md", "1. THEN the widget shows it", "", 78, "0104.1 has no THEN under its WHEN 1.1"},
	"a picture of nothing":           {"docs/requirements/0102-find-it-again.md", "1. Finds a word", "1. Removed: a word", 78, "0102.1-open on phone shows 0102.1, which no requirement doc has"},
	"a step that is gone":            {captured + "0103.1-paper.json", `"1.2"`, `"1.9"`, 78, "0103.1-paper on phone shows step 1.9, which 0103.1 does not have"},
	"a picture after nothing":        {captured + "0103.1-paper.json", "0103.1-open", "0103.1-shut", 78, "0103.1-paper on phone is after 0103.1-shut, which has no picture"},
	"a capture of another":           {captured + "0103.1-paper.json", `"paper"`, `"ink"`, 78, "tells of 0103.1-ink, not of 0103.1-paper"},
	"a capture outside its folder":   {captureList, "phone/0103.1-paper.png", "../0103.1-paper.png", 78, "has a picture of \"0103.1-paper\" with no plain name or place"},
	"captures that are no JSON":      {captureList, "[", "(", 78, "is not JSON"},
	"a size that is a path":          {store, `"folder": "computer"`, `"folder": "../computer"`, 78, `the size "../computer" has no plain folder name`},
	"two sizes of one name":          {store, `"folder": "computer"`, `"folder": "phone"`, 78, "two sizes have the folder phone"},
	"no size at all":                 {store, `"sizes"`, `"places"`, 78, "has no sizes"},
	"a color nobody has":             {store, `"clay"`, `"slate"`, 1, "is \"\", which is no color"},
	"a color that is no color":       {"tokens.css", "#b4532a", "red}*{display:none", 1, "which is no color"},
	"tokens that are not there":      {store, `"tokens.css"`, `"colors.css"`, 1, `no tokens stylesheet at "colors.css"`},
}

const (
	captured    = ".build/captures/phone/"
	captureList = ".build/captures/captures.json"
	store       = "fastlane/screenshots.json"
)
