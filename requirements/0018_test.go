package requirements

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pebblesConfig is the journey of Pebbles, a made-up notes app with a phone and a computer.
// The computer shows a note beside the list, so it has no screen for one.
const pebblesConfig = `{
  "app": "Pebbles",
  "title": "Journey",
  "says": "Pebbles, one screen at a time.",
  "paths": {"pages": "docs/journey", "requirements": "docs/requirements", "site": "out/map"},
  "devices": {
    "phone": {"title": "Phone", "frame": "phone", "width": 200},
    "computer": {"title": "Computer", "frame": "window", "width": 320, "layout": "wide", "words": {"Tap": "Click", "tap": "click"}}
  },
  "layouts": {"wide": {"title": "On a wide screen", "says": "The list and a note share the window.", "instead": {"note": "list"}}},
  "parts": [{"title": "Keep a note", "says": "Every note is in one list.", "screens": ["list", "note", "settings"]}],
  "map": {
    "headline": "The Pebbles journey.",
    "says": "Every screen, and what to tap for the next.",
    "ink": {"light": "#7a3fb0", "dark": "#c79bf0"},
    "parts": [
      {"title": "Write.", "says": "A note opens from the list.", "branches": ["note"]},
      {"title": "Change.", "says": "Settings are one tap away.", "branches": ["settings"]}
    ],
    "outside": {"title": "Outside.", "says": "The widget starts elsewhere."}
  },
  "screens": {
    "list": {"title": "My notes", "says": "The newest note is first.", "requirement": "0101.1", "frame": 1, "leads": {"note": "Tap a note", "settings": "Tap the gear"}},
    "note": {"title": "A note", "says": "It saves as I type.", "requirement": "0101.2", "frame": 2, "leads": {"list": "Go back"}},
    "settings": {"title": "Settings", "says": "What I can change.", "requirement": "0101.3", "frame": 3, "leads": {"list": "Tap Done"}}
  },
  "missing": {
    "welcome": {"title": "Welcome", "says": "A new guest sees it once.", "requirement": "0101.4", "from": "list", "tap": "Tap Show Me Around"},
    "widget": {"title": "The widget", "says": "My newest note is on the Home Screen.", "requirement": "0101.5"}
  }
}`

// pebblesRequirements is the doc the sample's screens link to.
const pebblesRequirements = `# 0101 Keep notes

1. Lists my notes
2. Opens a note
3. Changes a setting
4. Welcomes me once
5. Shows my newest note
`

// drawsScreen is a JPG of this size, as a capture of a screen would be.
func drawsScreen(t *testing.T, width, height int) string {
	t.Helper()
	screen := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			screen.Set(x, y, color.RGBA{uint8(x), uint8(y), 180, 255})
		}
	}
	var out bytes.Buffer
	mustDo(t, jpeg.Encode(&out, screen, nil))
	return out.String()
}

// pebbles is a checkout of the sample app with a picture of each screen on each device.
func pebbles(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("sips"); err != nil {
		t.Skip("sips saves the pictures, which only a Mac has")
	}
	phone, computer := drawsScreen(t, 200, 430), drawsScreen(t, 320, 200)
	return appCheckout(t, map[string]string{
		"marketing/journey/journey.json":          pebblesConfig,
		"marketing/journey/list.jpg":              phone,
		"marketing/journey/note.jpg":              phone,
		"marketing/journey/settings.jpg":          phone,
		"marketing/journey/computer/list.jpg":     computer,
		"marketing/journey/computer/settings.jpg": computer,
		"docs/requirements/0101-keep-notes.md":    pebblesRequirements,
	})
}

// readsText is the text of a file in the app.
func readsText(t *testing.T, app string, path ...string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(append([]string{app}, path...)...))
	mustDo(t, err)
	return string(body)
}

// holds fails the test unless body has every want.
func holds(t *testing.T, name, body string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("%s has no %q", name, w)
		}
	}
}

func Test0018_1(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	out, code := runScript(t, app, "journey.sh")
	sees(t, out, code, 0, "3 pages")
	list := readsText(t, app, "docs", "journey", "list.md")
	holds(t, "the list's page", list, "Tap a note", `href="note.md"`, "Tap the gear", `href="settings.md"`)
	holds(t, "the list's page", list, "[0101.1 Lists my notes](../requirements/0101-keep-notes.md)")
	holds(t, "the list's page", list, `src="../../marketing/journey/computer/list.jpg"`)
	holds(t, "the first page", readsText(t, app, "docs", "journey", "README.md"), "Keep a note", "0101.4 Welcomes me once")
}

// asksNearby fails the test when page asks for anything by more than a relative address.
func asksNearby(t *testing.T, page string) {
	t.Helper()
	for _, address := range regexp.MustCompile(`(?:src|href)="([^"]*)"`).FindAllStringSubmatch(page, -1) {
		if strings.HasPrefix(address[1], "/") || strings.Contains(address[1], "://") {
			t.Errorf("the page asks for %q, want a relative address", address[1])
		}
	}
}

