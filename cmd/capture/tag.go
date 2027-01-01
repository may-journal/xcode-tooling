package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/may-journal/xcode-tooling/internal/capture"
)

// takeTag takes a past release's pictures in a checkout of its tag, which is gone after the run.
func takeTag(ctx context.Context, ask asked) error {
	out, err := filepath.Abs(ask.out)
	if err != nil {
		return err
	}
	ask.out, ask.past = out, true
	folder, err := capture.CheckOut(ctx, ask.release)
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	// A run finds the app, its config and its tests from the folder it is in.
	if err := os.Chdir(folder); err != nil {
		return err
	}
	return takeAsShipped(ctx, ask)
}

// takeAsShipped runs the tests that the release's file names, or its own capture test when it has no file.
func takeAsShipped(ctx context.Context, ask asked) error {
	file := filepath.Join("marketing", "releases", ask.release+".json")
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		fmt.Printf("capture: %s has no %s, so the capture test it shipped with runs\n", ask.release, file)
		return takeOwnTest(ctx, ask)
	}
	ask.release = file
	run, shows, err := readRelease(ask)
	if err != nil {
		return err
	}
	// The raw pictures go with the checkout, so what arrived is saved before anything fails.
	wanted := shows.Wanted(run.Config, run.Looks)
	list, failed := run.Take(ctx, wanted)
	if list == nil {
		return failed
	}
	defer tells(list.Absent, run.Config)
	list.Only(wanted)
	return errors.Join(saves(run, list), lost(list), failed)
}

// takeOwnTest runs the capture test that the release's config names.
func takeOwnTest(ctx context.Context, ask asked) error {
	config, err := capture.LoadConfig(ask.config)
	if err != nil {
		return fmt.Errorf("%s, at its tag: %w", ask.release, err)
	}
	return takeEach(ctx, &capture.Run{Config: config.ForStore(), Looks: bothLooks, Out: ask.out, ByLook: true})
}
