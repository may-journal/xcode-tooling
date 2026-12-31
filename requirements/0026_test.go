package requirements

import (
	"fmt"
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
	return filepath.Join(app, ".build", "journey")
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
		sees(t, out, code, 0, "40 pictures, 0 faults")
	})
}

func Test0026_2(t *testing.T) {
	t.Parallel()
	t.Run("0026.2.1 a skip link to another device", func(t *testing.T) {
		catches(t, harm{"1440x900", mapPage, `href="#computer/parts/0"`, `href="#map"`, "the skip link left the map of computer"})
	})
	t.Run("0026.2.2 a stop under the bar", func(t *testing.T) {
		catches(t, harm{"390x844", mapStyle, "scroll-padding-block-start: var(--under-bar);", "scroll-padding-block-start: calc(var(--bar) / 2);", "is partly under the bar"})
	})
	t.Run("0026.2.3 the address of a part", func(t *testing.T) {
		catches(t, harm{"1440x900", mapScript, "screen === 'parts'", "screen === 'nothing'", "the title of the part is at"})
	})
}

func Test0026_4(t *testing.T) {
	t.Parallel()
	t.Run("0026.4.1 a page wider than its window", func(t *testing.T) {
		catches(t, harm{"320x640", mapStyle, "repeat(auto-fill, minmax(min(100%, var(--narrow-way)), 1fr))", "1fr 1fr", "scrolls sideways"})
	})
	t.Run("0026.4.1 words past the edge", func(t *testing.T) {
		catches(t, harm{"320x640", mapStyle, "min(var(--narrow-map), 29vw)", "70vw", "runs out of its place"})
	})
	t.Run("0026.4.2 a list wider than its window", func(t *testing.T) {
		catches(t, harm{"320x640", mapStyle, "minmax(min(100%, 18rem), 1fr)", "30rem", "the list of what has no picture is"})
	})
}

func Test0026_5(t *testing.T) {
	catches(t, harm{"1440x900", mapStyle, "@media screen", "@media all", "is not on paper"})
}

func Test0026_3(t *testing.T) {
	t.Parallel()
	needsBrowser(t)
	app := pebbles(t)
	// With no arrow out of the first node and no captures, nothing hangs from anything but the first screen.
	mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "captures")))
	changesText(t, app, "docs/architecture/05-user-journey.md", "notes --> find", "", "find --> notes", "", "notes --> look", "")
	out, code := runJourney(t, app, nil, "check", "-sizes", "1440x900")
	sees(t, out, code, 0, "14 screens, ", "0 faults")
}

func Test0026_6(t *testing.T) {
	t.Parallel()
	needsBrowser(t)
	app := pebbles(t)
	var many strings.Builder
	for at := 3; at <= 14; at++ {
		fmt.Fprintf(&many, "%d. Sorts by the rule numbered %d\n   1. GIVEN Guest has notes\n      1. WHEN I tap that rule\n         1. THEN it sorts them\n", at, at)
		name := fmt.Sprintf("0102.%d-open.jpg", at)
		for _, device := range []string{"phone", "computer"} {
			folder := filepath.Join(app, "marketing", "journey", device)
			mustDo(t, os.Link(filepath.Join(folder, "0102.1-open.jpg"), filepath.Join(folder, name)))
		}
	}
	changesText(t, app, "docs/requirements/0102-find-it-again.md", "2. Sorts notes", many.String()+"2. Sorts notes")
	mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "captures")))
	out, code := runJourney(t, app, nil, "check", "-sizes", "1440x900 768x1024 390x844")
	sees(t, out, code, 0, "38 screens, ", "0 faults")
}
