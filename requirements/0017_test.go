package requirements

import (
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// macStandIn plays every command a Mac capture runs, for frame one from window 42. Its screencapture
// saves its arguments, unless SHOTS_REFUSED is set, and its first SHOTS_MOVING pictures all differ.
const macStandIn = `#!/bin/sh
echo "$(basename "$0") $*" >>"$SHOTS_LOG"
case "$(basename "$0") $*" in
screencapture*)
	[ -z "${SHOTS_REFUSED:-}" ] || exit 1
	for file in "$@"; do :; done
	taken=$(grep -c '^screencapture' "$SHOTS_LOG")
	if [ "$taken" -le "${SHOTS_MOVING:-0}" ]; then echo "moving $taken" >"$file"; else echo "$*" >"$file"; fi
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
		"SCREENSHOTS_LOCK="+filepath.Join(bin, "lock"), "SCREENSHOTS_MAC_LOCK="+filepath.Join(bin, "mac"))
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

// laptopConfig is fillConfig as a Mac size, whose capture is the window alone.
const laptopConfig = `{"tokens": "tokens.css", "background": {"token": "paper"},
"brand": {"bezel": "#0000FF", "ink": "#00FF00"},
"sizes": [{"folder": "phone", "platform": "mac", "width": 800, "height": 600, "layout": "fill",
"capture": {"width": 100, "height": 200}, "screen": {"width": 100, "height": 70}}]}`

// isSilver says whether a pixel has the gray of a laptop's base.
func isSilver(pixel color.Color) bool {
	red, green, blue, _ := pixel.RGBA()
	return red == green && green == blue && red > 0x7800 && red < 0xFA00
}

func Test0017_3(t *testing.T) {
	t.Parallel()
	picture := composesDay(t, tokenApp(t), laptopConfig)
	lid := color.RGBA{B: 255, A: 255}
	_, bottom := rowsOf(picture, lid, 600)
	wide := spanOf(picture, bottom, lid)
	// The window starts 1.4% of the lid's width inside it, and its corner pixel must show.
	left, edge := (800-wide)/2, wide*14/1000+2
	if isColor(picture, left+edge, bottom-edge, lid) {
		t.Error("the lid's color covers the window's corner, want the window whole")
	}
	silver := 0
	for x := 0; x < 800; x++ {
		if isSilver(picture.At(x, bottom+6)) {
			silver++
		}
	}
	if silver <= wide {
		t.Errorf("the base is %d pixels wide under a lid of %d, want it wider", silver, wide)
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

func Test0017_5(t *testing.T) {
	t.Parallel()
	first, second := tokenApp(t), tokenApp(t)
	for _, root := range []string{first, second} {
		composesDay(t, root, laptopConfig)
	}
	read := func(root string) string {
		file, err := os.ReadFile(filepath.Join(root, "out", "phone", "01-day.png"))
		mustDo(t, err)
		return string(file)
	}
	if read(first) != read(second) {
		t.Error("two composes of the same capture differ")
	}
}

func Test0017_6(t *testing.T) {
	t.Parallel()
	app := macApp(t)
	out, code, calls := macCapture(t, app, "SHOTS_MOVING=3")
	sees(t, out, code, 0)
	shot, err := os.ReadFile(filepath.Join(app, ".build", "screenshots", "phone", "1.png"))
	mustDo(t, err)
	if strings.Contains(string(shot), "moving") {
		t.Errorf("the picture is %q, taken while the window still moved", shot)
	}
	if shots := strings.Count(calls, "screencapture "); shots != 6 {
		t.Errorf("the window was shot %d times, want its three moving pictures and three alike", shots)
	}
}

func Test0017_7(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("lockf"); err != nil {
		t.Skip("the Mac's tests share a lock through lockf, which only a Mac has")
	}
	t.Run("0017.7.1 the lock is held", func(t *testing.T) {
		t.Parallel()
		bundle := "org.example.App" + strconv.Itoa(os.Getpid())
		lock := "/tmp/" + bundle + ".requirements.lock"
		t.Cleanup(func() { os.Remove(lock) })
		app := momentApp(t, map[string]string{"fastlane/screenshots.json": strings.Replace(momentConfig, "org.example.App", bundle, 1)})
		table := "MacTests/Requirements/Notes/test0101_1()|captures\nAppTests/Requirements/Notes/test0101_1()|captures\n" + momentTable
		run := plays(t, app, table, []string{"SCREENSHOTS_MAC_LOCK=", "SHOTS_CAPTURE=lockf -k -t 0 " + lock + " true"}, "all")
		sees(t, run.out, run.code, 0)
		if phone, mac := strings.Index(run.calls, "beside 0\n"), strings.Index(run.calls, "beside 75\n"); phone < 0 || mac < phone {
			t.Errorf("want the lock free for the phone and then held for the Mac:\n%s", run.calls)
		}
		is(t, "the lock after the run", lockNow(t, app, lock), "0")
	})
	t.Run("0017.7.2 a wait too long", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, nil)
		held, err := os.Create(filepath.Join(t.TempDir(), "held"))
		mustDo(t, err)
		defer held.Close()
		mustDo(t, syscall.Flock(int(held.Fd()), syscall.LOCK_EX))
		run := plays(t, app, momentTable, []string{"SCREENSHOTS_MAC_LOCK=" + held.Name(), "SCREENSHOTS_MAC_LOCK_SECONDS=1"}, "all")
		sees(t, run.out, run.code, 1, "holds "+held.Name(), "any on mac")
		if strings.Contains(run.calls, "asked light MacTests") {
			t.Errorf("the Mac's tests ran beside another checkout's:\n%s", run.calls)
		}
	})
}

// lockNow is what lockf exits with when it takes the lock at once.
func lockNow(t *testing.T, app, lock string) string {
	t.Helper()
	_, code := runTool(t, app, nil, "lockf", "-k", "-t", "0", lock, "true")
	return strconv.Itoa(code)
}
