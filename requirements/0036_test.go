package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func Test0036_1(t *testing.T) {
	t.Parallel()
	page := builds(t, pebbles(t))
	for _, address := range []string{"phone/0103.2", "phone/0104.1", "computer/0101.2"} {
		holds(t, address, screenOf(t, page, address), "frame--blank", "No picture yet")
	}
	holds(t, "a requirement no arrow leads to", page, `<a class="node node--lone column-0 row-0 depth-0" href="#phone/0104.1"`)
	holds(t, "the switch to the computer", page, `&#34;0101.2-open&#34;:&#34;0101.2&#34;`)
	lacks(t, "a requirement with a picture", screenOf(t, page, "phone/0101.2-open"), "frame--blank")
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
		// The capture run says that it could not take this one, so its moment is still there.
		writesText(t, app, "marketing/journey/computer/0102.2-open.jpg", picture)
		out, code := runJourney(t, app, nil, "build")
		sees(t, out, code, 0, "dropped 1 and")
		if _, err := os.Stat(filepath.Join(app, "marketing/journey/phone/0101.1-gone.jpg")); err == nil {
			t.Error("the picture of a moment that is gone is still there")
		}
		holds(t, "the app's own picture", readsText(t, app, "marketing/journey/phone/cover.jpg"), picture)
		holds(t, "the picture the run could not take", readsText(t, app, "marketing/journey/computer/0102.2-open.jpg"), picture)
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
