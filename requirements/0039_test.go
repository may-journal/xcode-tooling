package requirements

import (
	"maps"
	"os"
	"strings"
	"testing"
)

// shippedTable is what the capture test in each target asks for, where the Mac's has one frame less.
const shippedTable = "AppTests/Shots|1\nAppTests/Shots|2\nMacTests/Shots|1\n"

// shippedApp is an app whose release has a tag with these files, and whose tests, config and release file have all
// changed since.
func shippedApp(t *testing.T, tag string, files map[string]string) string {
	t.Helper()
	app := momentApp(t, nil)
	commits := func(files map[string]string) {
		for name, body := range files {
			writesText(t, app, name, body)
		}
		gitIn(t, app, "add", "Tests", "fastlane", "marketing")
		gitIn(t, app, "commit", "-q", "-m", "next")
	}
	first := map[string]string{"marketing/words.txt": "words"}
	maps.Copy(first, files)
	commits(first)
	gitIn(t, app, "-c", "tag.gpgsign=false", "tag", "-a", "-m", "release", tag)
	commits(map[string]string{"Tests/NotesTests.swift": "struct Gone {}", "fastlane/screenshots.json": `{"sizes": []}`,
		"marketing/releases/1.3.json": `{"release": "1.3", "features": []}`})
	return app
}

// tagged runs capture tag over the app, and wants no checkout left in the folder it had for its own.
func tagged(t *testing.T, app, table string, args ...string) played {
	t.Helper()
	own := t.TempDir()
	run := plays(t, app, table, []string{"TMPDIR=" + own}, append([]string{"tag"}, args...)...)
	left, err := os.ReadDir(own)
	mustDo(t, err)
	if len(left) > 0 {
		t.Errorf("the run left %v behind", left)
	}
	return run
}

// commitsIn names each commit that a list has pictures of, once.
func commitsIn(shots []map[string]string) string {
	seen := map[string]bool{}
	var commits []string
	for _, one := range shots {
		if !seen[one["commit"]] {
			seen[one["commit"]] = true
			commits = append(commits, one["commit"])
		}
	}
	return strings.Join(commits, " ")
}

func Test0039_1(t *testing.T) {
	t.Parallel()
	app := shippedApp(t, "v1.3", map[string]string{"marketing/releases/1.3.json": releaseFile})
	writesText(t, app, ".build/captures/phone/0101.1-saved.png", "a current capture")
	writesText(t, app, ".build/screenshots/phone.light/1.png", "a current capture")
	writesText(t, app, "Tests/NotesTests.swift", "struct Unsaved {}")
	status, branches := gitOut(t, app, "status", "--porcelain"), gitOut(t, app, "worktree", "list")
	run := tagged(t, app, releaseTable, "1.3")
	sees(t, run.out, run.code, 0, "wrote 8 pictures")
	is(t, "the pictures", picturesIn(t, app, ".build/tags/1.3"), `dark/mac/0101.1-saved.png
dark/mac/0101.2-open.png
dark/phone/0101.1-saved.png
dark/phone/0101.2-open.png
light/mac/0101.1-saved.png
light/mac/0101.2-open.png
light/phone/0101.1-saved.png
light/phone/0101.2-open.png`)
	is(t, "the commit", commitsIn(readsList(t, app, ".build/tags/1.3").Captures), strings.TrimSpace(gitOut(t, app, "rev-parse", "v1.3^{commit}")))
	is(t, "what git would add", gitOut(t, app, "status", "--porcelain"), status)
	is(t, "the app's checkouts", gitOut(t, app, "worktree", "list"), branches)
	is(t, "the current captures", treeOf(t, app, ".build/captures")+" "+treeOf(t, app, ".build/screenshots"), "phone/0101.1-saved.png phone.light/1.png")
}

