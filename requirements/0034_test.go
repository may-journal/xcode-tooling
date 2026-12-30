package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// formTests reach a moment in each way that Swift has, and Others has a test for each way that only looks like one.
const formTests = `import Testing

@Suite struct Forms {
  let (first, last) = (1, 2)
  var drawer: Void { get async throws { try await shutter.moment("drawer") } }
  let sheet = { (test: String) async throws in try await shutter.moment("sheet", test: test) }
  func pictured(_ test: String = #function, _ steps: () -> Void) async throws { try await shutter.moment("pictured", test: test) }
  func render(_ test: String) async throws { try await shutter.moment("render", test: test) }
  struct Poser { init(_ test: String) async throws { try await shutter.moment("poser", test: test) } }
  @Test func test0201_1() async throws { try await pictured { } }
  @Test func test0201_2() async throws { try await drawer }
  @Test func test0201_3() async throws { try await sheet(#function) }
  @Test func test0201_4() async throws { _ = try await Poser(#function) }
  @Test func test0201_5Dark() async throws { try await shutter.moment("open") }
  @Test func ` + "`test0201_6 opens, and shuts`" + `() async throws { try await shutter.moment("open") }
  @Test func test0201_7() async throws { try await self.render(#function) }
}
@Suite struct Others {
  let count = 1
  func render() { }
  @Test func test0202_1() { render() }
  @Test func test0202_2() { let moment = count; self.render(); print(moment) }
}
`

func Test0034_1(t *testing.T) {
	t.Parallel()
	run := plays(t, momentApp(t, map[string]string{"Tests/NotesTests.swift": formTests}), "", nil, "all")
	is(t, "what ran", run.ran(), onBoth("Forms/test0201_1()", "Forms/test0201_2()", "Forms/test0201_3()",
		"Forms/test0201_4()", "Forms/test0201_5Dark()", "Forms/`test0201_6 opens, and shuts`()", "Forms/test0201_7()"))
}

func Test0034_2(t *testing.T) {
	t.Parallel()
	spaced := strings.NewReplacer("AppTests/", "App Tests/", "MacTests/", "Mac Tests/")
	t.Run("0034.2.1 named moments", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, map[string]string{"fastlane/screenshots.json": spaced.Replace(momentConfig)})
		run := plays(t, app, spaced.Replace(momentTable), nil, "all")
		sees(t, run.out, run.code, 0, "wrote 6 pictures")
	})
	t.Run("0034.2.2 numbered frames", func(t *testing.T) {
		t.Parallel()
		for _, place := range []string{`"device": "Phone"`, `"platform": "mac"`} {
			config := strings.NewReplacer("Tests/Shots", "My Tests/Shots", `"device": "Phone"`, place).Replace(screenshotConfig)
			app := appCheckout(t, map[string]string{"fastlane/screenshots.json": config, "docs/requirements/0001-shots.md": screenshotDoc})
			bin := t.TempDir()
			mustDo(t, os.WriteFile(filepath.Join(bin, "xcodebuild"), []byte(oneTarget), 0o755))
			out, code, calls := shotsCapture(t, app, "SHOTS_BOOTED=", "SHOTS_TEST_EXIT=0", "SHOTS_TOOLS="+bin)
			sees(t, out, code, 0)
			if strings.Count(calls, "one [-only-testing:My Tests/Shots]") != 1 {
				t.Errorf("with %s, xcodebuild was not asked for the target by its whole name:\n%s", place, calls)
			}
		}
	})
}

// oneTarget is an xcodebuild that notes each test it is asked for as one word.
const oneTarget = `#!/bin/sh
for word in "$@"; do
	case $word in -only-testing:*) echo "one [$word]" >>"$SHOTS_LOG" ;; esac
done
`

func Test0034_3(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	run := plays(t, app, momentTable+"AppTests/Requirements/test0102_1()|0102.1-dark\n", nil, "all")
	sees(t, run.out, run.code, 1, "wrote 6 pictures")
}
