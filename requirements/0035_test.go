package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	journeyDiagram = "docs/architecture/05-user-journey.md"
	builtPage      = ".build/journey/index.html"
)

// builds runs the build, and returns the map's page.
func builds(t *testing.T, app string) string {
	t.Helper()
	out, code := runJourney(t, app, nil, "build")
	sees(t, out, code, 0)
	return readsText(t, app, builtPage)
}

// between is what the page has from one text to the next one after it.
func between(t *testing.T, page, from, to string) string {
	t.Helper()
	_, after, found := strings.Cut(page, from)
	inside, _, ended := strings.Cut(after, to)
	if !found || !ended {
		t.Fatalf("the page has no %q before a %q", from, to)
	}
	return inside
}

// screenOf is the page of one screen.
func screenOf(t *testing.T, page, address string) string {
	t.Helper()
	return between(t, page, `id="`+address+`" aria-labelledby`, "</article>")
}

// waysOf is what one screen's page says of where to go next.
func waysOf(t *testing.T, page, address string) string {
	t.Helper()
	_, ways, _ := strings.Cut(screenOf(t, page, address), `<div class="screen__next">`)
	return ways
}

// lacks fails the test when body has any of the texts.
func lacks(t *testing.T, name, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(body, text) {
			t.Errorf("%s has %q", name, text)
		}
	}
}

func Test0035_1(t *testing.T) {
	t.Parallel()
	t.Run("0035.1.1 its docs", func(t *testing.T) {
		t.Parallel()
		page := builds(t, pebbles(t))
		holds(t, "the note", screenOf(t, page, "phone/0101.2-open"), "Opens a note</h2>", "Its words show.", "Requirement 0101.2")
		holds(t, "the list", screenOf(t, page, "phone/0101.1-open"), "The newest note is first.")
		holds(t, "the list's ways", waysOf(t, page, "phone/0101.1-open"), "Tap a note", "Tap the plus")
		holds(t, "the paper", screenOf(t, page, "phone/0103.1-paper"), "Three papers show beside a note to try them on.")
		holds(t, "the first part", between(t, page, `id="phone/parts/1"`, "<ul"), "Keep a note</h3>", "Every note is in one list, and saves as I type.")
		holds(t, "the third part", between(t, page, `id="phone/parts/3"`, "<ul"), "Make it mine</h3>")
		holds(t, "the bar", page, `href="#phone">Pebbles</a>`)
		lacks(t, "the page", page, "Removed")
	})
	t.Run("0035.1.2 a doc that changed", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, "docs/requirements/0101-keep-a-note.md", "Opens a note", "Reads a note", "I tap a note", "I hold a note")
		page := builds(t, app)
		holds(t, "the note", screenOf(t, page, "phone/0101.2-open"), "Reads a note</h2>")
		holds(t, "the list's ways", waysOf(t, page, "phone/0101.1-open"), "Hold a note")
	})
}

func Test0035_2(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	page := builds(t, app)
	holds(t, "the note's ways", waysOf(t, page, "phone/0101.2-open"), `href="#phone/0101.4-open"`, "Tap the arrow")
	lacks(t, "the list's ways", waysOf(t, page, "phone/0101.1-open"), "0101.4-open")
	holds(t, "the list's ways on the computer", waysOf(t, page, "computer/0101.1-open"), `href="#computer/0101.4-open"`, "Click the arrow")
	// Two moments of one WHEN differ only by what the test tapped.
	const paper = ".build/captures/phone/0103.1-paper.json"
	writesText(t, app, paper, `{"requirement": "0103.1", "moment": "paper", "step": "1.1", "after": "0103.1-open",
		"taps": [{"action": "tap", "label": "Gear"}, {"action": "tap", "label": "Looks"}, {"action": "tap", "label": "Paper sizes"}]}`)
	holds(t, "the settings' ways", waysOf(t, builds(t, app), "phone/0103.1-open"), "Tap Looks, then Paper sizes")
	changesText(t, app, paper, `{"action": "tap", "label": "Paper sizes"}`, `{"action": "scroll down"}, {"action": "tap"}`)
	holds(t, "the settings' ways", waysOf(t, builds(t, app), "phone/0103.1-open"), "Tap Looks, then scroll down")
}

