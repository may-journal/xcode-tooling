package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test0038_1(t *testing.T) {
	t.Parallel()
	const paper, shot = "marketing/journey/phone/0103.1-paper.jpg", ".build/captures/phone/0103.1-paper.json"
	t.Run("0038.1.1 a fresh clone", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		// Only what the test tapped can tell these two moments of one WHEN apart.
		changesText(t, app, shot, `"step": "1.2"`, `"step": "1.1"`, `"label": "Paper"`, `"label": "Paper sizes"`)
		writesText(t, app, ".gitignore", ".build/\n")
		page := builds(t, app)
		gitIn(t, app, "init", "-q")
		gitIn(t, app, "add", "-A")
		gitIn(t, app, "commit", "-qm", "test: start")
		clone := filepath.Join(t.TempDir(), "clone")
		gitIn(t, app, "clone", "-q", ".", clone)
		holds(t, "the settings' ways", waysOf(t, page, "phone/0103.1-open"), "Tap Paper sizes")
		holds(t, "the note's ways", waysOf(t, page, "phone/0101.2-open"), "Tap the arrow")
		if builds(t, clone) != page {
			t.Error("a fresh clone has another map")
		}
	})
	for name, test := range map[string]struct {
		swaps []string
		saved string
	}{
		"0038.1.2 another step":       {[]string{`"step": "1.2"`, `"step": "1.1"`}, "saved 1 changed pictures, dropped 0 and left 13 as they were"},
		"0038.1.2 a tap no map shows": {[]string{`"label": "Paper"`, `"label": "Sheet"`}, "saved 0 changed pictures, dropped 0 and left 14 as they were"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			_, pixels, _ := strings.Cut(readsText(t, app, paper), scanStart)
			changesText(t, app, shot, test.swaps...)
			paints(t, filepath.Join(app, strings.Replace(shot, ".json", ".png", 1)), 4)
			out, code := runJourney(t, app, nil, "build")
			sees(t, out, code, 0, test.saved)
			if _, now, _ := strings.Cut(readsText(t, app, paper), scanStart); now != pixels {
				t.Error("a new note changed the pixels")
			}
		})
	}
	for name, test := range map[string]struct{ old, broken, want string }{
		"0038.1.3 no note":             {noteStart, `another {"`, "no links in the pictures of 0103.1-paper on phone; take them again"},
		"0038.1.3 a broken note":       {noteStart, `journey ("`, "no links in the pictures of 0103.1-paper on phone; take them again"},
		"0038.1.3 a step that is gone": {`"1.2"`, `"1.9"`, "0103.1-paper on phone shows step 1.9, which 0103.1 does not have; take it again"},
		"0038.1.3 after nothing":       {"0103.1-open", "0103.1-shut", "0103.1-paper on phone is after 0103.1-shut, which has no picture; take it again"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "captures")))
			changesText(t, app, paper, test.old, test.broken)
			out, code := runJourney(t, app, nil, "build")
			sees(t, out, code, 0, "14 screens on 2 devices", test.want)
			holds(t, "the page", readsText(t, app, builtPage), `id="phone/0103.1-paper"`)
		})
	}
}
