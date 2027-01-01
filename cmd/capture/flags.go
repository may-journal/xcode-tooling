package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/capture"
)

// asked is what a run's words say. Its release is a file, or the version that a tag names.
type asked struct {
	config, out, release string
	// past is whether the app is at an old tag, where the config can name what the app did not have yet.
	past bool
}

// ones are the commands for one release. A word finds the release, then its name, which is a folder unless a flag says.
var ones = map[string]struct {
	word          *regexp.Regexp
	folder, needs string
}{
	"release": {regexp.MustCompile(`^((?:.*/)?([^/]+)\.json)$`), ".build/releases/", "a release file, such as marketing/releases/1.3.json"},
	"tag":     {regexp.MustCompile(`^v?((\d[\w.+-]*))$`), ".build/tags/", "the version of a release, such as 1.3"},
}

// flags are the ones a command has.
func (a *asked) flags(word string) *flag.FlagSet {
	set := flag.NewFlagSet("capture "+word, flag.ContinueOnError)
	config := cmp.Or(os.Getenv("SCREENSHOTS_CONFIG"), "fastlane/screenshots.json")
	set.StringVar(&a.config, "config", config, "the app's screenshots config, a `file` which names its devices")
	out, says := ".build/captures", "the `folder` for the pictures and their list"
	if one, ok := ones[word]; ok {
		out, says = "", says+" (default "+one.folder+"<"+word+">)"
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
	if one, ok := ones[word]; ok {
		found := one.word.FindStringSubmatch(strings.Join(rest[:min(1, len(rest))], ""))
		if found == nil {
			return word + " needs " + one.needs
		}
		a.release, a.out = found[1], cmp.Or(a.out, filepath.Join(one.folder, found[2]))
		rest = rest[1:]
	}
	return a.left(word, rest)
}

// left is what is wrong with the words no flag took, or with the folder.
func (a *asked) left(word string, rest []string) string {
	if len(rest) > 0 {
		return fmt.Sprintf("%s takes no %s; a flag goes before the file or version", word, rest[0])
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

Each simulator size also runs the tests in the config's secondTarget, such as one that drives an app of Apple's:
"secondTarget": {"target": "AppUITests", "scheme": "AppUITests"}. Its Swift files are in the folder named for it, or in
the one its "folder" names, and no test outside that folder is asked for there. No Mac runs it.

A run goes on past a device that fails, then fails naming each picture it lacks. That device keeps its last pictures.
A moment is absent from a device when another one has it, and its test passed there without it or is one that no Mac runs.
That is no fault, and the run ends with a list of them. A device that ran a test and has no picture at all is a fault.
A test that no device ran never matched, and fails the run. One that only some targets have is no fault.
The folder for the pictures is one that a run made, or a new one, since git ignores all that is in it.

A run exits 64 for a wrong flag, 66 without a file or a tag it needs, 69 without jq, 75 while a simulator or the app is busy,
78 after naming each fault in a file, and 1 for anything else that is wrong. Under go run, each of these exits 1,
and go prints the number.
`)
	for _, one := range []struct{ word, with, does string }{
		{"all", "", "runs every requirement test that names a moment, on each device"},
		{"release", " <file>", "runs the tests a release file names, light and dark, and frames its App Store pictures"},
		{"tag", " <version>", `takes a past release's pictures again, light and dark, from a checkout of its tag that is gone after the run.
Its file in marketing/releases names the tests. A release with no such file runs the capture test it shipped with, which
its config names. A picture that test gave a number keeps it, such as light/phone/1.png. The config is the one at the tag,
unless -config is a full path`},
	} {
		fmt.Fprintf(out, "\ncapture %s [flags]%s:\n%s\n", one.word, one.with, one.does)
		set := new(asked).flags(one.word)
		set.SetOutput(out)
		set.PrintDefaults()
	}
}
