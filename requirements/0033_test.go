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
	const cases = "AppTests/Requirements/Notes/test0101_2(_:at:)"
	for name, test := range map[string]struct {
		table, absent string
		code          int
	}{
		"0033.2.1 the test":          {turns(momentTable, phone, "cancels"), "phone 0101.1-saved", 0},
		"0033.2.1 a case of it":      {turns(momentTable, cases, "cancels a case"), "phone 0101.2-list, phone 0101.2-open", 0},
		"0033.2.2 on every device":   {turns(turns(momentTable, phone, "cancels"), mac, "cancels"), "mac 0101.1-saved, phone 0101.1-saved", 0},
		"0033.2.3 beside a failure":  {turns(turns(momentTable, phone, "cancels"), mac, "fails"), "phone 0101.1-saved", 1},
		"0033.2.3 after its failure": {turns(momentTable, phone, "cancels late"), "", 1},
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
	t.Run("0033.2.4 a release", func(t *testing.T) {
		t.Parallel()
		app := releasedApp(t, releaseFile)
		run := releases(t, app, turns(releaseTable, cases, "cancels"), framing(t))
		sees(t, run.out, run.code, 0, "wrote 6 pictures", "wrote 1 framed pictures", "0101.2 has no open on phone, in light")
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