func Test0018_2(t *testing.T) {
	t.Parallel()
	t.Run("0018.2.1 a folder", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runScript(t, app, "journey.sh")
		sees(t, out, code, 0, "5 screens on 2 devices")
		data := readsText(t, app, "out", "map", "data.js")
		holds(t, "the map", data, "Tap a note", "Click the gear", "Every screen, and what to click for the next.")
		page := readsText(t, app, "out", "map", "index.html")
		holds(t, "the page", page, "<title>The Pebbles journey</title>")
		holds(t, "the style", readsText(t, app, "out", "map", "journey.css"), "#7a3fb0", "#c79bf0")
		asksNearby(t, page)
		for _, picture := range []string{"phone/large/note.jpg", "phone/small/note.jpg", "computer/large/list.jpg"} {
			if _, err := os.Stat(filepath.Join(app, "out", "map", "img", picture)); err != nil {
				t.Errorf("the map has no %s: %v", picture, err)
			}
		}
	})
	t.Run("0018.2.2 one file", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runScript(t, app, "journey.sh", "JOURNEY_PAGE=out/journey.html")
		sees(t, out, code, 0)
		page := readsText(t, app, "out", "journey.html")
		holds(t, "the one file", page, "data:image/jpeg;base64,", "Tap a note", "#7a3fb0")
		for _, asked := range []string{`src="data.js"`, `src="journey.js"`, `href="journey.css"`} {
			if strings.Contains(page, asked) {
				t.Errorf("the one file still asks for %s", asked)
			}
		}
	})
}

// changesConfig swaps each old text in the sample's config for the new one after it.
func changesConfig(t *testing.T, app string, swaps ...string) {
	t.Helper()
	path := filepath.Join(app, "marketing", "journey", "journey.json")
	mustDo(t, os.WriteFile(path, []byte(strings.NewReplacer(swaps...).Replace(pebblesConfig)), 0o644))
}

func Test0018_3(t *testing.T) {
	t.Parallel()
	t.Run("0018.3.1 a way to nowhere", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runScript(t, app, "journey.sh")
		sees(t, out, code, 0)
		before := readsText(t, app, "docs", "journey", "note.md")
		changesConfig(t, app, `"list": "Go back"`, `"attic": "Go back"`)
		out, code = runScript(t, app, "journey.sh")
		sees(t, out, code, 78, "a screen leads to attic, which does not exist")
		if after := readsText(t, app, "docs", "journey", "note.md"); after != before {
			t.Errorf("a refused run changed the note's page:\n%s", after)
		}
	})
	t.Run("0018.3.2 every fault", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesConfig(t, app,
			`"app": "Pebbles",`, ``,
			`"headline": "The Pebbles journey.",`, ``,
			`"frame": "window", "width": 320`, `"frame": "watch", "width": "wide"`,
			`"requirement": "0101.2"`, `"requirement": "0101.9"`,
			`"branches": ["settings"]`, `"branches": ["cellar"]`,
			`"list": "Tap Done"`, `"attic": "Tap Done"`,
			`, "tap": "Tap Show Me Around"`, ``)
		out, code := runScript(t, app, "journey.sh")
		sees(t, out, code, 78,
			"the config lacks app", "map lacks headline", "the frame watch, which is none of phone",
			"computer has a width that is not a whole number", "no requirement is numbered 0101.9",
			"the map part Change. has cellar, which does not exist", "a screen leads to attic, which does not exist",
			"welcome is from list, but lacks tap")
		if strings.Contains(out, "Traceback") {
			t.Errorf("a fault crashed the run:\n%s", out)
		}
	})
}

func Test0018_4(t *testing.T) {
	t.Parallel()
	t.Run("0018.4.1 its pictures", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		own := filepath.Join(app, "site", "img", "blog", "2026", "beach.jpg")
		mustDo(t, os.MkdirAll(filepath.Dir(own), 0o755))
		mustDo(t, os.WriteFile(own, []byte("a picture"), 0o644))
		// The second build is the one that clears away pictures the first one saved.
		for range 2 {
			out, code := runScript(t, app, "journey.sh", "JOURNEY_SITE=site")
			sees(t, out, code, 0)
		}
		if _, err := os.Stat(own); err != nil {
			t.Errorf("the site lost its own picture: %v", err)
		}
	})
	t.Run("0018.4.2 its files where ours would go", func(t *testing.T) {
		t.Parallel()
		for name, own := range map[string]string{
			"a home page":         "index.html",
			"a picture like ours": "img/phone/large/list.jpg",
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				app := pebbles(t)
				path := filepath.Join(app, "site", own)
				mustDo(t, os.MkdirAll(filepath.Dir(path), 0o755))
				mustDo(t, os.WriteFile(path, []byte("made by hand"), 0o644))
				out, code := runScript(t, app, "journey.sh", "JOURNEY_SITE=site")
				sees(t, out, code, 1, "site already has its own", own)
				holds(t, own, readsText(t, app, "site", own), "made by hand")
			})
		}
	})
}

func Test0018_5(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("the check opens the map with Node, which this machine lacks")
	}
	t.Run("0018.5.1 every screen", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		found, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), "Library", "Caches", "ms-playwright", "chromium-*"))
		if len(found) == 0 {
			t.Skip("the check needs Playwright's Chromium, which this machine lacks")
		}
		out, code := runScript(t, app, "journey-check.sh")
		sees(t, out, code, 0, "1440x900: 9 screens", "1024x768: 9 screens", "768x1024: 9 screens", "390x844: 9 screens", "0 faults")
	})
	t.Run("0018.5.2 no browser", func(t *testing.T) {
		t.Parallel()
		out, code := runScript(t, pebbles(t), "journey-check.sh", "HOME="+t.TempDir())
		sees(t, out, code, 69, "playwright install chromium")
	})
}
