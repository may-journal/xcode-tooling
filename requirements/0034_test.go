package requirements

import (
	"fmt"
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

// storedForms are properties that a test, a helper or a type can follow. The last ones hold a closure.
var storedForms = []string{
	"let count: Int", "var count: Int?", "let count = 1", "let count: Int = 1", `private static let branch = "3 photos"`,
	"let kind = Kind.init", "let kind: Kind = .init(1)", "let (first, last) = (1, 2)", "@State private var count = [1]",
	"let count = { 1 }", "let count: @MainActor () -> Int = { 1 }", "let count = [1].map({ $0 })",
}

// storedTests has a suite for each form, where the form comes before each kind of declaration.
func storedTests() (source string, paths []string) {
	for at, form := range storedForms {
		source += strings.NewReplacer("FORM", form, "00", fmt.Sprintf("%02d", at)).Replace(`@Suite struct Suite00 {
  FORM
  @Test(arguments: [1]) func test0300_1(_ row: Int) async throws { try await shutter.moment("day") }
  FORM
  func shoots00(_ test: String) async throws { try await shutter.moment("day", test: test) }
  FORM
  @Test func test0300_2() async throws { try await shoots00(#function) }
  FORM
  @MainActor @Test(.tags(.day), arguments: [1]) private func test0300_3(at row: Int) async throws { try await shutter.moment("day") }
  FORM
  struct Inner {
    FORM
    @Test func test0300_4() async throws { try await shutter.moment("day") }
  }
}
`)
		suite, number := fmt.Sprintf("Suite%02d/", at), fmt.Sprintf("test03%02d_", at)
		paths = append(paths, suite+number+"1(_:)", suite+number+"2()", suite+number+"3(at:)", suite+"Inner/"+number+"4()")
	}
	return source, paths
}

func Test0034_1(t *testing.T) {
	t.Parallel()
	t.Run("after a stored property", func(t *testing.T) {
		t.Parallel()
		source, paths := storedTests()
		run := plays(t, momentApp(t, map[string]string{"Tests/NotesTests.swift": source}), "", nil, "all")
		is(t, "what ran", run.ran(), onBoth(paths...))
	})
	run := plays(t, momentApp(t, map[string]string{"Tests/NotesTests.swift": formTests}), "", nil, "all")
	is(t, "what ran", run.ran(), onBoth("Forms/test0201_1()", "Forms/test0201_2()", "Forms/test0201_3()",
		"Forms/test0201_4()", "Forms/test0201_5Dark()", "Forms/`test0201_6 opens, and shuts`()", "Forms/test0201_7()"))
	t.Run("an app with a moment of its own", func(t *testing.T) {
		t.Parallel()
		run := plays(t, momentApp(t, map[string]string{"src/Words.swift": ownMoment, "Shared/Posed.swift": posedMoment,
			"Tests/NotesTests.swift": testsBeside}), "", nil, "all")
		is(t, "what ran", run.ran(), onBoth("Own/test0203_2()"))
	})
}

// ownMoment is an app's own code, where a moment is a time in words.
const ownMoment = `struct Words {
  func moment(_ hour: Int) -> String { "at \(hour)" }
  var line: String { moment(1) }
}
`

// posedMoment is a helper in a folder that has no test.
const posedMoment = `import UITestingLibraryPictures
func posed(_ test: String) async throws { try await shutter.moment("posed", test: test) }
`

// testsBeside has a test of the app's own moment, and one that takes a picture.
const testsBeside = `import Testing

@Suite struct Own {
  @Test func test0203_1() { #expect(Words().line == "at 1") }
  @Test func test0203_2() async throws { try await posed(#function) }
}
`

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

func Test0034_4(t *testing.T) {
	t.Parallel()
	const phone, mac = "AppTests/Requirements/Notes/test0101_1()", "MacTests/Requirements/Notes/test0101_1()"
	lacking := strings.ReplaceAll(strings.ReplaceAll(momentTable, phone+"|0101.1-saved\n", ""), mac+"|0101.1-saved\n", mac+"|MAC\n")
	t.Run("0034.4.1 on no device", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, nil)
		run := plays(t, app, strings.Replace(lacking, mac+"|MAC\n", "MacTests/Requirements/Notes/test0101_2(_:at:)|0101.2-list\n", 1), nil, "all")
		sees(t, run.out, run.code, 1, "Requirements/Notes/test0101_1() never matched")
		is(t, "the list's own", strings.Join(readsList(t, app, ".build/captures").NeverMatched, " "), "Requirements/Notes/test0101_1()")
	})
	t.Run("0034.4.2 on one device", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, nil)
		run := plays(t, app, strings.Replace(lacking, "MAC", "0101.1-saved", 1), nil, "all")
		sees(t, run.out, run.code, 0, "0101.1 has no picture of saved on phone")
		if left := readsList(t, app, ".build/captures").NeverMatched; len(left) != 0 {
			t.Errorf("%v never matched, though the Mac ran each", left)
		}
	})
	t.Run("0034.4.2 under one of its two names", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, map[string]string{"Tests/NotesTests.swift": `typealias Shared = PhoneSuite
extension Shared { @Test func test0101_1() async throws { try await shutter.moment("saved") } }
@Test func test0101_2() async throws { try await shutter.moment("open") }`, "Tests/Mac.swift": "typealias Shared = MacSuite"})
		run := plays(t, app, "AppTests/PhoneSuite/test0101_1()|0101.1-saved\nMacTests/test0101_2()|0101.2-open\n", nil, "all")
		sees(t, run.out, run.code, 0, "wrote 2 pictures")
	})
	t.Run("0034.4.3 a moment in a function alone", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, nil)
		run := plays(t, app, strings.ReplaceAll(momentTable, "AppTests/Requirements/test0102_1()|0102.1-dark\n", ""), nil, "all")
		sees(t, run.out, run.code, 1, "Requirements/test0102_1() never matched")
	})
	t.Run("0034.4.4 an XCTest", func(t *testing.T) {
		t.Parallel()
		old := `final class Old: XCTestCase { func test0101_1() async throws { try await shutter.moment("saved") } }`
		app := momentApp(t, map[string]string{"Tests/NotesTests.swift": old})
		run := plays(t, app, "AppTests/Old/test0101_1|0101.1-saved\nMacTests/Old/test0101_1|0101.1-saved\n", nil, "all")
		sees(t, run.out, run.code, 0, "wrote 2 pictures")
	})
}
