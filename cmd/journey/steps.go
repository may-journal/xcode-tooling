package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/pages"
	"github.com/may-journal/xcode-tooling/internal/site"
)

// build writes the pages, then the map, then the map as one page when a file is named for it.
func build(ctx context.Context, c *config.Config, ask asked) error {
	if err := writePages(ctx, c, ask.captures); err != nil {
		return err
	}
	if err := buildMap(ctx, c, cmp.Or(ask.site, c.Paths.Site)); err != nil {
		return err
	}
	if ask.page == "" {
		return nil
	}
	return site.OneFile(ctx, c, ask.page)
}

// check builds the map in a folder of its own, which is gone after the run, and opens it there.
func check(ctx context.Context, c *config.Config, ask asked) error {
	work, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	built := filepath.Join(work, "map")
	if err := buildMap(ctx, c, built); err != nil {
		return err
	}
	return site.Check(ctx, built, ask.look)
}

// writePages has every page ready, and every picture there, before anything old goes.
func writePages(ctx context.Context, c *config.Config, captures string) error {
	ready, err := pages.New(c)
	if err != nil {
		return err
	}
	for _, step := range []func() error{
		ready.Clash,
		func() error { return saveCaptures(ctx, c, captures) },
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

func buildMap(ctx context.Context, c *config.Config, out string) error {
	built, err := site.Build(ctx, c, out)
	if err != nil {
		return err
	}
	fmt.Printf("journey: wrote %d screens on %d devices in %s\n", built.Screens, built.Devices, out)
	return nil
}
