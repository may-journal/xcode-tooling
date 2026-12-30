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
	if holdsApp(a.out) {
		return fmt.Sprintf("-out is %s, which holds the app itself, and git would ignore it all", a.out)
	}
	return ""
}

// holdsApp is whether the folder is the app's root, or one that it is in.
func holdsApp(folder string) bool {
	root, err := os.Getwd()
	if err != nil {
		return true
	}
	full, err := filepath.Abs(folder)
	if err != nil {
		return true
	}
	inside, err := filepath.Rel(full, root)
	return err == nil && filepath.IsLocal(inside)
}

// help is every command with its flags.
func help(out io.Writer) {
	fmt.Fprint(out, `capture takes the pictures that an app's requirement tests name. Run it from the app's root, on a Mac.

A test names a moment with apple-ui-testing-library, such as shutter.moment("open") in test0102_1.
That is saved as 0102.1-open.png, with the place of each named part in 0102.1-open.json.
A list of them all is in captures.json.

The devices are the sizes in the app's screenshots config. A size with "store": false is a device for capture all
alone, such as a phone that folds shut, so no store picture is made for it.

A run exits 64 for a wrong flag, 66 without a file it needs, 69 without jq, 75 while a simulator is busy,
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
