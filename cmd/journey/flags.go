package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"time"

	"github.com/may-journal/xcode-tooling/internal/site"
)

// errUsage is a command or a flag that this doesn't have, once the run has said so.
var errUsage = errors.New("run journey help")

// sizes are windows a map can be opened at, each a width and a height.
var sizes = regexp.MustCompile(`^[1-9]\d*x[1-9]\d*( [1-9]\d*x[1-9]\d*)*$`)

// asked is what a run's flags say.
type asked struct {
	config, captures, site, page string
	look                         site.Look
}

// flags are the ones a command has.
func (a *asked) flags(word string) *flag.FlagSet {
	set := flag.NewFlagSet("journey "+word, flag.ContinueOnError)
	set.StringVar(&a.config, "config", "marketing/journey/journey.json", "the app's journey, a `file` beside its pictures")
	if word == "build" {
		set.StringVar(&a.captures, "captures", "", "a `folder` of new captures to save first, as <device>/<frame>.png")
		set.StringVar(&a.site, "site", "", "the `folder` for the map, in place of the config's")
		set.StringVar(&a.page, "page", "", "a `file` to hold the whole map as one page too")
		return set
	}
	set.StringVar(&a.look.Sizes, "sizes", "1440x900 1024x768 768x1024 390x844 320x640", "the window `sizes` to open the map at")
	set.DurationVar(&a.look.Limit, "limit", 20*time.Minute, "the longest `time` the browser has")
	set.StringVar(&a.look.Shots, "shots", "", "a `folder` for a picture of each device's map")
	set.StringVar(&a.look.Shoot, "shoot", "", "more `addresses` to picture there, such as \"phone/home phone/settings\"")
	return set
}

// read takes the flags of a command, and names what it can't use.
func (a *asked) read(word string, args []string) error {
	set := a.flags(word)
	if err := set.Parse(args); errors.Is(err, flag.ErrHelp) {
		return err
	} else if err != nil {
		return errUsage
	}
	wrong := a.wrong(word, set)
	if wrong == "" {
		return nil
	}
	fmt.Fprintf(os.Stderr, "journey: %s; run journey help\n", wrong)
	return errUsage
}

// wrong is what the flags package can't tell about how a command was asked for.
func (a *asked) wrong(word string, set *flag.FlagSet) string {
	if set.NArg() > 0 {
		return fmt.Sprintf("%s takes no %s", word, set.Arg(0))
	}
	if word == "check" && !sizes.MatchString(a.look.Sizes) {
		return fmt.Sprintf("-sizes is %q, which is no list like \"1440x900 390x844\"", a.look.Sizes)
	}
	return ""
}

// help is every command with its flags.
func help(out io.Writer) {
	fmt.Fprint(out, `journey writes an app's screens as pages and as a map. Run it from the app's root.

It needs Node 22.18 or later, and check needs Playwright's Chromium too.
A run exits 64 for a wrong flag, 66 without the config, 69 without Node or Chromium,
78 after naming each fault in the config, and 1 for anything else that is wrong.
`)
	for _, one := range []struct{ word, does string }{
		{"build", "writes a Markdown page for each screen, and the map as plain files"},
		{"check", "opens each screen of the map in Chromium, and names each fault"},
	} {
		fmt.Fprintf(out, "\njourney %s %s:\n", one.word, one.does)
		set := new(asked).flags(one.word)
		set.SetOutput(out)
		set.PrintDefaults()
	}
}
