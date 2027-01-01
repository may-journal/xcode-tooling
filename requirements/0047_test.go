package requirements

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// secondConfig is a phone whose second target drives another app, beside the Mac.
var secondConfig = strings.Replace(momentConfig, `"test": "AppTests/Shots",`,
	`"test": "AppTests/Shots", "secondTarget": {"target": "NotesUITests", "scheme": "Other App"},`, 1)

// secondTests has a moment of its own, and a test of the same path as one in the first target.
const secondTests = `import Testing
@Suite struct Beside {
  @Test func test0104_1() async throws { try await shutter.moment("beside") }
}
extension Requirements.Notes {
  @Test func test0101_1() async throws { try await shutter.moment("other") }
}
`

const (
	besideTest = "NotesUITests/Beside/test0104_1()"
	sameTest   = "NotesUITests/Requirements/Notes/test0101_1()"
	// secondTable is what both of the phone's targets and the Mac's ask for.
	secondTable = momentTable + besideTest + "|0104.1-beside\n" + sameTest + "|0101.1-other\n"
)

func secondApp(t *testing.T, more map[string]string) string {
	t.Helper()
	files := map[string]string{"fastlane/screenshots.json": secondConfig, "NotesUITests/BesideTests.swift": secondTests}
	maps.Copy(files, more)
	app := momentApp(t, files)
	gitIn(t, app, "add", ".")
	gitIn(t, app, "commit", "-q", "--allow-empty", "-m", "second")
	return app
}

// ownTests are the ones of the first target, which the Mac's has too.
var ownTests = []string{"Requirements/Notes/test0101_1()", "Requirements/Notes/test0101_2(_:at:)", "Requirements/test0102_1()",
	"Requirements/Notes/test0103_1()"}

func Test0047_1(t *testing.T) {
	t.Parallel()
	app := secondApp(t, nil)
	run := plays(t, app, secondTable, nil, "all")
	sees(t, run.out, run.code, 0, "wrote 8 pictures")
	t.Run("each test in its own target", func(t *testing.T) {
		asked := strings.Split(strings.TrimSuffix(onBoth(ownTests...), "\n"), "\n")
		want := strings.Join(asked[:4], "\n") + "\nlight " + sameTest + "\nlight " + besideTest + "\n" + strings.Join(asked[4:], "\n") + "\n"
		is(t, "what ran", run.ran(), want)
		if strings.Count(run.calls, "build-for-testing -scheme Other App ") != 1 {
			t.Errorf("the second scheme was not built once:\n%s", run.calls)
		}
	})
	t.Run("one folder and one list", func(t *testing.T) {
		is(t, "the pictures", picturesIn(t, app, ".build/captures"), `mac/0101.1-saved.png
phone/0101.1-other.png
phone/0101.1-saved.png
phone/0101.2-list.png
phone/0101.2-open.png
phone/0102.1-dark.png
phone/0103.1-shared.png
phone/0104.1-beside.png`)
		if list := readsList(t, app, ".build/captures"); len(list.Captures) != 8 || len(list.NeverMatched) != 0 {
			t.Errorf("the list holds %v, and never matched %v", list.Captures, list.NeverMatched)
		}
	})
	t.Run("a Mac with no test of its own", func(t *testing.T) {
		app := secondApp(t, map[string]string{"Tests/NotesTests.swift": "struct Nothing {}"})
		run := plays(t, app, secondTable, nil, "all")
		sees(t, run.out, run.code, 0, "wrote 2 pictures", "mac: 0101.1-other in light, 0104.1-beside in light")
	})
}

// besideRelease shows a moment of the second target alone, or beside one of the first.
const besideRelease = `{"release": "1.3", "features": [
{"requirement": "0104.1", "moment": "beside", "show": ["website"]}]}`

