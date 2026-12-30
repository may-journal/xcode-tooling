// Package app reads the map of an app from its requirement docs, its journey diagram, its capture config and its
// tests' pictures.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// The places an app keeps what the map is made from, from its root.
const (
	docsFolder  = "docs/requirements"
	diagramFile = "docs/architecture/05-user-journey.md"
	storeFile   = "fastlane/screenshots.json"
	pictures    = "marketing/journey"
	projectFile = "project.yml"
)

// Captures is the folder that a capture run leaves its pictures in.
const Captures = ".build/captures"

// ErrNoFile is something the map needs that is not there, and ErrNotJSON is a file that can't be read.
var (
	ErrNoFile  = errors.New("something is missing")
	ErrNotJSON = errors.New("is not JSON")
)

// faults gathers everything wrong with an app, so one run names it all.
type faults []string

func (f *faults) add(format string, values ...any) {
	if says := fmt.Sprintf(format, values...); !slices.Contains(*f, says) {
		*f = append(*f, says)
	}
}

// App is one app, read from its root.
type App struct {
	docs     []*doc
	diagram  *diagram
	store    *store
	captures *captures
	faults   faults
	// Config is what the map shows.
	Config *config.Config
}

// Read reads the app, and names everything wrong with it. With fresh, the map shows the pictures that Save will keep.
func Read(ctx context.Context, folder string, fresh bool) (*App, []string, error) {
	app := &App{}
	if err := app.read(folder); err != nil {
		return nil, nil, err
	}
	ink, err := app.store.ink(ctx)
	if err != nil {
		return nil, nil, err
	}
	app.Config = app.config(ink)
	for at := range app.Config.Devices {
		device := &app.Config.Devices[at]
		device.Screens = app.screens(device.Name, fresh)
	}
	return app, app.faults, nil
}

// config is the map without its screens.
func (a *App) config(ink config.Ink) *config.Config {
	name := a.name()
	return &config.Config{
		App:      name,
		Title:    "Journey",
		Headline: "The " + name + " journey.",
		Says:     "Every screen in the app, and what to tap to get from one to the next.",
		Labels: config.Labels{
			Back:        "Back to the map",
			Choose:      "Choose a screen to look closer.",
			Missing:     "No picture yet",
			Next:        "Where to next",
			Requirement: "Requirement",
			Where:       "Where this is",
		},
		Ink:      ink,
		Pictures: pictures,
		Devices:  a.store.devices(a.measure, &a.faults),
		Groups:   a.groups(),
	}
}

func (a *App) read(folder string) (err error) {
	if a.docs, err = readDocs(docsFolder); err != nil {
		return err
	}
	if a.diagram, err = readDiagram(diagramFile, &a.faults); err != nil {
		return err
	}
	if a.store, err = readStore(storeFile); err != nil {
		return err
	}
	a.captures, err = readCaptures(folder, &a.faults)
	a.checkDocs()
	a.checkDiagram()
	return err
}

// Captured says whether the folder had a capture run in it.
func (a *App) Captured() bool { return len(a.captures.Captures) > 0 }

// checkDocs names each requirement with nothing to tap or to see.
func (a *App) checkDocs() {
	for _, one := range a.requirements() {
		if len(one.steps) == 0 {
			a.faults.add("%s has no WHEN, which is what to tap", one.number)
		}
		for _, step := range one.steps {
			if len(step.then) == 0 {
				a.faults.add("%s has no THEN under its WHEN %s, which is what shows next", one.number, step.number)
			}
		}
	}
}

// checkDiagram names each number in the diagram that no doc has.
func (a *App) checkDiagram() {
	for _, node := range a.diagram.nodes {
		for _, name := range node.names {
			whole := func(doc *doc) bool { return doc.number == name }
			if one(a.docs, whole) == nil && a.requirement(name) == nil {
				a.faults.add("the journey diagram names %s, which no requirement doc has", name)
			}
		}
	}
}

func (a *App) requirements() []*requirement {
	var all []*requirement
	for _, one := range a.docs {
		all = append(all, one.requirements...)
	}
	return all
}

func (a *App) requirement(number string) *requirement {
	return one(a.requirements(), func(held *requirement) bool { return held.number == number })
}

// groups are the requirement docs, each with its Why.
func (a *App) groups() []config.Group {
	all := make([]config.Group, len(a.docs))
	for at, one := range a.docs {
		all[at] = config.Group{Name: one.number, Words: config.Words{Title: one.title, Says: one.why}}
	}
	return all
}

var displayName = regexp.MustCompile(`(?m)^\s*(?:INFOPLIST_KEY_)?CFBundleDisplayName:\s*["']?([^"'\n#]+)`)

// name is what stands under the app's icon, as XcodeGen's project has it, or else the scheme the captures use.
func (a *App) name() string {
	// An app without XcodeGen has no such file.
	body, _ := os.ReadFile(projectFile)
	if found := displayName.FindSubmatch(body); found != nil {
		return strings.TrimSpace(string(found[1]))
	}
	if a.store.Scheme == "" {
		a.faults.add("no CFBundleDisplayName in %s and no scheme in %s, which name the app", projectFile, storeFile)
	}
	return a.store.Scheme
}
