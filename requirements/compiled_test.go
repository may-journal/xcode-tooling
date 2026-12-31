package requirements

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// workshop is a folder for what several tests share, which is gone after them.
var workshop string

func TestMain(m *testing.M) {
	made, err := os.MkdirTemp("", "requirements-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	workshop = made
	code := m.Run()
	_ = os.RemoveAll(workshop)
	os.Exit(code)
}

// commands are the ones in cmd, compiled once from a copy of their source that is gone before they run.
var commands = sync.OnceValues(func() (string, error) {
	source, built := filepath.Join(workshop, "source"), filepath.Join(workshop, "commands")
	if out, err := exec.Command("sh", "-c", `mkdir "$0" "$1" && cp -R ../go.mod ../ci_scripts ../cmd ../internal "$0"`, source, built).CombinedOutput(); err != nil {
		return "", fmt.Errorf("copying the source: %w: %s", err, out)
	}
	out, err := exec.Command("go", "build", "-C", source, "-o", built, "./cmd/...").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("building the commands: %w: %s", err, out)
	}
	return built, os.RemoveAll(source)
})

func compiled(t *testing.T, name string) string {
	t.Helper()
	built, err := commands()
	mustDo(t, err)
	return filepath.Join(built, name)
}

// opener stands in for what a Mac opens a page with, so no test opens a browser on anyone's screen. It writes what it was
// asked for in the file that OPENED names, and fails without one.
const opener = `#!/bin/sh
[ -n "$OPENED" ] && [ -e "$1" ] && echo "$1 is there" >>"$OPENED"
`

// openers is the folder with the stand-in alone in it.
var openers = sync.OnceValues(func() (string, error) {
	folder := filepath.Join(workshop, "openers")
	if err := os.Mkdir(folder, 0o755); err != nil {
		return "", err
	}
	return folder, os.WriteFile(filepath.Join(folder, "open"), []byte(opener), 0o755)
})

// runJourney runs the compiled command from app, with env added to the test's own, and returns its trimmed output and
// exit code.
func runJourney(t *testing.T, app string, env []string, args ...string) (string, int) {
	t.Helper()
	first, err := openers()
	mustDo(t, err)
	env = append([]string{"PATH=" + first + ":" + os.Getenv("PATH"), "OPENED="}, env...)
	out, code := runTool(t, app, env, compiled(t, "journey"), args...)
	return strings.TrimSpace(out), code
}
