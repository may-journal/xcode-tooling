package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"time"

	"github.com/may-journal/xcode-tooling/internal/app"
	"github.com/may-journal/xcode-tooling/internal/site"
)

// errUsage is a command or a flag that this doesn't have, once the run has said so.
var errUsage = errors.New("run journey help")

// sizes are windows a map can be opened at, each a width and a height.
var sizes = regexp.MustCompile(`^[1-9]\d*x[1-9]\d*( [1-9]\d*x[1-9]\d*)*$`)

// asked is what a run's flags say.
type asked struct {
	captures, site, page string
	look                 site.Look
}

// flags are the ones a command has.
func (a *asked) flags(word string) *flag.FlagSet {
	set := flag.NewFlagSet("journey "+word, flag.ContinueOnError)
	set.StringVar(&a.captures, "captures", "", "the `folder` of a capture run, in place of "+app.Captures)
	if word != "check" {
		set.StringVar(&a.site, "site", "", "the `folder` of a website for the map, in place of "+usualSite)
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
	fmt.Fprint(out, `journey writes a map of an app's screens. Run it from the app's root.

It reads what the app has already, and no config of its own:

  docs/requirements                     a screen's title, what to tap and what shows next
  docs/architecture/05-user-journey.md  what leads from one requirement to another
  fastlane/screenshots.json             the devices and the brand's color
  .build/captures                       what the tests took and tapped
  marketing/journey                     the pictures, which build keeps there as JPG

It needs Node 22.18 or later, and check needs Playwright's Chromium too.
The map shows each screen that has a picture. A closed list at its end names the requirements with none, but not with
-site, since anyone can read a website.
Each kept picture has a note of its links, so a checkout with no captures gives the same map. No picture in a map has
that note.

A run exits 64 for a wrong flag, 66 without one of those files or any picture, 69 without Node or Chromium,
78 after naming each fault in them or a config that is checked in, and 1 for anything else that is wrong.
`)
	for _, one := range []struct{ word, does string }{
		{"open", "builds the map as below, and opens it in the browser"},
		{"build", "keeps the pictures that changed, and writes the map as plain files"},
		{"check", "opens each screen of the map in Chromium, and names each fault"},
	} {
		fmt.Fprintf(out, "\njourney %s %s:\n", one.word, one.does)
		set := new(asked).flags(one.word)
		set.SetOutput(out)
		set.PrintDefaults()
	}
}
