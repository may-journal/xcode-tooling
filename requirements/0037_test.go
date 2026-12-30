package requirements

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// keepsPictures gives the app two pictures of its own that a capture run of another day left, that big. The first opens
// the page, and the second has its place in the map.
func keepsPictures(t *testing.T, app, device string, wide, high int) {
	t.Helper()
	drawing := filepath.Join(t.TempDir(), "search.svg")
	mustDo(t, os.WriteFile(drawing, fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"/>`, wide, high), 0o644))
	folder := filepath.Join(app, "marketing", "journey", device)
	mustDo(t, os.MkdirAll(folder, 0o755))
	for _, name := range []string{"0102.1-open.jpg", "0102.2-open.jpg"} {
		mustDo(t, exec.Command("sips", "-s", "format", "jpeg", drawing, "--out", filepath.Join(folder, name)).Run())
	}
}

func Test0037_1(t *testing.T) {
	t.Parallel()
	t.Run("0037.1.1 its devices", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, "fastlane/screenshots.json", `"sizes": [`, `"sizes": [
    { "folder": "ipad", "device": "iPad-Sample", "width": 2064, "height": 2752 },
    { "folder": "duo-closed", "device": "iPhone-Sample", "store": false },
    { "folder": "duo-inner", "title": "Duo open", "device": "iPad-Sample", "window": "951x669", "width": 2853, "height": 2007,
      "capture": { "width": 2064, "height": 2752 }, "screen": { "width": 1902, "height": 1338 } },`)
		keepsPictures(t, app, "ipad", 1032, 1376)
		keepsPictures(t, app, "duo-closed", 900, 1300)
		keepsPictures(t, app, "duo-inner", 951, 669)
		page := builds(t, app)
		for name, want := range map[string][]string{
			"ipad":       {"look--tablet", "iPad</h2>", "size-1032x1376"},
			"duo-closed": {"look--fold-closed", "Duo closed</h2>", "size-900x1300"},
			"duo-inner":  {"look--fold-open", "Duo open</h2>", "size-951x669"},
			"phone":      {"look--phone", "Phone</h2>"},
			"computer":   {"look--window", "Computer</h2>"},
		} {
			before, after, _ := strings.Cut(page, `id="`+name+`" data-device`)
			holds(t, name, before[len(before)-80:]+after[:4000], want...)
		}
	})
	for name, test := range map[string]struct{ color, light, dark string }{
		"0037.1.2 a token":       {`{ "token": "clay" }`, "--ink: #b4532a", "--ink: #f0a27c"},
		"0037.1.2 a hex":         {`"#123456"`, "--ink: #123456", "--ink: #123456"},
		"0037.1.2 three numbers": {`[0.5, 0, 1]`, "--ink: color(srgb 0.5 0 1)", "--ink: color(srgb 0.5 0 1)"},
		"0037.1.2 a color set":   {`{ "colorset": "Brand.colorset" }`, "--ink: color(srgb 1 0.2 0)", "--ink: color(display-p3 0 0.5 1)"},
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
	t.Run("0037.1.3 one that is always dark", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, captureList, `"device": "computer", "look": "light"`, `"device": "computer", "look": "dark"`)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "saved 0 changed pictures, dropped 0 and left 8 as they were")
		changesText(t, app, store, `"folder": "computer"`, `"folder": "computer", "look": "dark"`)
		out, code = runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "saved 0 changed pictures, dropped 0 and left 14 as they were", "14 screens on 2 devices")
	})
}

func Test0037_2(t *testing.T) {
	t.Parallel()
	t.Run("0037.2.1 one with no picture", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, store, `"sizes": [`, `"sizes": [
    { "folder": "later", "device": "iPhone-Sample", "store": false },`)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "14 screens on 2 devices", "journey: later has no picture, so the map leaves it out")
		lacks(t, "the page", readsText(t, app, builtPage), `"later`, "Later")
	})
	t.Run("0037.2.2 none with a picture", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		mustDo(t, os.RemoveAll(filepath.Join(app, "marketing", "journey")))
		out, code := runJourney(t, app, nil, "check")
		sees(t, out, code, 66, "no picture in marketing/journey; run journey build first")
		mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "captures")))
		out, code = runJourney(t, app, nil, "build")
		sees(t, out, code, 66, "no picture in .build/captures or marketing/journey; run capture all first")
	})
}

// brandColors is a color set as Xcode writes one.
const brandColors = `{ "colors": [
  { "idiom": "universal", "color": { "color-space": "srgb", "components": { "red": "0xFF", "green": "51", "blue": "0.000", "alpha": "1" } } },
  { "idiom": "universal", "appearances": [{ "appearance": "luminosity", "value": "dark" }],
    "color": { "color-space": "display-p3", "components": { "red": "0", "green": "0.5", "blue": "255", "alpha": "1" } } }
] }`
