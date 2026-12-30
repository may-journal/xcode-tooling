// Command journey writes an app's screens as pages and as a map. journey.sh and journey-check.sh run it.
package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/pages"
	"github.com/may-journal/xcode-tooling/internal/site"
)

// The run's exit codes, by the names the BSD tools give them.
const (
	noInput   = 66
	badConfig = 78
)

// errFaults is a config with faults in it.
var errFaults = errors.New("needs these fixes")

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "journey:", err)
		os.Exit(codeOf(err))
	}
}

func codeOf(err error) int {
	switch {
	case errors.Is(err, config.ErrNoFile):
		return noInput
	case errors.Is(err, errFaults), errors.Is(err, config.ErrNotJSON):
		return badConfig
	}
	return 1
}

// run writes the pages and then the map, or only the map when that is what it is asked for.
func run(args []string) error {
	c, err := load(cmp.Or(os.Getenv("JOURNEY_CONFIG"), "marketing/journey/journey.json"))
	if err != nil {
		return err
	}
	if !slices.Contains(args, "map") {
		if err := writePages(c); err != nil {
			return err
		}
	}
	return buildMap(c)
}

// load reads the config, and stops on its faults once it has named them all.
func load(path string) (*config.Config, error) {
	c, faults, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	faults = append(faults, journey.Faults(c)...)
	if len(faults) > 0 {
		return nil, fmt.Errorf("%s %w\n  %s", path, errFaults, strings.Join(faults, "\n  "))
	}
	return c, nil
}

// writePages has every page ready, and every picture there, before anything old goes.
func writePages(c *config.Config) error {
	ready, err := pages.New(c)
	if err != nil {
		return err
	}
	for _, step := range []func() error{
		ready.Clash,
		func() error { return saveCaptures(c, os.Getenv("JOURNEY_CAPTURES")) },
		func() error { return pictured(c) },
		ready.Write,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	fmt.Printf("journey: wrote %d pages in %s\n", ready.Screens(), c.Paths.Pages)
	return nil
}

func buildMap(c *config.Config) error {
	out := cmp.Or(os.Getenv("JOURNEY_SITE"), c.Paths.Site)
	built, err := site.Build(c, out)
	if err != nil {
		return err
	}
	if page := os.Getenv("JOURNEY_PAGE"); page != "" {
		if err := site.OneFile(c, page); err != nil {
			return err
		}
	}
	fmt.Printf("journey: wrote %d screens on %d devices in %s\n", built.Screens, built.Devices, out)
	return nil
}