func Test0035_3(t *testing.T) {
	t.Parallel()
	t.Run("0035.3.1 a picture with nothing beside it", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, ".build/captures/captures.json", `, "places": "phone/0101.2-open.json"`, "")
		holds(t, "the note", screenOf(t, builds(t, app), "phone/0101.2-open"), "Opens a note</h2>", "Its words show.")
	})
	const search = `href="#phone/0102.1-open"`
	t.Run("0035.3.1 an arrow", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		page := builds(t, app)
		holds(t, "the list's ways", waysOf(t, page, "phone/0101.1-open"), search, "Tap Search", `href="#phone/0102.2-open"`, `href="#phone/0103.1-open"`)
		lacks(t, "the list's ways", waysOf(t, page, "phone/0101.1-open"), "0103.1-paper", "0104.1")
		lacks(t, "the way back from a search", waysOf(t, page, "phone/0102.1-open"), "0101.1-open")
		changesText(t, app, journeyDiagram, "notes --> find\n", "")
		lacks(t, "the list's ways with no arrow", waysOf(t, builds(t, app), "phone/0101.1-open"), search)
	})
	t.Run("0035.3.1 arrows both ways", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, journeyDiagram, "notes --> look", "find <--> look")
		page := builds(t, app)
		holds(t, "the search's ways", waysOf(t, page, "phone/0102.1-open"), `href="#phone/0103.1-open"`)
		lacks(t, "the settings' ways", waysOf(t, page, "phone/0103.1-open"), "0102.1-open")
	})
	for name, test := range map[string]struct{ arrows string }{
		"0035.3.2 a node with no screen": {"notes -- saves --> sync[(6 Sync)]:::system\n    sync -.->|then| find"},
		"0035.3.2 a row of nodes":        {"notes --> sync[\"6 Sync (soon)\"] ==> find & look"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			changesText(t, app, journeyDiagram, "notes --> find", test.arrows)
			holds(t, "the list's ways", waysOf(t, builds(t, app), "phone/0101.1-open"), search)
		})
	}
}

func Test0035_4(t *testing.T) {
	t.Parallel()
	t.Run("0035.4.1 its devices", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, "fastlane/screenshots.json", `"sizes": [`, `"sizes": [
    { "folder": "ipad", "device": "iPad-Sample", "width": 2064, "height": 2752 },
    { "folder": "duo-closed", "device": "iPhone-Sample", "store": false },
    { "folder": "duo-later", "device": "iPhone-Sample", "store": false },
    { "folder": "duo-inner", "title": "Duo open", "device": "iPad-Sample", "window": "951x669", "width": 2853, "height": 2007,
      "capture": { "width": 2064, "height": 2752 }, "screen": { "width": 1902, "height": 1338 } },`)
		drawing := filepath.Join(t.TempDir(), "closed.svg")
		mustDo(t, os.WriteFile(drawing, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="900" height="1300"/>`), 0o644))
		folder := filepath.Join(app, "marketing", "journey", "duo-closed")
		mustDo(t, os.MkdirAll(folder, 0o755))
		mustDo(t, exec.Command("sips", "-s", "format", "jpeg", drawing, "--out", filepath.Join(folder, "0102.1-open.jpg")).Run())
		page := builds(t, app)
		for name, want := range map[string][]string{
			"ipad":       {"look--tablet", "iPad</h2>", "size-2064x2752"},
			"duo-closed": {"look--fold-closed", "Duo closed</h2>", "size-900x1300"},
			"duo-later":  {"look--phone", "Duo later</h2>"},
			"duo-inner":  {"look--fold-open", "Duo open</h2>", "size-1902x1338"},
			"phone":      {"look--phone", "Phone</h2>"},
			"computer":   {"look--window", "Computer</h2>"},
		} {
			before, after, _ := strings.Cut(page, `id="`+name+`" data-device`)
			holds(t, name, before[len(before)-80:]+after[:4000], want...)
		}
	})
	for name, test := range map[string]struct{ color, light, dark string }{
		"0035.4.2 a token":       {`{ "token": "clay" }`, "--ink: #b4532a", "--ink: #f0a27c"},
		"0035.4.2 a hex":         {`"#123456"`, "--ink: #123456", "--ink: #123456"},
		"0035.4.2 three numbers": {`[0.5, 0, 1]`, "--ink: color(srgb 0.5 0 1)", "--ink: color(srgb 0.5 0 1)"},
		"0035.4.2 a color set":   {`{ "colorset": "Brand.colorset" }`, "--ink: color(srgb 1 0.2 0)", "--ink: color(display-p3 0 0.5 1)"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			writesText(t, app, "Brand.colorset/Contents.json", brandColors)
			changesText(t, app, "fastlane/screenshots.json", `{ "token": "clay" }`, test.color)
			builds(t, app)
			style := readsText(t, app, ".build/journey/journey.css")
			_, ours, _ := strings.Cut(style, "this app's own devices")
			holds(t, "the style", ours[:400], test.light, test.dark)
		})
	}
}

// brandColors is a color set as Xcode writes one.
const brandColors = `{ "colors": [
  { "idiom": "universal", "color": { "color-space": "srgb", "components": { "red": "0xFF", "green": "51", "blue": "0.000", "alpha": "1" } } },
  { "idiom": "universal", "appearances": [{ "appearance": "luminosity", "value": "dark" }],
    "color": { "color-space": "display-p3", "components": { "red": "0", "green": "0.5", "blue": "255", "alpha": "1" } } }
] }`
