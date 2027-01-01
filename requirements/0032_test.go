package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// morePlaces is momentConfig with a device that never boots ahead of the phone, and a second Mac behind the first.
var morePlaces = strings.NewReplacer(
	`"sizes": [`, `"sizes": [{"folder": "broken", "device": "Broken"}, `,
	`"height": 200}]`, `"height": 200}, {"folder": "wide", "platform": "mac", "test": "WideTests/Shots"}]`,
).Replace(momentConfig)

func Test0032_1(t *testing.T) {
	t.Parallel()
	wide := "WideTests/Requirements/Notes/test0101_1()|0101.1-saved\n"
	failed := func(test string) string { return test + "/Requirements/Notes/test0101_2(_:at:)|fails\n" }
	for name, test := range map[string]struct{ table, want string }{
		"0032.1.1 a device that never boots": {momentTable + wide, "mac phone wide"},
		"0032.1.2 a failed phone":            {failed("AppTests") + momentTable + wide, "mac phone wide"},
		"0032.1.3 a failed Mac":              {failed("MacTests") + momentTable + wide, "mac phone wide"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := momentApp(t, map[string]string{"fastlane/screenshots.json": morePlaces})
			run := plays(t, app, test.table, nil, "all")
			sees(t, run.out, run.code, 1, "0101.1 has no picture of saved on broken", "any on broken")
			is(t, "the devices with a picture", strings.Join(devicesIn(t, app, ".build/captures"), " "), test.want)
		})
	}
}

func Test0032_5(t *testing.T) {
	t.Parallel()
	config := strings.Replace(screenshotConfig, `"height": 20}]`, `"height": 20}, {"folder": "mac", "platform": "mac", "width": 10, "height": 20}]`, 1)
	app := appCheckout(t, map[string]string{"fastlane/screenshots.json": config, "docs/requirements/0001-shots.md": screenshotDoc})
	out, code, calls := shotsCapture(t, app, "SHOTS_BOOTED=", "SHOTS_TEST_EXIT=65")
	sees(t, out, code, 1)
	if strings.Contains(calls, "platform=macOS") {
		t.Errorf("a run over numbered frames went on past its failed phone:\n%s", calls)
	}
}

// devicesIn names each device that a list has a picture of, in order.
func devicesIn(t *testing.T, app, folder string) []string {
	t.Helper()
	var devices []string
	for _, one := range readsList(t, app, folder).Captures {
		devices = append(devices, one["device"])
	}
	slices.Sort(devices)
	return slices.Compact(devices)
}

func Test0032_2(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	first := plays(t, app, momentTable, nil, "all")
	sees(t, first.out, first.code, 0)
	pictures, list := treeOf(t, app, ".build/captures"), readsText(t, app, ".build/captures/captures.json")
	t.Run("0032.2.1 no build at all", func(t *testing.T) {
		run := plays(t, app, momentTable, []string{"SHOTS_NO_BUILD=platform"}, "all")
		sees(t, run.out, run.code, 1, "0101.1 has no picture of saved on phone", "0101.1 has no picture of saved on mac")
		is(t, "the folder", treeOf(t, app, ".build/captures"), pictures)
		is(t, "the list", readsText(t, app, ".build/captures/captures.json"), list)
	})
	t.Run("0032.2.2 no build for the Mac", func(t *testing.T) {
		was := readsList(t, app, ".build/captures").Captures
		gitIn(t, app, "commit", "-q", "--allow-empty", "-m", "second")
		run := plays(t, app, momentTable, []string{"SHOTS_NO_BUILD=platform=macOS"}, "all")
		sees(t, run.out, run.code, 1, "any on mac")
		is(t, "the folder", treeOf(t, app, ".build/captures"), pictures)
		now := readsList(t, app, ".build/captures").Captures
		if len(now) != len(was) || !sameFields(now[len(now)-1], was[len(was)-1]) || now[0]["commit"] == was[0]["commit"] {
			t.Errorf("the list holds %v, want new phone pictures and the Mac's from %v", now, was)
		}
	})
}

func Test0032_3(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ out, file, body string }{
		"the app's docs":        {"docs", "docs/guide.md", "words"},
		"pictures by hand":      {"site", "site/phone/0101.1-saved.png", "a picture"},
		"its own ignore file":   {"site", "site/.gitignore", "*.log\n"},
		"the script's folder":   {".build/screenshots/mine", ".build/other", ""},
		"around that folder":    {".build", ".build/other", ""},
		"a file, and no folder": {"site", "site", "words"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := momentApp(t, map[string]string{test.file: test.body})
			top, _, _ := strings.Cut(test.out, "/")
			before := treeOf(t, app, top)
			run := plays(t, app, momentTable, nil, "all", "-out", test.out)
			sees(t, run.out, run.code, 64, "-out is "+test.out)
			is(t, "the folder", treeOf(t, app, top), before)
			is(t, "the file", readsText(t, app, test.file), test.body)
		})
	}
	t.Run("a file beside the last run's", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, nil)
		first := plays(t, app, momentTable, nil, "all", "-out", "shots")
		sees(t, first.out, first.code, 0)
		again := plays(t, app, momentTable, nil, "all", "-out", "shots")
		sees(t, again.out, again.code, 0)
		writesText(t, app, "shots/notes.md", "words")
		run := plays(t, app, momentTable, nil, "all", "-out", "shots")
		sees(t, run.out, run.code, 64, "shots/notes.md")
	})
}

func Test0032_4(t *testing.T) {
	t.Parallel()
	for name, lock := range map[string]string{"the same lock": "", "another lock": "SCREENSHOTS_LOCK=$SHOTS_PLAY/other "} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			website := strings.Replace(releaseFile, `"store", `, "", 1)
			app := momentApp(t, map[string]string{"fastlane/screenshots.json": foldedConfig, "marketing/releases/1.3.json": website})
			beside := "SHOTS_CAPTURE=SHOTS_CAPTURE=true " + lock + compiled(t, "capture") + " release marketing/releases/1.3.json"
			table := "AppTests/Requirements/Notes/test0101_1()|captures\n" + momentTable
			run := plays(t, app, table, []string{beside}, "all")
			sees(t, run.out, run.code, 0, "wrote 11 pictures")
			if !strings.Contains(run.calls, "beside 75\n") {
				t.Errorf("the second run did not stop with 75:\n%s", run.calls)
			}
			if strings.Contains(run.calls, "asked dark") || strings.Count(run.calls, "AppTests/Requirements/test0102_1()") != 2 {
				t.Errorf("the second run changed what the first one runs:\n%s", run.ran())
			}
		})
	}
}

// sandboxNote is the file in which macOS notes whose sandbox a folder is.
const sandboxNote = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict><key>MCMMetadataIdentifier</key><string>BUNDLE</string></dict></plist>
`

func Test0032_6(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("plutil"); err != nil {
		t.Skip("the note in a sandbox is read with plutil, which only a Mac has")
	}
	home := t.TempDir()
	for folder, bundle := range map[string]string{"1": "org.example.Other", "2": "org.example.App"} {
		writesText(t, home, "Library/Containers/00000000-0000-4000-8000-00000000000"+folder+"/.com.apple.containermanagerd.metadata.plist",
			strings.Replace(sandboxNote, "BUNDLE", bundle, 1))
	}
	run := plays(t, momentApp(t, nil), momentTable, []string{"HOME=" + home}, "all")
	sees(t, run.out, run.code, 0, "wrote 6 pictures")
	if _, err := os.Stat(filepath.Join(home, "Library/Containers/org.example.App")); err == nil {
		t.Error("the run made a folder in the app's name, where no app on this Mac can write")
	}
}
