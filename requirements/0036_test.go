package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func Test0036_1(t *testing.T) {
	t.Parallel()
	const closed = `<details class="without">`
	t.Run("0036.1.1 a closed list", func(t *testing.T) {
		t.Parallel()
		page := builds(t, pebbles(t))
		_, list, _ := strings.Cut(page, closed)
		list, after, _ := strings.Cut(list, "</details>")
		inOrder(t, list, "2 requirements have no picture yet</summary>", "Make it mine</h2>", "0103.2</span> Greets me before my first note",
			"See it outside</h2>", "0104.1</span> Shows my newest note in a widget")
		lacks(t, "the list", list, "0101.", "0102.", "0103.1")
		lacks(t, "the map after the list", after, `class="part`, closed)
		for _, number := range []string{"0103.2", "0104.1"} {
			if many := strings.Count(page, number); many != 1 {
				t.Errorf("the page has %s %d times, want once", number, many)
			}
		}
		if frames, pictures := strings.Count(page, `class="frame frame--`), strings.Count(page, "<img"); frames != pictures {
			t.Errorf("the page has %d frames and %d pictures", frames, pictures)
		}
	})
	t.Run("0036.1.2 nothing to list", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, "docs/requirements/0103-make-it-mine.md", "2. Greets me before my first note", "2. Removed: it greets nobody")
		mustDo(t, os.Remove(filepath.Join(app, "docs", "requirements", "0104-see-it-outside.md")))
		changesText(t, app, journeyDiagram, "<br/>Req 0104", "")
		lacks(t, "the page", builds(t, app), closed, "no picture yet")
	})
}

func Test0036_2(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ path string }{
		"0036.2.1 a config":             {"marketing/journey/journey.json"},
		"0036.2.1 one that was made":    {".build/journey/journey.json"},
		"0036.2.1 what a capture wrote": {"marketing/journey/phone/0101.1-open.json"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			gitIn(t, app, "init", "-q")
			writesText(t, app, test.path, "{}")
			builds(t, app)
			gitIn(t, app, "add", "-f", test.path)
			out, code := runJourney(t, app, nil, "build")
			sees(t, out, code, 78, test.path+" is checked in", "the requirement docs and the tests are the config")
		})
	}
	t.Run("0036.2.2 nothing it writes", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		writesText(t, app, ".gitignore", ".build/\n")
		gitIn(t, app, "init", "-q")
		gitIn(t, app, "add", "-A")
		gitIn(t, app, "commit", "-qm", "test: start")
		mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "journey")))
		builds(t, app)
		left, err := exec.Command("git", "-C", app, "status", "--porcelain").Output()
		mustDo(t, err)
		if len(left) > 0 {
			t.Errorf("a build left files for git:\n%s", left)
		}
	})
}

func Test0036_3(t *testing.T) {
	t.Parallel()
	const kept, shot = "marketing/journey/phone/0101.1-open.jpg", ".build/captures/phone/0101.1-open.png"
	t.Run("0036.3.1 a few pixels", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		before := readsText(t, app, kept)
		paints(t, filepath.Join(app, shot), 4)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "saved 0 changed pictures, dropped 0 and left 14 as they were")
		if readsText(t, app, kept) != before {
			t.Error("a few pixels replaced the picture")
		}
	})
	t.Run("0036.3.2 a word", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		before := readsText(t, app, kept)
		paints(t, filepath.Join(app, shot), 40)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "saved 1 changed pictures, dropped 0 and left 13 as they were")
		if readsText(t, app, kept) == before {
			t.Error("a changed screen kept its old picture")
		}
	})
	t.Run("0036.3.3 a moment that is gone", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		picture := readsText(t, app, kept)
		writesText(t, app, "marketing/journey/phone/0101.1-gone.jpg", picture)
		writesText(t, app, "marketing/journey/phone/cover.jpg", picture)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "dropped 1 and")
		if _, err := os.Stat(filepath.Join(app, "marketing/journey/phone/0101.1-gone.jpg")); err == nil {
			t.Error("the picture of a moment that is gone is still there")
		}
		holds(t, "the app's own picture", readsText(t, app, "marketing/journey/phone/cover.jpg"), picture)
	})
	t.Run("0036.3.4 no captures", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "captures")))
		before := readsText(t, app, kept)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "no captures in .build/captures", "14 screens on 2 devices")
		holds(t, "the picture", readsText(t, app, kept), before)
	})
}

// staysAfter builds an app that kept a picture from an earlier run, and says whether the picture is still there.
func staysAfter(t *testing.T, app, picture string) (string, bool) {
	t.Helper()
	place := filepath.Join("marketing", "journey", picture)
	writesText(t, app, place, readsText(t, app, "marketing/journey/phone/0101.1-open.jpg"))
	out, code := runJourney(t, app, nil, "build")
	sees(t, out, code, 0)
	_, err := os.Stat(filepath.Join(app, place))
	return out, err == nil
}

func Test0036_4(t *testing.T) {
	t.Parallel()
	t.Run("0036.4.1 absent", func(t *testing.T) {
		t.Parallel()
		out, stays := staysAfter(t, pebbles(t), "computer/0102.2-open.jpg")
		if stays {
			t.Error("the picture of a moment that the device does not have is still there")
		}
		lacks(t, "the run", out, "0102.2")
	})
	t.Run("0036.4.2 missing", func(t *testing.T) {
		t.Parallel()
		out, stays := staysAfter(t, pebbles(t), "computer/0101.2-open.jpg")
		if !stays {
			t.Error("a picture that the run could not take again is gone")
		}
		holds(t, "the run", out, "journey: the captures lack 0101.2-open on computer")
	})
	t.Run("0036.4.2 never matched", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, captureList, `"neverMatched": []`, `"neverMatched": ["Requirements/NotesTests/test0102_2()"]`)
		out, stays := staysAfter(t, app, "phone/0102.2-later.jpg")
		if !stays {
			t.Error("the picture of a test that never ran is gone")
		}
		holds(t, "the run", out, "journey: no device ran Requirements/NotesTests/test0102_2()")
	})
	t.Run("0036.4.3 nothing on the device", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		changesText(t, app, captureList, `"device": "computer"`, `"device": "tablet"`)
		if _, stays := staysAfter(t, app, "computer/0101.1-later.jpg"); !stays {
			t.Error("a picture is gone from a device that the run took nothing on")
		}
	})
}
