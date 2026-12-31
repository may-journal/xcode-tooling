package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/capture"
)

// asked is what a run's words say.
type asked struct{ config, out, release string }

// flags are the ones a command has.
func (a *asked) flags(word string) *flag.FlagSet {
	set := flag.NewFlagSet("capture "+word, flag.ContinueOnError)
	config := cmp.Or(os.Getenv("SCREENSHOTS_CONFIG"), "fastlane/screenshots.json")
	set.StringVar(&a.config, "config", config, "the app's screenshots config, a `file` which names its devices")
	out, says := ".build/captures", "the `folder` for the pictures and their list"
	if word == "release" {
		out, says = "", says+" (default .build/releases/<release>)"
	}
	set.StringVar(&a.out, "out", out, says)
	return set
}

// read takes the words of a command, and names what it can't use.
func (a *asked) read(word string, args []string) error {
	set := a.flags(word)
	if err := set.Parse(args); errors.Is(err, flag.ErrHelp) {
		return err
	} else if err != nil {
		return errUsage
	}
	if wrong := a.wrong(word, set.Args()); wrong != "" {
		fmt.Fprintf(os.Stderr, "capture: %s; run capture help\n", wrong)
		return errUsage
	}
	return nil
}

// wrong is what the flags package can't tell about how a command was asked for.
func (a *asked) wrong(word string, rest []string) string {
	if word == "release" {
		if len(rest) == 0 || filepath.Ext(rest[0]) != ".json" {
			return "release needs a release file, such as marketing/releases/1.3.json"
		}
		a.names(rest[0])
		rest = rest[1:]
	}
	return a.left(word, rest)
}

// names takes the release file, and a folder of its own for its pictures unless a flag gave one.
func (a *asked) names(file string) {
	a.release = file
	a.out = cmp.Or(a.out, filepath.Join(".build", "releases", strings.TrimSuffix(filepath.Base(file), ".json")))
}

// left is what is wrong with the words no flag took, or with the folder.
func (a *asked) left(word string, rest []string) string {
	if len(rest) > 0 {
		return fmt.Sprintf("%s takes no %s; a flag goes before the file", word, rest[0])
	}
	if why := taken(a.out); why != "" {
		return fmt.Sprintf("-out is %s, %s", a.out, why)
	}
	return ""
}

// taken is why a folder is no place for the pictures, or nothing. Git ignores all of theirs, and a run clears it.
func taken(folder string) string {
	switch {
	case holds(folder, "."):
		return "which holds the app itself"
	case holds(folder, capture.RawFolder), holds(capture.RawFolder, folder):
		return "and the capture script empties " + capture.RawFolder
	}
	return foreignTo(folder)
}

func foreignTo(folder string) string {
	switch foreign, err := capture.Foreign(folder); {
	case err != nil:
		return "which can't be read: " + err.Error()
	case foreign != "":
		return "where capture did not write " + foreign
	}
	return ""
}

// holds is whether one path is the other, or a folder that it is in.
func holds(folder, path string) bool {
	full, err := filepath.Abs(folder)
	if err != nil {
		return true
	}
	other, err := filepath.Abs(path)
	if err != nil {
		return true
	}
	inside, err := filepath.Rel(full, other)
	return err == nil && filepath.IsLocal(inside)
}

// help is every command with its flags.
func help(out io.Writer) {
	fmt.Fprint(out, `capture takes the pictures that an app's requirement tests name. Run it from the app's root, on a Mac.

A test names a moment with apple-ui-testing-library, such as shutter.moment("open") in test0102_1.
That is saved as 0102.1-open.png, with the place of each named part in 0102.1-open.json.
A list of them all is in captures.json.

The devices are the sizes in the app's screenshots config. A size with "store": false is a device for capture all
alone, such as a phone that folds shut, so no store picture is made for it. One with "look": "dark" is always dark.

A run goes on past a device that fails, then fails naming each picture it lacks. That device keeps its last pictures.
A moment is absent from a device when its test passed there without it and another device has it. That is no fault, and
the run ends with a list of them. A device with no picture at all is a fault.
A test that no device ran never matched, and fails the run. One that only some targets have is no fault.
The folder for the pictures is one that a run made, or a new one, since git ignores all that is in it.

A run exits 64 for a wrong flag, 66 without a file it needs, 69 without jq, 75 while a simulator or the app is busy,
78 after naming each fault in a file, and 1 for anything else that is wrong. Under go run, each of these exits 1,
and go prints the number.
`)
	for _, one := range []struct{ word, with, does string }{
		{"all", "", "runs every requirement test that names a moment, on each device"},
		{"release", " <file>", "runs the tests a release file names, light and dark, and frames its App Store pictures"},
	} {
		fmt.Fprintf(out, "\ncapture %s [flags]%s:\n%s\n", one.word, one.with, one.does)
		set := new(asked).flags(one.word)
		set.SetOutput(out)
		set.PrintDefaults()
	}
}
