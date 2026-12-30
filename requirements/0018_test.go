package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// readsText is the text of a file in the app.
func readsText(t *testing.T, app, path string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(app, filepath.FromSlash(path)))
	mustDo(t, err)
	return string(body)
}

// writesText puts a file in the app, by hand as its owner would.
func writesText(t *testing.T, app, path, body string) {
	t.Helper()
	place := filepath.Join(app, filepath.FromSlash(path))
	mustDo(t, os.MkdirAll(filepath.Dir(place), 0o755))
	mustDo(t, os.WriteFile(place, []byte(body), 0o644))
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

// changesConfig swaps each old text in the app's config for the new one after it, and fails when one is not there.
func changesConfig(t *testing.T, app string, swaps ...string) {
	t.Helper()
	const path = "marketing/journey/journey.json"
	body := readsText(t, app, path)
	for at := 0; at < len(swaps); at += 2 {
		holds(t, "the sample's config", body, swaps[at])
	}
	writesText(t, app, path, strings.NewReplacer(swaps...).Replace(body))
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

// holdsEveryStyle fails the test when a component's style file is not in the style of the map.
func holdsEveryStyle(t *testing.T, style string) {
	t.Helper()
	files, err := filepath.Glob("../internal/site/page/styles/*.css")
	mustDo(t, err)
	for _, file := range files {
		body, err := os.ReadFile(file)
		mustDo(t, err)
		holds(t, "the style", style, string(body))
	}
}

func Test0018_1(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	out, code := runScript(t, app, "journey.sh")
	sees(t, out, code, 0, "8 pages")
	list := readsText(t, app, "docs/journey/list.md")
	holds(t, "the list's page", list, "Tap a note", `href="note.md"`, "Tap the gear", `href="settings.md"`)
	holds(t, "the list's page", list, "[0101.1 Lists my notes](../requirements/0101-keep-notes.md)")
	holds(t, "the list's page", list, `src="../../marketing/journey/computer/list.jpg"`)
	holds(t, "the first page", readsText(t, app, "docs/journey/README.md"), "Keep a note", "0101.8 Greets me before my first note")
}

func Test0018_2(t *testing.T) {
	t.Parallel()
	t.Run("0018.2.1 a folder", func(t *testing.T) {
		t.Parallel()
		for name, test := range treeCases {
			t.Run(name, func(t *testing.T) { standsWhere(t, test.screens, test.want) })
		}
		app := pebbles(t)
		out, code := runScript(t, app, "journey.sh")
		sees(t, out, code, 0, "14 screens on 2 devices")
		page := readsText(t, app, "out/map/index.html")
		holds(t, "the page", page, "<title>The Pebbles journey</title>")
		holds(t, "the page with no script run", page, "<h1", `id="phone/note"`, `href="#phone/note"`, "Tap a note", "Click the gear", "what to click for the next.")
		holds(t, "the style", readsText(t, app, "out/map/journey.css"), "#b4532a", "#f0a27c")
		holdsEveryStyle(t, readsText(t, app, "out/map/journey.css"))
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
		page := readsText(t, app, "out/journey.html")
		holds(t, "the one file", page, "data:image/jpeg;base64,", "Tap a note", "#b4532a")
		for _, asked := range []string{`src="journey.js"`, `href="journey.css"`} {
			if strings.Contains(page, asked) {
				t.Errorf("the one file still asks for %s", asked)
			}
		}
	})
}

func Test0018_3(t *testing.T) {
	t.Parallel()
	t.Run("0018.3.1 a way to nowhere", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runScript(t, app, "journey.sh")
		sees(t, out, code, 0)
		before := readsText(t, app, "docs/journey/folders.md")
		changesConfig(t, app, `"list": "Tap a folder"`, `"attic": "Tap a folder"`)
		out, code = runScript(t, app, "journey.sh")
		sees(t, out, code, 78, "a screen leads to attic, which does not exist")
		if after := readsText(t, app, "docs/journey/folders.md"); after != before {
			t.Errorf("a refused run changed a page:\n%s", after)
		}
	})
	t.Run("0018.3.2 every fault", func(t *testing.T) {
		t.Parallel()
		for name, test := range faultCases {
			t.Run(name, func(t *testing.T) { namesFault(t, test.body, test.want) })
		}
		app := pebbles(t)
		changesConfig(t, app,
			`"app": "Pebbles",`, ``,
			`"headline": "The Pebbles journey.",`, ``,
			`"frame": "window"`, `"frame": "watch"`,
			`"width": 1280`, `"width": "wide"`,
			`"requirement": "0101.2"`, `"requirement": "0101.99"`,
			`"branches": ["settings"]`, `"branches": ["cellar", "paper"]`,
			`"list": "Tap a folder"`, `"attic": "Tap a folder"`,
			`"share": "Tap the arrow" }`, `"loft": "Tap up" }`,
			`"says": "Three papers, and a note to try them on."`, `"says": ""`,
			"\"from\": \"settings\",\n      \"tap\": \"Tap Show Me Around\"", `"from": "settings"`)
		out, code := runScript(t, app, "journey.sh")
		sees(t, out, code, 78,
			"the config lacks app", "map lacks headline", "the frame watch, which is none of phone",
			"computer has a width that is not a whole number over 0", "no requirement is numbered 0101.99",
			"has cellar, which does not exist", "has paper, which the first screen does not lead to",
			"a screen leads to attic, which does not exist", "list leads to loft on computer, which is not there",
			"paper has a says that is not text", "welcome is from settings, but lacks tap")
	})
}

func Test0018_4(t *testing.T) {
	t.Parallel()
	t.Run("0018.4.1 its pictures", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		writesText(t, app, "site/img/blog/2026/beach.jpg", "a picture")
		// The second build is the one that clears away pictures the first one saved.
		for range 2 {
			out, code := runScript(t, app, "journey.sh", "JOURNEY_SITE=site")
			sees(t, out, code, 0)
		}
		holds(t, "the site's own picture", readsText(t, app, "site/img/blog/2026/beach.jpg"), "a picture")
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
				writesText(t, app, "site/"+own, "made by hand")
				out, code := runScript(t, app, "journey.sh", "JOURNEY_SITE=site")
				sees(t, out, code, 1, "site already has its own", own)
				holds(t, own, readsText(t, app, "site/"+own), "made by hand")
			})
		}
	})
}

