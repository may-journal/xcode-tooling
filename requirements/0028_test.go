package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

// spoken is one run of the command, and what it says before it ends.
type spoken struct {
	args []string
	code int
	want string
}

func says(t *testing.T, runs map[string]spoken) {
	t.Helper()
	t.Parallel()
	for name, one := range runs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, code := runJourney(t, t.TempDir(), nil, one.args...)
			sees(t, out, code, one.code, one.want)
		})
	}
}

func Test0028_1(t *testing.T) {
	says(t, map[string]spoken{
		"0028.1.1 its files":   {[]string{"help"}, 0, "docs/architecture/05-user-journey.md  what leads"},
		"0028.1.1 help":        {[]string{"help"}, 0, "journey check opens each screen"},
		"0028.1.1 a command's": {[]string{"build", "-help"}, 0, "-captures folder"},
		"0028.1.1 the opening": {[]string{"help"}, 0, "journey open builds the map"},
		"0028.1.2 no command":  {nil, 64, "journey build keeps the pictures that changed"},
	})
}

func Test0028_2(t *testing.T) {
	says(t, map[string]spoken{
		"0028.2.1 no such command": {[]string{"map"}, 64, "map is no command"},
		"0028.2.1 a word more":     {[]string{"build", "map"}, 64, "build takes no map"},
		"0028.2.2 no such flag":    {[]string{"build", "-sizes", "390x844"}, 64, "not defined: -sizes"},
		"0028.2.2 a wrong size":    {[]string{"check", "-sizes", "wide"}, 64, `-sizes is "wide"`},
	})
}

func Test0028_3(t *testing.T) {
	t.Parallel()
	needsBrowser(t)
	for name, running := range map[string]string{"while it builds": "sips", "while it looks": "--headless"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app, temporary := pebbles(t), t.TempDir()
			check := exec.Command(compiled(t, "journey"), "check")
			check.Dir, check.Env = app, append(os.Environ(), "TMPDIR="+temporary)
			var said strings.Builder
			check.Stderr = &said
			mustDo(t, check.Start())
			waitsFor(t, running+".*"+temporary)
			mustDo(t, check.Process.Signal(syscall.SIGTERM))
			_ = check.Wait()
			sees(t, said.String(), check.ProcessState.ExitCode(), 1, "journey: stopped, terminated signal received")
			leavesNothing(t, temporary)
		})
	}
}

// readmeCommand is the words after the program in the one command that the README gives.
func readmeCommand(t *testing.T) []string {
	t.Helper()
	body, err := os.ReadFile("../README.md")
	mustDo(t, err)
	found := regexp.MustCompile(`(?m)^go run \S+/cmd/journey@v1 (.+)$`).FindAllStringSubmatch(string(body), -1)
	if len(found) != 1 {
		t.Fatalf("the README gives %d commands for the map, want one", len(found))
	}
	return strings.Fields(found[0][1])
}

func Test0028_4(t *testing.T) {
	t.Parallel()
	t.Run("0028.4.1 the map it built", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		mustDo(t, os.RemoveAll(filepath.Join(app, ".build", "journey")))
		opened := filepath.Join(t.TempDir(), "opened")
		out, code := runJourney(t, app, []string{"OPENED=" + opened}, readmeCommand(t)...)
		sees(t, out, code, 0, "14 screens on 2 devices", "the map is "+builtPage)
		// The page is on the disk before the browser is asked for it, by its whole path.
		root, err := filepath.EvalSymlinks(app)
		mustDo(t, err)
		if got := readsText(t, filepath.Dir(opened), "opened"); got != filepath.Join(root, builtPage)+" is there\n" {
			t.Errorf("the browser was asked for %q", got)
		}
	})
	t.Run("0028.4.2 a fault", func(t *testing.T) {
		t.Parallel()
		app, opened := pebbles(t), filepath.Join(t.TempDir(), "opened")
		changesText(t, app, journeyDiagram, "Req 0104", "Req 0199")
		out, code := runJourney(t, app, []string{"OPENED=" + opened}, "open")
		sees(t, out, code, 78, "names 0199")
		if _, err := os.Stat(opened); err == nil {
			t.Error("a browser opened after a fault")
		}
	})
	t.Run("0028.4.3 nothing to open it with", func(t *testing.T) {
		t.Parallel()
		out, code := runJourney(t, pebbles(t), nil, "open", "-site", "out/map")
		sees(t, out, code, 1, "the map is out/map/index.html", "did not open")
	})
}

// waitsFor returns once a program whose command line matches runs.
func waitsFor(t *testing.T, line string) {
	t.Helper()
	for range 600 {
		if exec.Command("pgrep", "-f", "--", line).Run() == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no program like %s ever ran", line)
}
