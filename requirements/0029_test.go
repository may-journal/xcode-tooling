package requirements

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func Test0029_1(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	run := plays(t, app, momentTable, nil, "all", "-out", "shots")
	sees(t, run.out, run.code, 0, "wrote 6 pictures in shots", "0101.2 has no picture of open on mac")
	is(t, "the folder", treeOf(t, app, "shots"), `.gitignore
captures.json
mac/0101.1-saved.json
mac/0101.1-saved.png
phone/0101.1-saved.json
phone/0101.1-saved.png
phone/0101.2-list.json
phone/0101.2-list.png
phone/0101.2-open.json
phone/0101.2-open.png
phone/0102.1-dark.json
phone/0102.1-dark.png
phone/0103.1-shared.json
phone/0103.1-shared.png`)
	list := readsList(t, app, "shots")
	commit := strings.TrimSpace(gitOut(t, app, "rev-parse", "HEAD"))
	want := map[string]string{"requirement": "0101.1", "moment": "saved", "device": "phone", "look": "light", "commit": commit,
		"picture": "phone/0101.1-saved.png", "places": "phone/0101.1-saved.json"}
	if len(list.Captures) != 6 || !sameFields(list.Captures[0], want) {
		t.Errorf("the list holds %v, want six that start with %v", list.Captures, want)
	}
	is(t, "what git would add", gitOut(t, app, "status", "--porcelain", "--untracked-files=all", "--", "shots", ".build"), "?? .build/Other.swift\n")
}

func sameFields(got, want map[string]string) bool {
	if len(got) != len(want) {
		return false
	}
	for key, value := range want {
		if got[key] != value {
			return false
		}
	}
	return true
}

func Test0029_2(t *testing.T) {
	t.Parallel()
	run := plays(t, momentApp(t, nil), momentTable, nil, "all")
	sees(t, run.out, run.code, 0)
	is(t, "what ran", run.ran(), onBoth("Requirements/Notes/test0101_1()", "Requirements/Notes/test0101_2(_:at:)",
		"Requirements/test0102_1()", "Requirements/Notes/test0103_1()"))
}

// onBoth is what a light run asks of the phone's target and then of the Mac's.
func onBoth(tests ...string) string {
	asked := ""
	for _, target := range []string{"AppTests/", "MacTests/"} {
		for _, test := range tests {
			asked += "light " + target + test + "\n"
		}
	}
	return asked
}

func Test0029_3(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	run := plays(t, app, momentTable, nil, "all")
	sees(t, run.out, run.code, 0)
	raw := readsText(t, app, ".build/screenshots/phone.light/0101.1-saved.png")
	is(t, "the picture", readsText(t, app, ".build/captures/phone/0101.1-saved.png"), raw)
	if strings.Contains(run.calls, "xcrun swift") {
		t.Errorf("a bare run framed its pictures:\n%s", run.calls)
	}
}

func Test0029_4(t *testing.T) {
	t.Parallel()
	config := strings.Replace(momentConfig, `"height": 200}`, `"height": 200, "screen": {"width": 50, "height": 100}}`, 1)
	app := momentApp(t, map[string]string{"fastlane/screenshots.json": config})
	run := plays(t, app, momentTable, nil, "all")
	sees(t, run.out, run.code, 0)
	size, err := pictureSize(filepath.Join(app, ".build/captures/phone/0101.1-saved.png"))
	mustDo(t, err)
	if size.X != 50 || size.Y != 100 {
		t.Errorf("the picture is %v, want 50 by 100", size)
	}
	want := `{"parts":[{"height":0.4,"label":"Save","width":1,"x":0.5,"y":0.2}],"taps":[{"action":"tap"}]}`
	is(t, "the places", squeezed(t, readsText(t, app, ".build/captures/phone/0101.1-saved.json")), want)
}

// squeezed is some JSON with no spaces between its parts.
func squeezed(t *testing.T, body string) string {
	t.Helper()
	var out bytes.Buffer
	mustDo(t, json.Compact(&out, []byte(body)))
	return out.String()
}

func Test0029_5(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	table := strings.Replace(momentTable, "test0101_2(_:at:)|0101.2-list", "test0101_2(_:at:)|fails", 1)
	run := plays(t, app, table, nil, "all")
	sees(t, run.out, run.code, 1, "no picture of 0101.2-list")
	is(t, "the pictures that arrived", picturesIn(t, app, ".build/captures"), `mac/0101.1-saved.png
phone/0101.1-saved.png
phone/0101.2-open.png
phone/0102.1-dark.png
phone/0103.1-shared.png`)
	want := map[string]string{"requirement": "0101.2", "moment": "list", "device": "phone", "look": "light"}
	if list := readsList(t, app, ".build/captures"); len(list.Missing) != 4 || !sameFields(list.Missing[0], want) {
		t.Errorf("the list misses %v, want four that start with %v", list.Missing, want)
	}
}

func Test0029_6(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	for name, test := range map[string]struct {
		args []string
		want string
	}{
		"a word":          {[]string{"some"}, "some is no command"},
		"no word":         {nil, "capture release [flags] <file>"},
		"a flag":          {[]string{"all", "-size"}, "-size"},
		"another word":    {[]string{"all", "phone"}, "all takes no phone"},
		"no file":         {[]string{"release"}, "release needs a release file"},
		"the app's root":  {[]string{"all", "-out", "."}, "holds the app itself"},
		"a folder around": {[]string{"all", "-out", ".."}, "holds the app itself"},
	} {
		t.Run(name, func(t *testing.T) {
			out, code := runTool(t, app, nil, compiled(t, "capture"), test.args...)
			sees(t, out, code, 64, test.want)
		})
	}
}

func Test0029_7(t *testing.T) {
	t.Parallel()
	app := momentApp(t, map[string]string{".build/captures/.gitignore": "*\n", ".build/captures/phone/0101.1-saved.png": "the last run's"})
	run := plays(t, app, momentTable, []string{"SHOTS_BOOTED=1"}, "all")
	sees(t, run.out, run.code, 75, "1 simulators are booted")
	is(t, "the last run's picture", readsText(t, app, ".build/captures/phone/0101.1-saved.png"), "the last run's")
}