func Test0047_2(t *testing.T) {
	t.Parallel()
	const file = "marketing/releases/1.3.json"
	both := strings.Replace(besideRelease, "\n", "\n"+`{"requirement": "0101.1", "moment": "saved", "show": ["website"]},`, 1)
	t.Run("0047.2.1 a release of both", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, map[string]string{file: both})
		run := plays(t, app, secondTable, nil, "release", "-out", "shots", file)
		sees(t, run.out, run.code, 0, "wrote 6 pictures", "mac: 0104.1-beside in light, 0104.1-beside in dark")
		is(t, "the pictures", picturesIn(t, app, "shots"), `dark/mac/0101.1-saved.png
dark/phone/0101.1-saved.png
dark/phone/0104.1-beside.png
light/mac/0101.1-saved.png
light/phone/0101.1-saved.png
light/phone/0104.1-beside.png`)
	})
	t.Run("0047.2.1 a release of the second alone", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, map[string]string{file: besideRelease})
		run := plays(t, app, secondTable, nil, "release", "-out", "shots", file)
		sees(t, run.out, run.code, 0, "wrote 2 pictures")
		is(t, "what ran", run.ran(), "light "+besideTest+"\ndark "+besideTest+"\n")
		if strings.Contains(run.calls, "-scheme App ") {
			t.Errorf("the first target ran with no test to take:\n%s", run.calls)
		}
	})
	t.Run("0047.2.2 a release at its tag", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, map[string]string{file: both})
		gitIn(t, app, "tag", "--no-sign", "1.3")
		run := plays(t, app, secondTable, nil, "tag", "1.3")
		sees(t, run.out, run.code, 0, "wrote 6 pictures")
	})
	t.Run("0047.2.2 a tag from before the second target", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, nil)
		writesText(t, app, file, strings.Replace(besideRelease, `"0104.1", "moment": "beside"`, `"0101.1", "moment": "saved"`, 1))
		gitIn(t, app, "add", "marketing")
		gitIn(t, app, "commit", "-q", "-m", "release")
		gitIn(t, app, "tag", "--no-sign", "1.3")
		config := filepath.Join(t.TempDir(), "screenshots.json")
		mustDo(t, os.WriteFile(config, []byte(secondConfig), 0o644))
		run := plays(t, app, momentTable, nil, "tag", "-config", config, "1.3")
		sees(t, run.out, run.code, 0, "wrote 4 pictures")
	})
}

func Test0047_3(t *testing.T) {
	t.Parallel()
	lacking := strings.Replace(secondTable, sameTest+"|0101.1-other\n", "", 1)
	t.Run("a path that only the first has", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, nil)
		run := plays(t, app, lacking, nil, "all")
		sees(t, run.out, run.code, 1, sameTest+" never matched")
		is(t, "the list's own", strings.Join(readsList(t, app, ".build/captures").NeverMatched, " "), sameTest)
	})
	t.Run("a failed test of the first", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, nil)
		run := plays(t, app, strings.Replace(secondTable, "AppTests/Requirements/test0102_1()|0102.1-dark", "AppTests/Requirements/test0102_1()|fails", 1), nil, "all")
		sees(t, run.out, run.code, 1, "wrote 7 pictures")
		if !strings.Contains(picturesIn(t, app, ".build/captures"), "phone/0104.1-beside.png") {
			t.Errorf("the second target did not run after the first failed:\n%s", run.calls)
		}
	})
	t.Run("a second target that does not build", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, nil)
		run := plays(t, app, secondTable, []string{"SHOTS_NO_BUILD=-scheme Other App "}, "all")
		sees(t, run.out, run.code, 1, "wrote 6 pictures", besideTest+" never matched")
	})
	t.Run("a Mac that lacks another test of the requirement", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, nil)
		run := plays(t, app, strings.Replace(secondTable, "MacTests/Requirements/Notes/test0101_1()|0101.1-saved\n", "", 1), nil, "all")
		sees(t, run.out, run.code, 1, "mac: 0101.1-other in light", "0101.1 has no picture of saved on mac")
	})
}

func Test0047_4(t *testing.T) {
	t.Parallel()
	named := `"target": "NotesUITests", "scheme": "Other App"`
	for name, test := range map[string]struct {
		config, want string
		code         int
	}{
		"no scheme":          {`"target": "NotesUITests"`, "secondTarget needs a target and a scheme", 78},
		"a folder outside":   {named + `, "folder": "../Notes"`, "which is not one in the app", 78},
		"a folder not there": {named + `, "folder": "Gone"`, "no file for the tests of NotesUITests at Gone", 66},
		"the whole app":      {named + `, "folder": "."`, "which is not one in the app", 78},
		"a folder with none": {named + `, "folder": "fastlane"`, "no Swift file in fastlane/ has a test of NotesUITests", 78},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := secondApp(t, map[string]string{"fastlane/screenshots.json": strings.Replace(secondConfig, named, test.config, 1)})
			run := plays(t, app, secondTable, nil, "all")
			sees(t, run.out, run.code, test.code, test.want)
			is(t, "what ran", run.ran(), "")
		})
	}
	t.Run("a folder of another name", func(t *testing.T) {
		t.Parallel()
		app := secondApp(t, map[string]string{"NotesUITests/BesideTests.swift": "", "Tests/Beside/BesideTests.swift": secondTests,
			"fastlane/screenshots.json": strings.Replace(secondConfig, named, named+`, "folder": "Tests/Beside"`, 1)})
		run := plays(t, app, secondTable, nil, "all")
		sees(t, run.out, run.code, 0, "wrote 8 pictures")
	})
}
