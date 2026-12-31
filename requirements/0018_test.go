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

// changesText swaps each old text in a file of the app for the new one after it. It fails when one is not there.
func changesText(t *testing.T, app, path string, swaps ...string) {
	t.Helper()
	body := readsText(t, app, path)
	for at := 0; at < len(swaps); at += 2 {
		holds(t, path, body, swaps[at])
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

func Test0018_2(t *testing.T) {
	t.Parallel()
	t.Run("0018.2.1 a folder", func(t *testing.T) {
		t.Parallel()
		for name, test := range treeCases {
			t.Run(name, func(t *testing.T) { standsWhere(t, test.screens, test.want) })
		}
		app := pebbles(t)
		out, code := runJourney(t, app, nil, "build", "-site", "out/map")
		sees(t, out, code, 0, "14 screens on 2 devices in out/map", "the map is out/map/index.html")
		page := readsText(t, app, "out/map/index.html")
		holds(t, "the page", page, "<title>The Pebbles journey</title>")
		holds(t, "the page with no script run", page, "<h1", `id="phone/0101.2-open"`, `href="#phone/0101.2-open"`, "Tap a note", "Click the gear", "what to click to get from one to the next.")
		holds(t, "the style", readsText(t, app, "out/map/journey.css"), "#b4532a", "#f0a27c")
		holdsEveryStyle(t, readsText(t, app, "out/map/journey.css"))
		asksNearby(t, page)
		for _, picture := range []string{"phone/large/0101.2-open.jpg", "phone/small/0101.2-open.jpg", "computer/large/0101.1-open.jpg"} {
			if _, err := os.Stat(filepath.Join(app, "out", "map", "img", picture)); err != nil {
				t.Errorf("the map has no %s: %v", picture, err)
			}
		}
	})
	t.Run("0018.2.2 one file", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runJourney(t, app, nil, "build", "-page", "out/journey.html")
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
	app := pebbles(t)
	out, code := runJourney(t, app, nil, "build")
	sees(t, out, code, 0)
	before := readsText(t, app, ".build/journey/index.html")
	picture := readsText(t, app, "marketing/journey/phone/0101.1-open.jpg")
	for _, name := range []string{"0101.4-open", "0102.1-open"} {
		mustDo(t, os.Remove(filepath.Join(app, ".build", "captures", "phone", name+".png")))
	}
	changesText(t, app, "docs/architecture/05-user-journey.md", "Req 0104", "Req 0199")
	changesText(t, app, "docs/requirements/0103-make-it-mine.md", "WHEN I tap Show Me Around", "Show Me Around")
	out, code = runJourney(t, app, nil, "build")
	sees(t, out, code, 78,
		"no capture at .build/captures/phone/0101.4-open.png", "no capture at .build/captures/phone/0102.1-open.png",
		"the journey diagram names 0199, which no requirement doc has", "0103.2 has no WHEN")
	if readsText(t, app, ".build/journey/index.html") != before || readsText(t, app, "marketing/journey/phone/0101.1-open.jpg") != picture {
		t.Error("a refused run changed the map or a picture")
	}
}

func Test0018_4(t *testing.T) {
	t.Parallel()
	t.Run("0018.4.1 its pictures", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		writesText(t, app, "site/img/blog/2026/beach.jpg", "a picture")
		// The second build is the one that clears away pictures the first one saved.
		for range 2 {
			out, code := runJourney(t, app, nil, "build", "-site", "site")
			sees(t, out, code, 0)
		}
		holds(t, "the site's own picture", readsText(t, app, "site/img/blog/2026/beach.jpg"), "a picture")
	})
	t.Run("0018.4.2 its files where ours would go", func(t *testing.T) {
		t.Parallel()
		for name, own := range map[string]string{
			"a home page":         "index.html",
			"a picture like ours": "img/phone/large/0101.1-open.jpg",
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				app := pebbles(t)
				writesText(t, app, "site/"+own, "made by hand")
				out, code := runJourney(t, app, nil, "build", "-site", "site")
				sees(t, out, code, 1, "site already has its own", own)
				holds(t, own, readsText(t, app, "site/"+own), "made by hand")
			})
		}
	})
}