func Test0018_6(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	drawn := readsText(t, app, "marketing/journey/paper.jpg")
	// The start of a picture tells its size, so the build only finds out when it reads the rest.
	writesText(t, app, "marketing/journey/paper.jpg", drawn[:700])
	if out, code := runScript(t, app, "journey.sh"); code == 0 {
		t.Fatalf("a broken picture built a map:\n%s", out)
	}
	writesText(t, app, "marketing/journey/paper.jpg", drawn)
	out, code := runScript(t, app, "journey.sh")
	sees(t, out, code, 0, "14 screens on 2 devices")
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
		sees(t, out, code, 0, "1440x900: 18 screens", "1024x768: 18 screens", "768x1024: 18 screens", "390x844: 18 screens", "320x640: 18 screens", "0 faults")
	})
	t.Run("0018.5.2 no browser", func(t *testing.T) {
		t.Parallel()
		kept, code := runTool(t, ".", nil, "go", "env", "GOCACHE")
		sees(t, kept, code, 0)
		out, code := runScript(t, pebbles(t), "journey-check.sh", "HOME="+t.TempDir(), "GOCACHE="+strings.TrimSpace(kept))
		sees(t, out, code, 69, "playwright install chromium")
	})
	t.Run("0018.5.3 an old Node", func(t *testing.T) {
		t.Parallel()
		old := t.TempDir()
		mustDo(t, os.WriteFile(filepath.Join(old, "node"), []byte("#!/bin/sh\nexit 1\n"), 0o755))
		out, code := runScript(t, pebbles(t), "journey-check.sh", "PATH="+old+":"+os.Getenv("PATH"))
		sees(t, out, code, 69, "needs Node 22.18 or later")
	})
}
