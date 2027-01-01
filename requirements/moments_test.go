package requirements

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// momentStandIn plays the table in SHOTS_PLAY, whose lines each have a test, a bar and what the test does. Like the
// real tools it fails a second picture of one name, and passes over a test its target lacks.
const momentStandIn = `#!/bin/sh
for last in "$@"; do :; done
words=$*
# built is where a build for a Mac or a simulator leaves the app, in the folder that the command names.
built() {
	case $words in *platform=macOS*) kind=mac ;; *) kind=simulator ;; esac
	printf '%s\n' "$words" | sed "s|.* -derivedDataPath \([^ ]*\).*|\1/$kind|"
}
scheme() { printf '%s\n' "$*" | sed 's/.* -scheme \(.*\) -project .*/\1/'; }
case "$(basename "$0") $*" in
screencapture*|*" screenshot "*) cp "$SHOTS_PLAY/screen.png" "$last"; exit ;;
*" build-for-testing "*)
	case "$*" in *"${SHOTS_NO_BUILD:-no build}"*) exit 65 ;; esac
	# A build puts its tests in the app, and takes out those of the last scheme built in that folder.
	mkdir -p "$(built)"
	scheme "$@" >"$(built)/scheme"
	;;
*" bootstatus "*)
	grep -q -- "-template-Broken" "$SHOTS_SIM/$3" && exit 1
	;;
*" xcresulttool "*) cat "$last/tests.json"; exit ;;
*" test-without-building "*)
	[ "$(cat "$(built)/scheme")" = "$(scheme "$@")" ] || exit 65
	bundle=$(printf '%s\n' "$*" | sed 's/.* -resultBundlePath \([^ ]*\).*/\1/')
	mkdir -p "$bundle"
	: >"$bundle/nodes"
	# notes <result> <what the test said>: adds a test to the results, as Xcode saves them.
	notes() {
		id=${test#*/}
		jq -n --arg id "${id%"()"}$(expr "$id" : '.*(.*:)$' >/dev/null || echo "()")" --arg result "$1" --arg says "$2" '{nodeType: "Test Case", nodeIdentifier: $id, result: $result,
			children: [{nodeType: "Arguments", name: "1", result: $result, children: [{nodeType: "Skip Message", name: $says} | select(.name != "")]}]}' >>"$bundle/nodes"
	}
	shutter=$TEST_RUNNER_SCREENSHOT_SHUTTER
	mkdir -p "$shutter"
	failed=0
	for asked in "$@"; do
		case $asked in -only-testing:*) ;; *) continue ;; esac
		echo "asked $TEST_RUNNER_SCREENSHOT_LOOK ${asked#-only-testing:}" >>"$SHOTS_LOG"
		while IFS='|' read -r test name; do
			[ "$test" = "${asked#-only-testing:}" ] || continue
			case $name in
			passes) notes Passed ""; continue ;;
			fails) notes Failed ""; failed=65; continue ;;
			cancels) notes Skipped "Test cancelled: no such page"; continue ;;
			"cancels a case") notes Skipped "Test case cancelled: no such page"; continue ;;
			"cancels late") notes Failed "Test cancelled: late"; failed=65; continue ;;
			"is off") notes Skipped "Test skipped: off"; continue ;;
			captures) sh -c "$SHOTS_CAPTURE" >>"$SHOTS_PLAY/beside" 2>&1; echo "beside $?" >>"$SHOTS_LOG"; continue ;;
			esac
			[ ! -e "$shutter/$name.taken" ] || { failed=65; continue; }
			echo '{"taps":[{"action":"tap"}],"parts":[{"label":"Save","x":0.25,"y":0.1,"width":0.5,"height":0.2}]}' >"$shutter/$name.json"
			printf 42 >"$shutter/part"
			mv "$shutter/part" "$shutter/$name.wants"
			tries=0
			until [ -e "$shutter/$name.taken" ]; do
				tries=$((tries + 1))
				[ "$tries" -lt 200 ] || exit 66
				sleep 0.05
			done
			notes Passed ""
		done <"$SHOTS_PLAY/table"
	done
	# Each row was one case, so a test passed when a case did and none failed.
	jq -s 'def worst: map(.result) | if index("Failed") then "Failed" elif index("Passed") then "Passed" else "Skipped" end;
		{testNodes: [{nodeType: "Test Plan", name: "App", children: (group_by(.nodeIdentifier) | map(.[0] + {result: worst, children: map(.children[])}))}]}' "$bundle/nodes" >"$bundle/tests.json"
	exit $failed
	;;
"xcrun swift "*) shift 2; exec "$SHOTS_COMPOSE" "$@" ;;
esac
` + shotsStandIn

// momentTests are an app's tests, where one reaches a moment through a function and one names its suite by an alias.
// The test with arguments has one case, since a second would name its pictures again.
const momentTests = `import Testing

@Suite struct Requirements {
  @Suite struct Notes {
    /* shutter.moment("no") { */
    @Test func test0101_1() async throws { try await shutter.moment("saved") }
    @Test(arguments: ["}"])
    func test0101_2(_ name: String, at place: Int = 1) async throws {
      print("\(name.map { "\($0)" }) {")
      try await shutter.moment("list")
      try await shutter.moment("open")
    }
    @Test func test0101_3() { #expect("shutter.moment(".isEmpty == false) }
  }
  @Test func test0102_1() async throws { try await shoots(.dark) }
  @Test func test0102_2() { }
  class func shoots(_ look: Look) async throws { try await shutter.moment(look.name) }
}
typealias Shared = Requirements.Notes
extension Shared {
  @Test func test0103_1() async throws { try await shutter.moment("shared") }
}
`

