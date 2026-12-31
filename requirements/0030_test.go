package requirements

import (
	"fmt"
	"image"
	_ "image/jpeg" // reads a framed picture
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// releaseFile shows one feature in the store and one on the website.
const releaseFile = `{"release": "1.3", "features": [
{"requirement": "0101.2", "moment": "open", "headline": "Open, and read.", "show": ["store", "website"], "closeUps": ["Save"]},
{"requirement": "0101.1", "moment": "saved", "show": ["website"]}]}`

// releaseTable is what the tests ask for when the Mac's target has every one of them too.
var releaseTable = phoneTable + strings.ReplaceAll(phoneTable, "AppTests/", "MacTests/")

func releasedApp(t *testing.T, file string) string {
	t.Helper()
	return momentApp(t, map[string]string{"marketing/releases/1.3.json": file})
}

func releases(t *testing.T, app, table string, env ...string) played {
	t.Helper()
	return plays(t, app, table, env, "release", "marketing/releases/1.3.json")
}

// pictureSize is how many pixels a PNG or JPG is across and down.
func pictureSize(path string) (image.Point, error) {
	file, err := os.Open(path)
	if err != nil {
		return image.Point{}, err
	}
	defer file.Close()
	read, _, err := image.DecodeConfig(file)
	return image.Pt(read.Width, read.Height), err
}

func Test0030_1(t *testing.T) {
	t.Parallel()
	app := releasedApp(t, strings.Replace(releaseFile, `"store", `, "", 1))
	run := releases(t, app, releaseTable)
	sees(t, run.out, run.code, 0, "wrote 8 pictures in .build/releases/1.3")
	want := ""
	for _, place := range []string{"light AppTests", "dark AppTests", "light MacTests", "dark MacTests"} {
		want += place + "/Requirements/Notes/test0101_2(_:at:)\n" + place + "/Requirements/Notes/test0101_1()\n"
	}
	is(t, "what ran", run.ran(), want)
	for _, look := range []string{"light", "dark"} {
		if strings.Count(run.calls, "appearance "+look) != 1 {
			t.Errorf("want one %s simulator:\n%s", look, run.calls)
		}
	}
	is(t, "the pictures", picturesIn(t, app, ".build/releases/1.3"), `dark/mac/0101.1-saved.png
dark/mac/0101.2-open.png
dark/phone/0101.1-saved.png
dark/phone/0101.2-open.png
light/mac/0101.1-saved.png
light/mac/0101.2-open.png
light/phone/0101.1-saved.png
light/phone/0101.2-open.png`)
	list := readsList(t, app, ".build/releases/1.3")
	is(t, "the size of the list", fmt.Sprint(len(list.Captures), len(list.Missing)), "8 0")
}

// picturesIn names every bare picture of a release, one to a line.
func picturesIn(t *testing.T, app, folder string) string {
	t.Helper()
	names := slices.DeleteFunc(strings.Split(treeOf(t, app, folder), "\n"), func(name string) bool {
		return strings.HasPrefix(name, "frames/") || !strings.HasSuffix(name, ".png")
	})
	return strings.Join(names, "\n")
}

func Test0030_2(t *testing.T) {
	t.Parallel()
	app := releasedApp(t, releaseFile)
	run := releases(t, app, releaseTable, framing(t))
	sees(t, run.out, run.code, 0, "2 framed pictures in marketing/releases/1.3")
	is(t, "the release's folder", treeOf(t, app, "marketing/releases/1.3"), "mac/01-0101.2-open.jpg\nphone/01-0101.2-open.jpg")
	picture := filepath.Join(app, "marketing/releases/1.3/phone/01-0101.2-open.jpg")
	size, err := pictureSize(picture)
	mustDo(t, err)
	if size != image.Pt(100, 200) {
		t.Errorf("the framed picture is %v, want 100 by 200", size)
	}
	file, err := os.Open(picture)
	mustDo(t, err)
	defer file.Close()
	drawn, _, err := image.Decode(file)
	mustDo(t, err)
	red, _, blue, _ := drawn.At(2, 2).RGBA()
	if red > 0x3000 || blue < 0xC000 {
		t.Errorf("the corner is %v, want the config's blue behind the headline", drawn.At(2, 2))
	}
	is(t, "the frames the compose tool had", readsText(t, app, ".build/releases/1.3/frames/frames.tsv"), "0101.2-open\t01-0101.2-open\tOpen, and read.\n")
	is(t, "what git would add", gitOut(t, app, "status", "--porcelain", "--untracked-files=all", "--", ".build"), "?? .build/Other.swift\n")
}

func Test0030_3(t *testing.T) {
	t.Parallel()
	app := releasedApp(t, strings.Replace(releaseFile, `"show": ["website"]`, `"headline": "Saved.", "show": ["store"]`, 1))
	first := releases(t, app, releaseTable, framing(t))
	sees(t, first.out, first.code, 0, "4 framed pictures")
	const kept = "marketing/releases/1.3/phone/01-0101.2-open.jpg"
	writesText(t, app, "marketing/releases/1.3/tablet/01-0101.2-open.jpg", "from a size the config had")
	writesText(t, app, "marketing/releases/1.3/tablet/notes.txt", "words")
	before, err := os.Stat(filepath.Join(app, kept))
	mustDo(t, err)
	writesText(t, app, "marketing/releases/1.3.json", releaseFile)
	mustDo(t, os.RemoveAll(filepath.Join(app, ".build")))
	second := releases(t, app, releaseTable, framing(t))
	sees(t, second.out, second.code, 0, "2 framed pictures")
	after, err := os.Stat(filepath.Join(app, kept))
	mustDo(t, err)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Error("a picture that shows the same was written again")
	}
	is(t, "the release's folder", treeOf(t, app, "marketing/releases/1.3"), "mac/01-0101.2-open.jpg\nphone/01-0101.2-open.jpg\ntablet/notes.txt")
	changed := strings.Replace(releaseFile, "Open, and read.", "WWWWWWWW", 1)
	writesText(t, app, "marketing/releases/1.3.json", changed)
	third := releases(t, app, releaseTable, framing(t))
	sees(t, third.out, third.code, 0)
	last, err := os.Stat(filepath.Join(app, kept))
	mustDo(t, err)
	if last.ModTime().Equal(before.ModTime()) {
		t.Error("a picture with a new headline was not written")
	}
}

