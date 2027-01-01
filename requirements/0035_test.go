package requirements

import (
	"os"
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
		"0035.3.2 a node with no doc":     {"notes -- saves --> sync[(6 Sync)]:::system\n    sync -.->|then| find"},
		"0035.3.2 a node with no picture": {"notes --> widget\n    widget --> find"},
		"0035.3.2 a row of nodes":         {"notes --> sync[\"6 Sync (soon)\"] ==> find & look"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			changesText(t, app, journeyDiagram, "notes --> find", test.arrows)
			holds(t, "the list's ways", waysOf(t, builds(t, app), "phone/0101.1-open"), search)
		})
	}
}

// inOrder fails the test unless the page has each of the texts after the one before it.
func inOrder(t *testing.T, page string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		_, after, found := strings.Cut(page, text)
		if !found {
			t.Fatalf("the page has no %q in its place among %q", text, texts)
		}
		page = after
	}
}

func Test0035_4(t *testing.T) {
	t.Parallel()
	const note, find, mine = `id="phone/parts/1-title" tabindex="-1">Keep a note<`, `">Find it again<`, `">Make it mine<`
	t.Run("0035.4.1 parts", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, journeyDiagram, "Req 0102", "Req 0103", "Req 0103", "Req 0102")
		page := builds(t, app)
		inOrder(t, page, note, `id="phone/parts/2-title" tabindex="-1`+mine, `id="phone/parts/3-title" tabindex="-1`+find)
		inOrder(t, page, `href="#phone/parts/1">Keep`, `href="#phone/parts/2">Make`, `href="#phone/parts/3">Find`)
	})
	t.Run("0035.4.1 screens", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		const first, second = `href="#phone/0101.2-open" data-screen`, `href="#phone/0101.3-open" data-screen`
		inOrder(t, builds(t, app), note, first, second)
		changesText(t, app, journeyDiagram, "guest((1 Guest)):::persona", "guest((1 Guest)):::persona\n    add(6 Start a note<br/>Req 0101.3):::action")
		page := builds(t, app)
		inOrder(t, page, note, second, first)
		// What a test only gets to by a tap opens no map, though the diagram names it first.
		inOrder(t, page, `class="hero__screen look--phone" href="#phone/0101.1-open"`)
	})
	t.Run("0035.4.1 a doc it never names", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, journeyDiagram, "<br/>Req 0102", "")
		inOrder(t, builds(t, app), note, `id="phone/parts/2-title" tabindex="-1`+mine, `id="phone/parts/3-title" tabindex="-1`+find)
	})
	t.Run("0035.4.2 a doc with no line to it", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, journeyDiagram, "notes --> find\n", "")
		inOrder(t, builds(t, app), note, `<section class="part part--alone" id="phone/parts/2"`, find, `<section class="part" id="phone/parts/3"`, mine)
	})
}

func Test0035_5(t *testing.T) {
	t.Parallel()
	const (
		plist = "				INFOPLIST_FILE = \"$(SRCROOT)/Info.plist\";\n"
		typed = "				INFOPLIST_KEY_CFBundleDisplayName = \"Pebbles & Co\";\n"
		named = "<plist><dict>\n<key>CFBundleDisplayName</key>\n<string>Pebbles &amp; Co</string>\n</dict></plist>\n"
	)
	for name, test := range map[string]struct{ bundle, settings, plist, want string }{
		"0035.5.1 its settings":                    {"org.example.pebbles", plist + typed, "", "Pebbles &amp; Co"},
		"0035.5.1 its Info.plist":                  {"org.example.pebbles", plist, named, "Pebbles &amp; Co"},
		"0035.5.2 a name Xcode fills in":           {"org.example.pebbles", plist, strings.Replace(named, "Pebbles &amp; Co", "$(PRODUCT_NAME)", 1), "PebblesApp"},
		"0035.5.2 a name Xcode fills in by braces": {"org.example.pebbles", plist, strings.Replace(named, "Pebbles &amp; Co", "${PRODUCT_NAME}", 1), "PebblesApp"},
		"0035.5.2 no name":                         {"org.example.pebbles", "", "", "PebblesApp"},
		"0035.5.2 a target with another ID":        {"org.example.stones", typed, "", "PebblesApp"},
		"0035.5.2 a config with no bundle":         {"", typed, "", "PebblesApp"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			mustDo(t, os.Remove(filepath.Join(app, "project.yml")))
			changesText(t, app, "fastlane/screenshots.json", `"scheme": "PebblesApp",`,
				`"scheme": "PebblesApp", "project": "Pebbles.xcodeproj", "bundle": "`+test.bundle+`",`)
			writesText(t, app, "Pebbles.xcodeproj/project.pbxproj", xcodeTarget("org.example.pebblesTests", "				INFOPLIST_KEY_CFBundleDisplayName = Tests;\n")+
				xcodeTarget("org.example.pebbles", test.settings))
			if test.plist != "" {
				writesText(t, app, "Info.plist", test.plist)
			}
			holds(t, "the page", builds(t, app), "<title>The "+test.want+" journey</title>", `href="#phone">`+test.want+"</a>")
		})
	}
	// The name in project.yml counts only when someone typed it there.
	app := pebbles(t)
	changesText(t, app, "project.yml", "CFBundleDisplayName: Pebbles", "CFBundleDisplayName: $(PRODUCT_NAME)")
	holds(t, "the page", builds(t, app), "<title>The PebblesApp journey</title>")
}

// xcodeTarget is how an Xcode project writes the settings of one target.
func xcodeTarget(bundle, settings string) string {
	return "		AB12 /* Debug */ = {\n			isa = XCBuildConfiguration;\n			buildSettings = {\n				PATHS = (\n					\"$(inherited)\",\n				);\n" +
		settings + "				PRODUCT_BUNDLE_IDENTIFIER = " + bundle + ";\n			};\n			name = Debug;\n		};\n"
}
