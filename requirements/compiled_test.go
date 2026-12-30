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

// journeyCommand is cmd/journey, compiled once from a copy of its source that is gone before it runs.
var journeyCommand = sync.OnceValues(func() (string, error) {
	source, command := filepath.Join(workshop, "source"), filepath.Join(workshop, "journey")
	if out, err := exec.Command("sh", "-c", `mkdir "$0" && cp -R ../go.mod ../cmd ../internal "$0"`, source).CombinedOutput(); err != nil {
		return "", fmt.Errorf("copying the source: %w: %s", err, out)
	}
	out, err := exec.Command("go", "build", "-C", source, "-o", command, "./cmd/journey").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("building journey: %w: %s", err, out)
	}
	return command, os.RemoveAll(source)
})

func compiled(t *testing.T) string {
	t.Helper()
	command, err := journeyCommand()
	mustDo(t, err)
	return command
}

// runJourney runs the compiled command from app, with env added to the test's own, and returns its trimmed output and
// exit code.
func runJourney(t *testing.T, app string, env []string, args ...string) (string, int) {
	t.Helper()
	out, code := runTool(t, app, env, compiled(t), args...)
	return strings.TrimSpace(out), code
}