func Test0030_4(t *testing.T) {
	t.Parallel()
	app := releasedApp(t, releaseFile)
	run := releases(t, app, momentTable)
	sees(t, run.out, run.code, 1, "0101.2 has no picture of open on mac, in light", "0101.2 has no picture of open on mac, in dark")
	if strings.Contains(run.out, "on phone") {
		t.Errorf("the run named a picture that arrived:\n%s", run.out)
	}
	is(t, "the releases", treeOf(t, app, "marketing/releases"), "1.3.json")
}

func Test0030_5(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		file string
		want []string
	}{
		"no test": {`{"release": "1.3", "features": [{"requirement": "0109.1", "moment": "open", "show": ["website"]},
{"requirement": "0101.1", "moment": "shut", "show": ["website"]}]}`,
			[]string{"0109.1 has no test that names the moment open", "0101.1 has no test that names the moment shut"}},
		"missing parts": {`{"release": "1.4", "features": [{"requirement": "101", "moment": "", "show": ["store"]},
{"requirement": "0101.1", "moment": "saved", "show": ["web"]}, {"requirement": "0101.1", "moment": "saved", "show": ["website"]}]}`,
			[]string{`release is "1.4"`, `requirement "101"`, `moment ""`, "feature 1 is in the store, so it needs a headline",
				"feature 2 needs a show list", "feature 3 shows saved of 0101.1 again"}},
		"no features": {`{"release": "1.3"}`, []string{"it lists no features"}},
		"no JSON":     {`{`, []string{"marketing/releases/1.3.json"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run := releases(t, releasedApp(t, test.file), releaseTable)
			sees(t, run.out, run.code, 78, test.want...)
			if run.calls != "" {
				t.Errorf("a faulty file started a run:\n%s", run.calls)
			}
		})
	}
}

func Test0030_6(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	config := `{"background": [0, 0, 0], "sizes": [{"folder": "phone", "width": 100, "height": 200}]}`
	mustDo(t, os.MkdirAll(filepath.Join(root, "raw", "phone"), 0o755))
	for _, name := range []string{"0101.1-saved", "7"} {
		file, err := os.Create(filepath.Join(root, "raw", "phone", name+".png"))
		mustDo(t, err)
		mustDo(t, png.Encode(file, whiteScreen()))
		mustDo(t, file.Close())
	}
	out, code := composesFrames(t, root, config, nil, "0101.1-saved\t01-0101.1-saved\tSaved.")
	sees(t, out, code, 0)
	out, code = composesFrames(t, root, config, nil, "7\t07-day\tSaved.")
	sees(t, out, code, 1, "phone/07-day looks blank")
}
