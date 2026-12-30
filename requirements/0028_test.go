package requirements

import (
	"os"
	"os/exec"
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