func Test0039_2(t *testing.T) {
	t.Parallel()
	app := shippedApp(t, "1.0.0", nil)
	const pictures = `dark/mac/1.png
dark/phone/1.png
dark/phone/2.png
light/mac/1.png
light/phone/1.png
light/phone/2.png`
	t.Run("0039.2.1 the test it shipped with", func(t *testing.T) {
		run := tagged(t, app, shippedTable, "1.0.0")
		sees(t, run.out, run.code, 0, "1.0.0 has no marketing/releases/1.0.0.json, so the capture test it shipped with runs", "wrote 6 pictures",
			"mac: 2 in light, 2 in dark")
		is(t, "what ran", run.ran(), "light AppTests/Shots\ndark AppTests/Shots\nlight MacTests/Shots\ndark MacTests/Shots\n")
		is(t, "the pictures", picturesIn(t, app, ".build/tags/1.0.0"), pictures)
		first := readsList(t, app, ".build/tags/1.0.0").Captures[0]
		want := map[string]string{"requirement": "", "moment": "1", "device": "phone", "look": "light", "picture": "light/phone/1.png",
			"places": "light/phone/1.json", "commit": strings.TrimSpace(gitOut(t, app, "rev-parse", "1.0.0^{commit}"))}
		if !sameFields(first, want) {
			t.Errorf("the list starts with %v, want %v", first, want)
		}
	})
	t.Run("0039.2.1 with a test that was off", func(t *testing.T) {
		config := strings.Replace(momentConfig, "MacTests/Shots", `MacTests/Shots\nMacTests/Later`, 1)
		app := shippedApp(t, "1.0.0", map[string]string{"fastlane/screenshots.json": config})
		run := tagged(t, app, shippedTable+"MacTests/Later|is off\n", "1.0.0")
		sees(t, run.out, run.code, 0, "mac: 2 in light, 2 in dark")
	})
	t.Run("0039.2.2 another frame in a second run", func(t *testing.T) {
		run := tagged(t, app, strings.ReplaceAll(shippedTable, "|2", "|3"), "v1.0.0")
		sees(t, run.out, run.code, 0)
		is(t, "the pictures", picturesIn(t, app, ".build/tags/1.0.0"), strings.ReplaceAll(pictures, "2.png", "3.png"))
	})
}

func Test0039_3(t *testing.T) {
	t.Parallel()
	app := shippedApp(t, "1.0.0", nil)
	for version, want := range map[string]string{"1.0": "1.0 has no tag here", "v2.0": "2.0 has no tag here", "1.*": "tag needs the version"} {
		run := tagged(t, app, shippedTable, version)
		code := 66
		if strings.HasPrefix(want, "tag needs") {
			code = 64
		}
		sees(t, run.out, run.code, code, want)
		is(t, "what the run called", run.calls, "")
	}
	is(t, "the pictures", treeOf(t, app, ".build"), "Other.swift")
}

func Test0039_4(t *testing.T) {
	t.Parallel()
	app := shippedApp(t, "1.0.0", nil)
	run := tagged(t, app, shippedTable+"MacTests/Shots|fails\n", "1.0.0")
	sees(t, run.out, run.code, 1, "the release has no picture of 2 on mac, in light", "the release has no picture of 2 on mac, in dark")
	is(t, "the devices with a picture", strings.Join(devicesIn(t, app, ".build/tags/1.0.0"), " "), "mac phone")
	none := tagged(t, app, "AppTests/Shots|1\n", "1.0.0")
	sees(t, none.out, none.code, 1, "no picture of any on mac")
	filed := shippedApp(t, "1.3", map[string]string{"marketing/releases/1.3.json": releaseFile})
	part := tagged(t, filed, momentTable, "1.3")
	sees(t, part.out, part.code, 1, "0101.2 has no picture of open on mac, in light", "0101.2 has no picture of open on mac, in dark")
	is(t, "the devices with a picture of a release with a file", strings.Join(devicesIn(t, filed, ".build/tags/1.3"), " "), "mac phone")
}
