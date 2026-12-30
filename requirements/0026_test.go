package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// builtMap is the sample's map as a folder of files.
func builtMap(t *testing.T) string {
	t.Helper()
	needsBrowser(t)
	app := pebbles(t)
	out, code := runJourney(t, app, nil, "build")
	sees(t, out, code, 0)
	return filepath.Join(app, "out", "map")
}

// opensMap checks a map that is already in a folder, which the command itself never does.
func opensMap(t *testing.T, folder, size string) (string, int) {
	t.Helper()
	return runTool(t, ".", nil, "node", "../internal/site/check/main.ts", "--sizes", size, "--limit", "600000", folder)
}

// harm is one thing taken out of the page, and what the check has to say about it.
type harm struct{ size, file, old, broken, want string }

// catches fails the test unless the check passes the map as it is built, and names the harm once it is done.
func catches(t *testing.T, one harm) {
	t.Helper()
	t.Parallel()
	site := builtMap(t)
	out, code := opensMap(t, site, one.size)
	sees(t, out, code, 0, "0 faults")
	body := readsText(t, site, one.file)
	holds(t, one.file, body, one.old)
	writesText(t, site, one.file, strings.ReplaceAll(body, one.old, one.broken))
	out, code = opensMap(t, site, one.size)
	sees(t, out, code, 1, one.want)
}

const mapStyle, mapScript, mapPage = "journey.css", "journey.js", "index.html"

func Test0026_1(t *testing.T) {
	t.Parallel()
	t.Run("0026.1.1 a way back under the bar", func(t *testing.T) {
		catches(t, harm{"390x844", mapStyle, "scroll-padding-block-start: var(--bar);", "", "has 0 ways back"})
	})
	t.Run("0026.1.1 the map under a screen", func(t *testing.T) {
		catches(t, harm{"1440x900", mapStyle, ".map {\n    visibility: hidden;", ".map {", "is covered"})
	})
	t.Run("0026.1.2 one page", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runJourney(t, app, nil, "build", "-page", "out/one/index.html")
		sees(t, out, code, 0)
		page := readsText(t, app, "out/one/index.html")
		if many := strings.Count(page, "data:image/jpeg"); many != 14 {
			t.Errorf("the page holds %d pictures, want each of the 14 once", many)
		}
		if strings.Contains(page, "<img") {
			t.Error("the page has an image with no picture of its own")
		}
		needsBrowser(t)
		out, code = opensMap(t, filepath.Join(app, "out", "one"), "1440x900")
		sees(t, out, code, 0, "54 pictures, 0 faults")
	})
}

func Test0026_2(t *testing.T) {
	t.Parallel()
	t.Run("0026.2.1 a skip link to another device", func(t *testing.T) {
		catches(t, harm{"1440x900", mapPage, `href="#computer/parts/0"`, `href="#map"`, "the skip link left the map of computer"})
	})
	t.Run("0026.2.2 a stop under the bar", func(t *testing.T) {
		catches(t, harm{"390x844", mapStyle, "scroll-padding-block-start: var(--under-bar);", "", "is partly under the bar"})
	})
	t.Run("0026.2.3 the address of a part", func(t *testing.T) {
		catches(t, harm{"1440x900", mapScript, "screen === 'parts'", "screen === 'nothing'", "the title of the part is at"})
	})
}

func Test0026_4(t *testing.T) {
	t.Parallel()
	t.Run("a page wider than its window", func(t *testing.T) {
		catches(t, harm{"320x640", mapStyle, "repeat(auto-fill, minmax(min(100%, var(--narrow-way)), 1fr))", "1fr 1fr", "scrolls sideways"})
	})
	t.Run("words past the edge", func(t *testing.T) {
		catches(t, harm{"320x640", mapStyle, "min(var(--narrow-map), 29vw)", "70vw", "runs out of its place"})
	})
}

func Test0026_5(t *testing.T) {
	catches(t, harm{"1440x900", mapStyle, "@media screen", "@media all", "is not on paper"})
}

func Test0026_3(t *testing.T) {
	t.Parallel()
	needsBrowser(t)
	app := pebbles(t)
	mustDo(t, os.WriteFile(filepath.Join(app, "marketing", "journey", "journey.json"), []byte(flatJourney), 0o644))
	out, code := runJourney(t, app, nil, "check", "-sizes", "1440x900")
	sees(t, out, code, 0, "3 screens, ", "0 faults")
}

// flatJourney is an app whose first screen leads straight to every other one.
const flatJourney = `{
  "app": "Pebbles", "title": "Journey", "says": "One screen at a time.", "paths": {},
  "devices": { "phone": { "title": "Phone", "frame": "phone", "width": 804 } },
  "parts": [{ "title": "Notes", "says": "All of them.", "screens": ["list", "note", "write"] }],
  "map": {
    "headline": "The Pebbles journey.", "says": "Every screen.",
    "parts": [{ "title": "Write it down.", "says": "A note opens from the list.", "branches": ["note", "write"] }]
  },
  "screens": {
    "list": { "title": "My notes", "says": "The newest first.", "requirement": "0101.1", "leads": { "note": "Tap a note", "write": "Tap the plus" } },
    "note": { "title": "A note", "says": "Words.", "requirement": "0101.2", "leads": { "list": "Go back" } },
    "write": { "title": "A new note", "says": "A pebble.", "requirement": "0101.3", "leads": { "list": "Go back" } }
  }
}`
