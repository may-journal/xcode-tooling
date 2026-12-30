package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/app"
	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/site"
)

// usualSite is where the map goes, in a folder that git ignores.
const usualSite = ".build/journey"

// build keeps the new pictures, then writes the map, then the map as one page when a file is named for it.
func build(ctx context.Context, ask asked) error {
	read, err := load(ctx, ask, true)
	if err != nil {
		return err
	}
	if err := save(ctx, read); err != nil {
		return err
	}
	out := cmp.Or(ask.site, usualSite)
	if err := buildMap(ctx, read.Config, out); err != nil {
		return err
	}
	fmt.Printf("journey: open %s\n", filepath.Join(out, "index.html"))
	if ask.page == "" {
		return nil
	}
	return site.OneFile(ctx, read.Config, ask.page)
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
	read, faults, err := app.Read(ctx, folder, fresh)
	if err != nil {
		return nil, err
	}
	if len(faults) > 0 {
		return nil, fmt.Errorf("the app %w\n  %s", errFaults, strings.Join(faults, "\n  "))
	}
	return read, tellCaptures(read, ask.captures, folder)
}

// tellCaptures says that there was no capture run, which is a fault in a folder that the run was told of.
func tellCaptures(read *app.App, asked, folder string) error {
	switch {
	case read.Captured():
		return nil
	case asked != "":
		return fmt.Errorf("no captures in %s", folder)
	}
	fmt.Printf("journey: no captures in %s, so the map has no links from inside a test\n", folder)
	return nil
}

func buildMap(ctx context.Context, c *config.Config, out string) error {
	built, err := site.Build(ctx, c, out)
	if err != nil {
		return err
	}
	fmt.Printf("journey: wrote %d screens on %d devices in %s, and %d with no picture yet\n", built.Screens, built.Devices, out, built.Missing)
	return nil
}