// momentConfig is a phone and a Mac, each of whose captures is 100 by 200.
const momentConfig = `{"project": "App.xcodeproj", "scheme": "App", "bundle": "org.example.App", "test": "AppTests/Shots",
"background": [0, 0, 1], "brand": {"keyword": "#FF0000", "keywords": {"01-day": "Day"}},
"sizes": [{"folder": "phone", "device": "Phone", "width": 100, "height": 200},
{"folder": "mac", "platform": "mac", "scheme": "MacApp", "test": "MacTests/Shots", "width": 100, "height": 200}]}`

// momentTable is what each target's tests ask for. The Mac's target has one test alone.
const momentTable = phoneTable + "MacTests/Requirements/Notes/test0101_1()|0101.1-saved\n"

// phoneTable is what the tests in the phone's target ask for.
const phoneTable = `AppTests/Requirements/Notes/test0101_1()|0101.1-saved
AppTests/Requirements/Notes/test0101_2(_:at:)|0101.2-list
AppTests/Requirements/Notes/test0101_2(_:at:)|0101.2-open
AppTests/Requirements/test0102_1()|0102.1-dark
AppTests/Requirements/Notes/test0103_1()|0103.1-shared
`

// momentApp is an app with those tests, committed, and more files in place of its own.
func momentApp(t *testing.T, more map[string]string) string {
	t.Helper()
	files := map[string]string{
		"fastlane/screenshots.json": momentConfig,
		"Tests/NotesTests.swift":    momentTests,
		".build/Other.swift":        `@Test func test0199_1() { shutter.moment("package") }`,
	}
	maps.Copy(files, more)
	app := appCheckout(t, files)
	gitIn(t, app, "init", "-q")
	gitIn(t, app, "add", "Tests", "fastlane")
	gitIn(t, app, "commit", "-q", "-m", "first")
	return app
}

// whiteScreen is a screen that is all white but for one thin line.
func whiteScreen() *image.NRGBA {
	screen := image.NewNRGBA(image.Rect(0, 0, 100, 200))
	for at := range screen.Pix {
		screen.Pix[at] = 255
	}
	for x := 20; x < 40; x++ {
		screen.SetNRGBA(x, 90, color.NRGBA{A: 255})
	}
	return screen
}

// played is what a run of capture left.
type played struct {
	out, calls string
	code       int
}

// ran names each test the run asked for, after the look it was in.
func (p played) ran() string {
	var asked []string
	for line := range strings.Lines(p.calls) {
		if test, ok := strings.CutPrefix(line, "asked "); ok {
			asked = append(asked, test)
		}
	}
	return strings.Join(asked, "")
}

// plays runs capture in the app over a white screen, where the tests ask for what the table says.
func plays(t *testing.T, app, table string, env []string, args ...string) played {
	t.Helper()
	bin := t.TempDir()
	for _, name := range []string{"xcrun", "xcodebuild", "screencapture"} {
		mustDo(t, os.WriteFile(filepath.Join(bin, name), []byte(momentStandIn), 0o755))
	}
	sims, logged := filepath.Join(bin, "sims"), filepath.Join(bin, "calls")
	mustDo(t, os.Mkdir(sims, 0o755))
	mustDo(t, os.WriteFile(logged, nil, 0o644))
	mustDo(t, os.WriteFile(filepath.Join(bin, "table"), []byte(table), 0o644))
	screen, err := os.Create(filepath.Join(bin, "screen.png"))
	mustDo(t, err)
	mustDo(t, png.Encode(screen, whiteScreen()))
	mustDo(t, screen.Close())
	env = append([]string{"PATH=" + bin + ":" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "SHOTS_LOG=" + logged, "SHOTS_SIM=" + sims,
		"SHOTS_PLAY=" + bin, "SHOTS_BOOTED=", "SHOTS_CUT_WRITE=", "SCREENSHOTS_LOCK=" + filepath.Join(bin, "lock"),
		"SCREENSHOTS_MAC_LOCK=" + filepath.Join(bin, "mac")}, env...)
	out, code := runTool(t, app, env, compiled(t, "capture"), args...)
	calls, err := os.ReadFile(logged)
	mustDo(t, err)
	return played{out, string(calls), code}
}

// framing lets a run draw its frames, with the compose tool built once.
func framing(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("xcrun"); err != nil {
		t.Skip("the compose tool draws with CoreGraphics, which only a Mac has")
	}
	compose, err := composeTool()
	mustDo(t, err)
	return "SHOTS_COMPOSE=" + compose
}

// listed is captures.json, with each entry as its fields.
type listed struct {
	Captures, Missing, Absent []map[string]string
	NeverMatched              []string
}

func readsList(t *testing.T, app, folder string) listed {
	t.Helper()
	var read listed
	mustDo(t, json.Unmarshal([]byte(readsText(t, app, folder+"/captures.json")), &read))
	return read
}

// treeOf names every file under a folder of the app, one to a line.
func treeOf(t *testing.T, app, folder string) string {
	t.Helper()
	var names []string
	mustDo(t, filepath.WalkDir(filepath.Join(app, folder), func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			name, _ := filepath.Rel(filepath.Join(app, folder), path)
			names = append(names, name)
		}
		return err
	}))
	return strings.Join(names, "\n")
}

// is fails the test unless got is want.
func is(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s is:\n%s\nwant:\n%s", name, got, want)
	}
}
