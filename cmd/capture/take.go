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
	tells(list.Absent)
	return errors.Join(saves(run, list), failed, never(list, config))
}

// saves keeps what arrived. When nothing did, as after a failed build, the last run's folder stays as it is.
func saves(run *capture.Run, list *capture.List) error {
	if len(list.Captures) == 0 {
		return nil
	}
	fmt.Printf("capture: wrote %d pictures in %s\n", len(list.Captures), run.Out)
	return run.Save(list)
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
		if !has(list, func(one capture.Shot) bool { return one.Name() == shot.Name() }) {
			lost = append(lost, shot.Name())
		}
	}
	return failsWith(slices.Compact(lost), list, config)
}

// failsWith adds each device with no picture to the moments that never arrived, and fails when there are any.
func failsWith(lost []string, list *capture.List, config *capture.Config) error {
	for _, size := range config.Sizes {
		if !has(list, func(one capture.Shot) bool { return one.Device == size.Folder }) {
			lost = append(lost, "any on "+size.Folder)
		}
	}
	if lost == nil {
		return nil
	}
	return fmt.Errorf("no picture of %s", strings.Join(lost, ", "))
}

// has is whether a test took such a shot, or said that its device has no such screen.
func has(list *capture.List, wanted func(capture.Shot) bool) bool {
	return slices.ContainsFunc(list.Absent, wanted) ||
		slices.ContainsFunc(list.Captures, func(one capture.Picture) bool { return wanted(one.Shot) })
}

// tells says which screens a device does not have, which is no fault.
func tells(absent []capture.Shot) {
	for _, shot := range absent {
		fmt.Printf("capture: %s has no %s on %s, in %s, as its test says\n", shot.Requirement, shot.Moment, shot.Device, shot.Look)
	}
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
	run := &capture.Run{Config: config, Tests: tests, Looks: []string{"light", "dark"}, Out: ask.out, ByLook: true, Made: file.Pictures()}
	absent, err := takeFeatures(ctx, run, file)
	if err != nil {
		return err
	}
	framed, err := file.Frame(ctx, config, filepath.Join(ask.out, "frames"), absent)
	fmt.Printf("capture: wrote %d framed pictures in %s\n", framed, file.Pictures())
	return err
}

// takeFeatures saves a picture of each feature, or stops with each one that never arrived. It gives the ones
// that a device does not have.
func takeFeatures(ctx context.Context, run *capture.Run, file *release.File) ([]capture.Shot, error) {
	wanted := file.Wanted(run.Config, run.Looks)
	list, failed := run.Take(ctx, wanted)
	if list == nil {
		return nil, failed
	}
	if err := errors.Join(lost(list), failed); err != nil {
		return nil, err
	}
	list.Only(wanted)
	tells(list.Absent)
	return list.Absent, saves(run, list)
}

// lost names each requirement whose picture a release wants and no test left.
func lost(list *capture.List) error {
	faults := make([]error, len(list.Missing))
	for at, shot := range list.Missing {
		faults[at] = errors.New(shot.String())
	}
	return errors.Join(faults...)
}
