package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/app"
	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/site"
)

// usualSite is where the map goes, in a folder that git ignores.
const usualSite = ".build/journey"

// steps are what each command does, once its flags are read.
var steps = map[string]func(context.Context, asked) error{"open": open, "build": build, "check": check}

// index is the page of the map that a reader opens.
func (a *asked) index() string { return filepath.Join(cmp.Or(a.site, usualSite), "index.html") }

// open builds the map, and hands it to what the Mac opens a page with.
func open(ctx context.Context, ask asked) error {
	if err := build(ctx, ask); err != nil {
		return err
	}
	// A whole path never looks like a flag.
	page, err := filepath.Abs(ask.index())
	if err != nil {
		return err
	}
	if said, err := exec.CommandContext(ctx, "open", page).CombinedOutput(); err != nil {
		return fmt.Errorf("the map is ready but did not open: %w: %s", err, said)
	}
	return nil
}

// build keeps the new pictures, then writes the map, then the map as one page when a file is named for it.
func build(ctx context.Context, ask asked) error {
	read, err := load(ctx, ask, true)
	if err != nil {
		return err
	}
	if err := save(ctx, read); err != nil {
		return err
	}
	if err := buildMap(ctx, read.Config, cmp.Or(ask.site, usualSite)); err != nil {
		return err
	}
	tellMap(read, ask)
	if ask.page == "" {
		return nil
	}
	return site.OneFile(ctx, read.Config, ask.page)
}

// tellMap says what the map lacks and where it is.
func tellMap(read *app.App, ask asked) {
	for _, gap := range read.Gaps() {
		fmt.Println("journey:", gap)
	}
	fmt.Println("journey: the map is", ask.index())
}

// save keeps the pictures of a capture run, if there was one.
func save(ctx context.Context, read *app.App) error {
	if !read.Captured() {
		return nil
	}
	changes, err := read.Save(ctx)
	if err == nil {
		fmt.Printf("journey: saved %d changed pictures, dropped %d and left %d as they were\n", changes.Saved, changes.Dropped, changes.Same)
	}
	return err
}

// check builds the map in a folder of its own, which is gone after the run, and opens it there.
func check(ctx context.Context, ask asked) error {
	read, err := load(ctx, ask, false)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	built := filepath.Join(work, "map")
	if err := buildMap(ctx, read.Config, built); err != nil {
		return err
	}
	return site.Check(ctx, built, ask.look)
}

// load reads the app, and stops on its faults once it has named them all.
func load(ctx context.Context, ask asked, fresh bool) (*app.App, error) {
	if err := app.CheckedIn(ctx); err != nil {
		return nil, err
	}
	folder := cmp.Or(ask.captures, app.Captures)
	// Anyone can read a website, so a map for one is public.
	read, faults, err := app.Read(ctx, app.Ask{Captures: folder, Fresh: fresh, Public: ask.site != ""})
	if err != nil {
		return nil, err
	}
	if len(faults) > 0 {
		return nil, fmt.Errorf("the app %w\n  %s", errFaults, strings.Join(faults, "\n  "))
	}
	if err := tellCaptures(read, ask.captures, folder); err != nil {
		return nil, err
	}
	return read, tellPictures(read, folder, fresh)
}

// tellPictures stops on an app with nothing for a map to show.
func tellPictures(read *app.App, folder string, fresh bool) error {
	switch {
	case len(read.Config.Devices) > 0:
		return nil
	case fresh:
		return fmt.Errorf("%w: no picture in %s or %s; run capture all first", app.ErrNoFile, folder, app.Pictures)
	}
	return fmt.Errorf("%w: no picture in %s; run journey build first", app.ErrNoFile, app.Pictures)
}

// tellCaptures says that there was no capture run, which is a fault in a folder that the run was told of.
func tellCaptures(read *app.App, asked, folder string) error {
	switch {
	case read.Captured():
		return nil
	case asked != "":
		return fmt.Errorf("no captures in %s", folder)
	}
	fmt.Printf("journey: no captures in %s, so the links from inside a test come from the notes in the pictures\n", folder)
	return nil
}

func buildMap(ctx context.Context, c *config.Config, out string) error {
	built, err := site.Build(ctx, c, out)
	if err != nil {
		return err
	}
	fmt.Printf("journey: wrote %d screens on %d devices in %s\n", built.Screens, built.Devices, out)
	if lacks := c.Lacks(); lacks != "" {
		fmt.Println("journey:", lacks)
	}
	return nil
}
