package requirements

import (
	"net/http"
	"net/http/httptest"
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
			changesText(t, app, test.file, test.old, test.broken)
			out, code := runJourney(t, app, nil, "build")
			sees(t, out, code, test.code, test.want)
			if _, err := os.Stat(filepath.Join(app, ".build", "journey")); err == nil {
				t.Error("a refused run wrote a map")
			}
		})
	}
}

func Test0027_7(t *testing.T) {
	t.Parallel()
	for name, path := range map[string]string{
		"no requirement docs": "docs/requirements",
		"no journey diagram":  "docs/architecture/05-user-journey.md",
		"no capture config":   "fastlane/screenshots.json",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			mustDo(t, os.RemoveAll(filepath.Join(app, path)))
			out, code := runJourney(t, app, nil, "build")
			sees(t, out, code, 66, path)
		})
	}
}

func Test0027_4(t *testing.T) {
	t.Parallel()
	app := pebbles(t)
	for name, folder := range map[string]string{"no folder": "/no/such/folder", "no run in it": t.TempDir()} {
		t.Run(name, func(t *testing.T) {
			out, code := runJourney(t, app, nil, "build", "-captures", folder)
			sees(t, out, code, 1, "no captures in "+folder)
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
	const long = "600000"
	crash := func(_ *exec.Cmd, temporary string) error {
		return exec.Command("pkill", "-KILL", "-f", "--", "--headless.*"+temporary).Run()
	}
	t.Run("0027.6.1 out of time", func(t *testing.T) {
		endsBrowser(t, "6000", browserRuns, func(*exec.Cmd, string) error { return nil })
	})
	t.Run("0027.6.1 stopped", func(t *testing.T) {
		endsBrowser(t, long, pageIsOpen, func(check *exec.Cmd, _ string) error { return check.Process.Signal(syscall.SIGTERM) })
	})
	t.Run("0027.6.2 crashed", func(t *testing.T) { endsBrowser(t, long, pageIsOpen, crash) })
	t.Run("0027.6.2 crashed as it started", func(t *testing.T) { endsBrowser(t, long, browserRuns, crash) })
	t.Run("0027.6.2 crashed before its socket was open", func(t *testing.T) { crashes(t, neverOpens) })
	t.Run("0027.6.2 crashed between two calls", func(t *testing.T) { crashes(t, endsInAPause) })
}

// browserRuns returns once a browser runs with its profile in the folder.
func browserRuns(t *testing.T, temporary string, _ <-chan bool) {
	t.Helper()
	waitsFor(t, "--headless.*"+temporary)
}

// pageIsOpen returns once the browser has asked for what the page needs.
func pageIsOpen(t *testing.T, _ string, asked <-chan bool) {
	t.Helper()
	select {
	case <-asked:
	case <-time.After(time.Minute):
		t.Fatal("the browser never opened the page")
	}
}

// endsBrowser fails the test unless the check soon ends with its browser on a map that never answers, once it is ready.
// The limit is in milliseconds, and stop gets the folder where the browser keeps what it writes.
func endsBrowser(t *testing.T, limit string, ready func(*testing.T, string, <-chan bool), stop func(*exec.Cmd, string) error) {
	t.Helper()
	t.Parallel()
	site, temporary := t.TempDir(), t.TempDir()
	opened := make(chan bool, 1)
	beside := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { opened <- true }))
	defer beside.Close()
	writesText(t, site, "index.html", `<script src="`+beside.URL+`"></script>`+neverAnswers)
	check := exec.Command("node", "../internal/site/check/main.ts", "--sizes", "390x844", "--limit", limit, site)
	check.Env = append(os.Environ(), "TMPDIR="+temporary)
	mustDo(t, check.Start())
	t.Cleanup(func() { _ = check.Process.Kill() })
	ready(t, temporary, opened)
	mustDo(t, stop(check, temporary))
	asked := time.Now()
	if err := check.Wait(); err == nil {
		t.Error("the check passed a page that never answers")
	}
	if took := time.Since(asked); took > 20*time.Second {
		t.Errorf("the check took %s to end", took)
	}
	leavesNothing(t, temporary)
}

// leavesNothing fails the test when a browser still runs with its profile in the folder, or the profile is still there.
func leavesNothing(t *testing.T, temporary string) {
	t.Helper()
	left, err := os.ReadDir(temporary)
	mustDo(t, err)
	for _, one := range left {
		t.Errorf("the check left %s", one.Name())
	}
	// The system takes a moment to clear away a program that was just killed.
	var running []byte
	for range 100 {
		if running, err = exec.Command("pgrep", "-fl", temporary).Output(); err != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Errorf("the check left a browser running:\n%s", running)
	_ = exec.Command("pkill", "-f", temporary).Run()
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
