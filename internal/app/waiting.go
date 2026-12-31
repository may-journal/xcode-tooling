package app

import (
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// wait lists the waiting requirements at the end of the map, or hides them from a public one.
func (a *App) wait(public bool) {
	if waiting := a.waiting(); public {
		a.hide(waiting)
	} else {
		a.Config.Waiting = waiting
	}
}

// waiting are the requirements that no device has a picture of, by their docs.
func (a *App) waiting() []config.Waiting {
	shown := a.pictured()
	var all []config.Waiting
	for at, one := range a.docs {
		var lacks []config.Requirement
		for _, held := range some(one.requirements, func(held *requirement) bool { return !shown[held.number] }) {
			lacks = append(lacks, config.Requirement{Number: held.number, Name: held.name})
		}
		if len(lacks) > 0 {
			all = append(all, config.Waiting{Group: a.Config.Groups[at], Requirements: lacks})
		}
	}
	return all
}

// pictured holds the number of each requirement that a device has a picture of, and the number of its doc.
func (a *App) pictured() map[string]bool {
	all := map[string]bool{}
	for _, device := range a.Config.Devices {
		for _, screen := range device.Screens {
			all[screen.Requirement], all[screen.Group] = true, true
		}
	}
	return all
}

// hide takes out of the map all that tells of the waiting requirements, and out of what the run says too. The words of a
// screen can name one, and the log of a public repo is public.
func (a *App) hide(waiting []config.Waiting) {
	shown := a.pictured()
	a.captures.Missing = some(a.captures.Missing, func(one shot) bool { return shown[one.Requirement] })
	a.captures.NeverMatched = some(a.captures.NeverMatched, func(path string) bool { return shown[testedBy(path)] })
	a.Config.Groups = some(a.Config.Groups, func(one config.Group) bool { return shown[one.Name] })
	unsaid := unsaying(a.hidden(waiting, shown))
	for at := range a.Config.Groups {
		unsaid(&a.Config.Groups[at].Words)
	}
	for _, device := range a.Config.Devices {
		for at := range device.Screens {
			screen := &device.Screens[at]
			unsaid(&screen.Words)
			// The ways can share their place in memory with those of another screen.
			screen.Leads = slices.Clone(screen.Leads)
			for way := range screen.Leads {
				said := config.Words{Says: screen.Leads[way].Says}
				unsaid(&said)
				screen.Leads[way].Says = said.Says
			}
		}
	}
}

// unsaying makes what takes numbers out of words.
func unsaying(numbers []string) func(*config.Words) {
	if len(numbers) == 0 {
		return func(*config.Words) {}
	}
	// A step's number goes on from its requirement's, such as 0101.2.1.1, and a doc's file from its number, such as
	// 0101-keep-a-note.md.
	any := `\b(?:` + strings.Join(numbers, "|") + `)(?:\.\d+)*\b(?:-[\w-]+(?:\.md)?)?`
	aside, bare := regexp.MustCompile(`\s*\([^()]*`+any+`[^()]*\)`), regexp.MustCompile(any)
	clean := func(text string) string {
		return bare.ReplaceAllString(aside.ReplaceAllString(text, ""), "another requirement")
	}
	return func(words *config.Words) { words.Title, words.Says = clean(words.Title), clean(words.Says) }
}

// hidden are the numbers of the waiting requirements and of the docs with no picture, each as a pattern.
func (a *App) hidden(waiting []config.Waiting, shown map[string]bool) []string {
	var numbers []string
	for _, doc := range waiting {
		for _, one := range doc.Requirements {
			numbers = append(numbers, regexp.QuoteMeta(one.Number))
		}
	}
	// A doc's number starts the numbers of its requirements, so it comes after them.
	for _, doc := range a.docs {
		if !shown[doc.number] {
			numbers = append(numbers, regexp.QuoteMeta(doc.number))
		}
	}
	return numbers
}
