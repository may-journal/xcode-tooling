package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// macStandIn plays every command a Mac capture runs. Its test asks for frame one from window 42,
// and its screencapture saves the arguments it got, unless SHOTS_REFUSED is set.
const macStandIn = `#!/bin/sh
echo "$(basename "$0") $*" >>"$SHOTS_LOG"
case "$(basename "$0") $*" in
screencapture*)
	[ -z "${SHOTS_REFUSED:-}" ] || exit 1
	for file in "$@"; do :; done
	echo "$*" >"$file"
	;;
*test-without-building*)
	mkdir -p "$TEST_RUNNER_SCREENSHOT_SHUTTER"
	printf 42 >"$TEST_RUNNER_SCREENSHOT_SHUTTER/part"
	mv "$TEST_RUNNER_SCREENSHOT_SHUTTER/part" "$TEST_RUNNER_SCREENSHOT_SHUTTER/1.wants"
	tries=0
	until [ -e "$TEST_RUNNER_SCREENSHOT_SHUTTER/1.taken" ]; do
		tries=$((tries + 1))
		[ "$tries" -lt 100 ] || exit 66
		sleep 0.1
	done
	;;
*"list -j"*) echo '{"runtimes": [], "devices": {}}' ;;
esac
`

// macApp is an app whose only size is a Mac, with a scheme and a test of its own.
func macApp(t *testing.T) string {
	t.Helper()
	config := strings.Replace(screenshotConfig, `"device": "Phone", "width": 10, "height": 20`,
		`"platform": "mac", "scheme": "MacApp", "test": "MacTests/Shots", "window": "1360x780", "width": 10, "height": 20`, 1)
	return appCheckout(t, map[string]string{
		"fastlane/screenshots.json":       config,
		"docs/requirements/0001-shots.md": screenshotDoc,
	})
}

// macCapture runs screenshots.sh in app on a pretend Mac, returning output, exit code and calls.
func macCapture(t *testing.T, app string, env ...string) (string, int, string) {
	t.Helper()
	bin := t.TempDir()
	for _, name := range []string{"xcrun", "xcodebuild", "screencapture"} {
		mustDo(t, os.WriteFile(filepath.Join(bin, name), []byte(macStandIn), 0o755))
	}
	logged := filepath.Join(bin, "calls")
	env = append(env, "PATH="+bin+":"+os.Getenv("PATH"), "SHOTS_LOG="+logged, "HOME="+t.TempDir(),
		"SCREENSHOTS_LOCK="+filepath.Join(bin, "lock"))
	out, code := runScript(t, app, "screenshots.sh", env...)
	calls, err := os.ReadFile(logged)
	mustDo(t, err)
	return out, code, string(calls)
}

func Test0017_1(t *testing.T) {
	t.Parallel()
	app := macApp(t)
	out, code, calls := macCapture(t, app)
	sees(t, out, code, 0)
	shot, err := os.ReadFile(filepath.Join(app, ".build", "screenshots", "phone", "1.png"))
	mustDo(t, err)
	if !strings.Contains(string(shot), "-l 42 ") {
		t.Errorf("the picture is of %q, want window 42", shot)
	}
	if !strings.Contains(calls, "-scheme MacApp ") {
		t.Errorf("the run left the size's own scheme:\n%s", calls)
	}
	if strings.Contains(calls, "Simulator") || strings.Contains(calls, "simctl create") {
		t.Errorf("a Mac size made or built for a simulator:\n%s", calls)
	}
}

func Test0017_2(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	config := `{"background": [0, 0, 0], "sizes": [{"folder": "phone", "width": 100, "height": 200, "skip": [2]}]}`
	out, code := composesFrames(t, root, config, nil, "1\t01-day\tOne.", "2\t02-week\tTwo.", "3\t03-year\tThree.")
	sees(t, out, code, 0)
	kept, err := filepath.Glob(filepath.Join(root, "out", "phone", "*.png"))
	mustDo(t, err)
	if len(kept) != 2 || filepath.Base(kept[0]) != "01-day.png" || filepath.Base(kept[1]) != "03-year.png" {
		t.Errorf("the folder holds %v, want frames one and three", kept)
	}
}

func Test0017_3(t *testing.T) {
	t.Parallel()
	config := strings.Replace(fillConfig, `"folder": "phone",`, `"folder": "phone", "platform": "mac",`, 1)
	bare := strings.Replace(fillConfig, `"bezel": "#000000", `, "", 1)
	window, want := composesDay(t, tokenApp(t), config), composesDay(t, tokenApp(t), bare)
	for y := 0; y < 600; y++ {
		for x := 0; x < 800; x++ {
			if window.At(x, y) != want.At(x, y) {
				t.Fatalf("pixel %d,%d differs from a brand with no bezel", x, y)
			}
		}
	}
}

func Test0017_4(t *testing.T) {
	t.Parallel()
	out, code, calls := macCapture(t, macApp(t), "SHOTS_REFUSED=1")
	sees(t, out, code, 1, "allow Screen Recording")
	if tries := strings.Count(calls, "test-without-building"); tries != 1 {
		t.Errorf("a refused capture tried %d times, want once:\n%s", tries, calls)
	}
}
