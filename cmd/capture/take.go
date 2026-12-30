package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/capture"
	"github.com/may-journal/xcode-tooling/internal/release"
)

// takeAll takes every moment the tests name. It keeps what arrived even when a test fails, and then fails too.
func takeAll(ctx context.Context, ask asked) error {
	config, tests, err := readApp(ask)
	if err != nil {
		return err
	}
	if len(tests) == 0 {
		return errors.New("no requirement test names a moment, such as shutter.moment(\"open\") in test0102_1")
	}
	run := &capture.Run{Config: config, Tests: tests, Looks: []string{"light"}, Out: ask.out}
	list, failed := run.Take(ctx, run.Wanted())
	if list == nil {
		return failed
	}
	if err := run.Save(list); err != nil {
		return err
	}
	fmt.Printf("capture: wrote %d pictures in %s\n", len(list.Captures), ask.out)
	return errors.Join(failed, never(list, config))
}

// readApp reads the app's config, and finds its tests that name a moment.
func readApp(ask asked) (*capture.Config, []capture.Test, error) {
	config, err := capture.LoadConfig(ask.config)
	if err != nil {
		return nil, nil, err
	}
	tests, err := capture.Tests(".")
	return config, tests, err
}

// never says what each device lacks, and fails with each moment that no device has and each device with no picture.
func never(list *capture.List, config *capture.Config) error {
	var lost []string
	for _, shot := range list.Missing {
		fmt.Fprintln(os.Stderr, "capture:", shot)
		if !has(list, func(one capture.Picture) bool { return one.Name() == shot.Name() }) {
			lost = append(lost, shot.Name())
		}
	}
	return failsWith(slices.Compact(lost), list, config)
}

// failsWith adds each device with no picture to the moments that never arrived, and fails when there are any.
func failsWith(lost []string, list *capture.List, config *capture.Config) error {
	for _, size := range config.Sizes {
		if !has(list, func(one capture.Picture) bool { return one.Device == size.Folder }) {
			lost = append(lost, "any on "+size.Folder)
		}
	}
	if lost == nil {
		return nil
	}
	return fmt.Errorf("no picture of %s", strings.Join(lost, ", "))
}

func has(list *capture.List, wanted func(capture.Picture) bool) bool {
	return slices.ContainsFunc(list.Captures, wanted)
}

// takeRelease takes a release's moments, light and dark, and frames the ones for the App Store.
func takeRelease(ctx context.Context, ask asked) error {
	file, err := release.Load(ask.release)
	if err != nil {
		return err
	}
	config, all, err := readApp(ask)
	if err != nil {
		return err
	}
	tests, err := file.Tests(all)
	if err != nil {
		return err
	}
	config = config.ForStore()
	run := &capture.Run{Config: config, Tests: tests, Looks: []string{"light", "dark"}, Out: ask.out, ByLook: true}
	if err := takeFeatures(ctx, run, file); err != nil {
		return err
	}
	framed, err := file.Frame(ctx, config, filepath.Join(ask.out, "frames"))
	fmt.Printf("capture: wrote %d framed pictures in %s\n", framed, file.Pictures())
	return err
}

// takeFeatures saves a picture of each feature, or stops with each one that never arrived.
func takeFeatures(ctx context.Context, run *capture.Run, file *release.File) error {
	wanted := file.Wanted(run.Config, run.Looks)
	list, failed := run.Take(ctx, wanted)
	if list == nil {
		return failed
	}
	if err := errors.Join(lost(list), failed); err != nil {
		return err
	}
	list.Only(wanted)
	fmt.Printf("capture: wrote %d pictures in %s\n", len(list.Captures), run.Out)
	return run.Save(list)
}

// lost names each requirement whose picture a release wants and no test left.
func lost(list *capture.List) error {
	faults := make([]error, len(list.Missing))
	for at, shot := range list.Missing {
		faults[at] = errors.New(shot.String())
	}
	return errors.Join(faults...)
}
