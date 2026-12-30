package requirements

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func Test0033_1(t *testing.T) {
	t.Parallel()
	t.Run("0033.1.3 the pictures of a release", afterRelease)
	app := momentApp(t, nil)
	commit := strings.TrimSpace(gitOut(t, app, "rev-parse", "HEAD"))
	for _, step := range []struct{ name, file, want string }{
		{"0033.1.1 a committed app", "", commit},
		{"0033.1.1 after a run of its own", "", commit},
		{"0033.1.2 a file git has not seen", "Sources/New.swift", commit + "-dirty"},
	} {
		t.Run(step.name, func(t *testing.T) {
			if step.file != "" {
				writesText(t, app, step.file, "struct New {}")
			}
			run := plays(t, app, momentTable, nil, "all", "-out", "shots")
			sees(t, run.out, run.code, 0)
			mustDo(t, os.MkdirAll(filepath.Join(app, ".derivedData-screenshots"), 0o755))
			writesText(t, app, ".derivedData-screenshots/built", "")
			is(t, "the commit", readsList(t, app, "shots").Captures[0]["commit"], step.want)
		})
	}
}

// afterRelease runs a release whose last pictures are not committed yet.
func afterRelease(t *testing.T) {
	app := releasedApp(t, strings.Replace(releaseFile, `"store", `, "", 1))
	gitIn(t, app, "add", "marketing")
	gitIn(t, app, "commit", "-q", "-m", "second")
	writesText(t, app, "marketing/releases/1.3/phone/01-0101.2-open.jpg", "a picture of the last run")
	run := releases(t, app, releaseTable)
	sees(t, run.out, run.code, 0)
	is(t, "the commit", readsList(t, app, ".build/releases/1.3").Captures[0]["commit"], strings.TrimSpace(gitOut(t, app, "rev-parse", "HEAD")))
}

// turns is what a list of rows asks for once a test does this in place of its pictures.
func turns(table, test, does string) string {
	var rows []string
	for row := range strings.Lines(table) {
		if !strings.HasPrefix(row, test+"|") {
			rows = append(rows, row)
		}
	}
	return strings.Join(append(rows, test+"|"+does+"\n"), "")
}

func Test0033_2(t *testing.T) {
	t.Parallel()
	const phone, mac = "AppTests/Requirements/Notes/test0101_1()", "MacTests/Requirements/Notes/test0101_1()"
	const cases, open = "AppTests/Requirements/Notes/test0101_2(_:at:)", "MacTests/Requirements/Notes/test0101_2(_:at:)|0101.2-open\n"
	both := momentTable + open
	for name, test := range map[string]struct {
		table, absent string
		code          int
	}{
		"0033.2.1 it passed":               {turns(both, phone, "passes"), "mac 0101.2-list, phone 0101.1-saved", 0},
		"0033.2.1 it cancelled itself":     {turns(both, phone, "cancels"), "mac 0101.2-list, phone 0101.1-saved", 0},
		"0033.2.1 a function names it":     {both + "MacTests/Requirements/test0102_1()|passes\n", "mac 0101.2-list, mac 0102.1-dark", 0},
		"0033.2.2 a case cancelled":        {turns(both, cases, "0101.2-list") + cases + "|cancels a case\n", "mac 0101.2-list, phone 0101.2-open", 0},
		"0033.2.2 a case failed":           {turns(both, cases, "0101.2-list") + cases + "|fails\n", "mac 0101.2-list", 1},
		"0033.2.3 it failed":               {turns(both, phone, "fails"), "mac 0101.2-list", 1},
		"0033.2.3 it failed, then left":    {turns(both, phone, "cancels late"), "mac 0101.2-list", 1},
		"0033.2.4 no device has it":        {turns(turns(both, phone, "passes"), mac, "passes"), "mac 0101.2-list", 1},
		"0033.2.4 each cancelled itself":   {turns(turns(both, phone, "cancels"), mac, "cancels"), "mac 0101.2-list", 1},
		"0033.2.5 a device has no picture": {momentTable[:strings.Index(momentTable, mac)] + mac + "|passes\n", "mac 0101.1-saved", 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := momentApp(t, nil)
			run := plays(t, app, test.table, nil, "all")
			sees(t, run.out, run.code, test.code)
			list := readsList(t, app, ".build/captures")
			is(t, "the absent ones", placesOf(list.Absent), test.absent)
			for one := range strings.SplitSeq(test.absent, ", ") {
				if one != "" && strings.Contains(placesOf(list.Missing), one) {
					t.Errorf("%s is absent, and among the missing ones too: %v", one, list.Missing)
				}
			}
		})
	}
	t.Run("0033.2.6 the end of a run", func(t *testing.T) {
		t.Parallel()
		run := plays(t, momentApp(t, nil), turns(both, phone, "passes"), nil, "all")
		if want := "  phone: 0101.1-saved in light\n  mac: 0101.2-list in light\n"; !strings.HasSuffix(run.out, want) {
			t.Errorf("want the run to end with:\n%s\nit says:\n%s", want, run.out)
		}
	})
	t.Run("0033.2.7 a release", func(t *testing.T) {
		t.Parallel()
		app := releasedApp(t, releaseFile)
		run := releases(t, app, turns(releaseTable, cases, "passes"), framing(t))
		sees(t, run.out, run.code, 0, "wrote 6 pictures", "wrote 1 framed pictures", "phone: 0101.2-open in light, 0101.2-open in dark")
		is(t, "the release's folder", treeOf(t, app, "marketing/releases/1.3"), "mac/01-0101.2-open.jpg")
	})
}

// placesOf is each shot by its device and its name, in order.
func placesOf(shots []map[string]string) string {
	var all []string
	for _, one := range shots {
		all = append(all, one["device"]+" "+one["requirement"]+"-"+one["moment"])
	}
	slices.Sort(all)
	return strings.Join(all, ", ")
}

func Test0033_3(t *testing.T) {
	t.Parallel()
	app := momentApp(t, nil)
	run := plays(t, app, turns(momentTable, "AppTests/Requirements/Notes/test0101_1()", "is off"), nil, "all")
	sees(t, run.out, run.code, 1, "Requirements/Notes/test0101_1() never ran on phone")
}
