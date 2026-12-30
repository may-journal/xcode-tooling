package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func Test0027_1(t *testing.T) {
	t.Parallel()
	for name, test := range nameCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			changesConfig(t, app, test.swaps...)
			writesText(t, app, "docs/journey/list.md", "made by hand")
			out, code := runJourney(t, app, nil, "build")
			sees(t, out, code, 78, test.want)
			holds(t, "the page", readsText(t, app, "docs/journey/list.md"), "made by hand")
		})
	}
}

func Test0027_2(t *testing.T) {
	t.Parallel()
	for name, branches := range branchCases {
		t.Run(name, func(t *testing.T) { drawsNoBranch(t, branches) })
	}
}

func Test0027_3(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	out, code := runJourney(t, app, nil, "build")
	sees(t, out, code, 0)
	before := readsText(t, app, "docs/journey/list.md")
	for name, path := range map[string]string{
		"a whole path":     filepath.Join(app, "marketing", "journey", "journey.json"),
		"a path with dots": "./marketing/../marketing/journey/journey.json",
	} {
		out, code := runJourney(t, app, nil, "build", "-config", path)
		sees(t, out, code, 0)
		if after := readsText(t, app, "docs/journey/list.md"); after != before {
			t.Errorf("%s changed the page to\n%s", name, after)
		}
	}
}

func Test0027_4(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	for name, folder := range map[string]string{"no folder": "/no/such/folder", "no device in it": t.TempDir()} {
		t.Run(name, func(t *testing.T) {
			out, code := runJourney(t, app, nil, "build", "-captures", folder)
			sees(t, out, code, 1, "no captures of phone or computer in "+folder)
		})
	}
}

func Test0027_5(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	for name, test := range map[string]struct{ says, want string }{
		"an old Node": {"echo v20.1.0", "needs Node 22.18 or later, and this is v20.1.0"},
		"no Node":     {"exit 127", "needs Node 22.18 or later, and this is not there"},
	} {
		t.Run("0027.5.1 "+name, func(t *testing.T) {
			old := t.TempDir()
			mustDo(t, os.WriteFile(filepath.Join(old, "node"), []byte("#!/bin/sh\n"+test.says+"\n"), 0o755))
			out, code := runJourney(t, app, []string{"PATH=" + old + ":" + os.Getenv("PATH")}, "build")
			sees(t, out, code, 69, test.want)
		})
	}
}

// neverAnswers is a map whose page never finishes loading.
const neverAnswers = `<!doctype html><title>Stuck</title><script>for (;;);</script>`

func Test0027_6(t *testing.T) {
	t.Parallel()
	needsBrowser(t)
	for name, stop := range map[string]os.Signal{"out of time": nil, "stopped": syscall.SIGTERM} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			site, temporary := t.TempDir(), t.TempDir()
			writesText(t, site, "index.html", neverAnswers)
			check := exec.Command("node", "../internal/site/check/main.ts", "--sizes", "390x844", "--limit", "6000", site)
			check.Env = append(os.Environ(), "TMPDIR="+temporary)
			mustDo(t, check.Start())
			if stop != nil {
				time.Sleep(3 * time.Second)
				mustDo(t, check.Process.Signal(stop))
			}
			if err := check.Wait(); err == nil {
				t.Error("the check passed a page that never answers")
			}
			leavesNothing(t, temporary)
		})
	}
}

// leavesNothing fails the test when a browser still runs with its profile in the folder, or the profile is still there.
func leavesNothing(t *testing.T, temporary string) {
	t.Helper()
	left, err := os.ReadDir(temporary)
	mustDo(t, err)
	for _, one := range left {
		t.Errorf("the check left %s", one.Name())
	}
	if running, err := exec.Command("pgrep", "-f", temporary).Output(); err == nil {
		t.Errorf("the check left a browser running:\n%s", running)
		_ = exec.Command("pkill", "-f", temporary).Run()
	}
}

// needsBrowser skips the test on a machine without Node or without Playwright's Chromium.
func needsBrowser(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("the check opens the map with Node, which this machine lacks")
	}
	found, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), "Library", "Caches", "ms-playwright", "chromium-*"))
	if len(found) == 0 {
		t.Skip("the check needs Playwright's Chromium, which this machine lacks")
	}
}