func Test0018_6(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	const paper = ".build/captures/phone/0103.1-paper.png"
	drawn := readsText(t, app, paper)
	// The start of a picture tells its size, so the build only finds out when it reads the rest.
	writesText(t, app, paper, drawn[:700])
	if out, code := runJourney(t, app, nil, "build"); code == 0 {
		t.Fatalf("a broken picture built a map:\n%s", out)
	}
	writesText(t, app, paper, drawn)
	out, code := runJourney(t, app, nil, "build")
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
		out, code := runJourney(t, app, nil, "check")
		sees(t, out, code, 0, "1440x900: 14 screens", "1024x768: 14 screens", "768x1024: 14 screens", "390x844: 14 screens", "320x640: 14 screens", "0 faults")
	})
	t.Run("0018.5.2 no browser", func(t *testing.T) {
		t.Parallel()
		out, code := runJourney(t, pebbles(t), []string{"HOME=" + t.TempDir()}, "check")
		sees(t, out, code, 69, "playwright install chromium")
	})
	t.Run("0018.5.3 an old Node", func(t *testing.T) {
		t.Parallel()
		old := t.TempDir()
		mustDo(t, os.WriteFile(filepath.Join(old, "node"), []byte("#!/bin/sh\nexit 1\n"), 0o755))
		out, code := runJourney(t, pebbles(t), []string{"PATH=" + old + ":" + os.Getenv("PATH")}, "check")
		sees(t, out, code, 69, "needs Node 22.18 or later")
	})
}

func Test0018_7(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	// The words of a screen that is on the map can name a requirement that is not.
	changesText(t, app, "docs/requirements/0101-keep-a-note.md", "saves as I type", "saves as I type (a widget has it too, see 0104.1)",
		"its words show", "its words show, as 0103.2.1.1 says", "the newest note is first", "the newest note is first, by 0104-see-it-outside.md and 0105")
	writesText(t, app, "docs/requirements/0105-gone.md", "# 0105 Gone\n\n## Requirements\n\n1. Removed: nobody used it.\n")
	changesText(t, app, captureList, `"missing": [`, `"missing": [
    {"requirement": "0104.1", "moment": "open", "device": "phone", "look": "light"},`,
		`"neverMatched": []`, `"neverMatched": ["Requirements/NotesTests/test0103_2()"]`)
	page := builds(t, app)
	holds(t, "the app's own map", page, "2 requirements have no picture yet", "see 0104.1", "as 0103.2.1.1 says")
	out, code := runJourney(t, app, nil, "build", "-site", "site", "-page", "site.html")
	sees(t, out, code, 0, "14 screens on 2 devices")
	made := map[string]string{"the run": out, "the one file": readsText(t, app, "site.html")}
	for _, name := range strings.Split(treeOf(t, app, "site"), "\n") {
		made[name] = readsText(t, app, "site/"+name)
	}
	for name, body := range made {
		t.Run("0018.7.1 "+name, func(t *testing.T) {
			lacks(t, name, body, "0103.2", "0103_2", "Greets me before my first note", "Show Me Around", "0104", "See it outside", "see-it-outside", "0105", "newest note in a widget",
				`class="without`, "requirements have no picture", "a widget has it too", noteStart, app)
		})
	}
	holds(t, "the website's page", made["index.html"], "saves as I type.", "Its words show, as another requirement says.", "first, by another requirement and another requirement.")
	holds(t, "the run", out, "the captures lack 0101.2-open on computer")
	holds(t, "the app's own picture", readsText(t, app, "marketing/journey/phone/0101.4-open.jpg"), noteStart)
	// A picture with no note in it is the one the app has, to the byte.
	own, published := readsText(t, app, "marketing/journey/phone/0101.4-open.jpg"), made["img/phone/large/0101.4-open.jpg"]
	_, pixels, _ := strings.Cut(own, scanStart)
	holds(t, "the published picture", published, scanStart+pixels)
}

// noteStart begins the note in a kept picture, and scanStart its pixels.
const (
	noteStart = `journey {"`
	scanStart = "\xff\xda"
)
