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
	return takeEach(ctx, &capture.Run{Config: config, Tests: tests, Looks: []string{"light"}, Out: ask.out})
}

// takeEach saves each picture that a run's tests leave, and then fails with what failed.
func takeEach(ctx context.Context, run *capture.Run) error {
	list, failed := run.Take(ctx, nil)
	if list == nil {
		return failed
	}
	defer tells(list.Absent, run.Config)
	return errors.Join(saves(run, list), failed, never(list, run))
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
	if ask.past && !config.Second.IsIn(".") {
		config.Second = nil
	}
	tests, err := capture.Tests(".", config.Second)
	return config, tests, err
}

// never says what each device lacks, and fails with each moment that no device has and each device with no picture.
func never(list *capture.List, run *capture.Run) error {
	var lost []string
	for _, shot := range list.Missing {
		fmt.Fprintln(os.Stderr, "capture:", shot)
		if !has(list, func(one capture.Shot) bool { return one.Name() == shot.Name() }) {
			lost = append(lost, shot.Name())
		}
	}
	return failsWith(slices.Compact(lost), list, run)
}

// failsWith adds each device that ran a test and has no picture, and fails when anything is lost.
func failsWith(lost []string, list *capture.List, run *capture.Run) error {
	for _, size := range run.Config.Sizes {
		if !run.IsIdle(size) && !has(list, func(one capture.Shot) bool { return one.Device == size.Folder }) {
			lost = append(lost, "any on "+size.Folder)
		}
	}
	if lost == nil {
		return nil
	}
	return fmt.Errorf("no picture of %s", strings.Join(lost, ", "))
}

func has(list *capture.List, wanted func(capture.Shot) bool) bool {
	return slices.ContainsFunc(list.Captures, func(one capture.Picture) bool { return wanted(one.Shot) })
}

// tells ends a run with what is absent from each device, so somebody sees when a test no longer reaches a screen.
func tells(absent []capture.Shot, config *capture.Config) {
	if len(absent) > 0 {
		fmt.Println("capture: absent, where a moment that another device has is no fault:")
	}
	for _, size := range config.Sizes {
		if names := absentOn(size.Folder, absent); names != nil {
			fmt.Printf("  %s: %s\n", size.Folder, strings.Join(names, ", "))
		}
	}
}

func absentOn(device string, absent []capture.Shot) []string {
	var names []string
	for _, shot := range absent {
		if shot.Device == device {
			names = append(names, shot.Name()+" in "+shot.Look)
		}
	}
	return names
}

// bothLooks are the ones a release has pictures in.
var bothLooks = []string{"light", "dark"}

// takeRelease takes a release's moments, light and dark, and frames the ones for the App Store.
func takeRelease(ctx context.Context, ask asked) error {
	run, file, err := readRelease(ask)
	if err != nil {
		return err
	}
	return takeAndFrame(ctx, run, file)
}

// readRelease reads a release file, and makes a run of the tests it names.
func readRelease(ask asked) (*capture.Run, *release.File, error) {
	file, err := release.Load(ask.release)
	if err != nil {
		return nil, nil, err
	}
	config, all, err := readApp(ask)
	if err != nil {
		return nil, nil, err
	}
	tests, err := file.Tests(all)
	if err != nil {
		return nil, nil, err
	}
	return &capture.Run{Config: config.ForStore(), Tests: tests, Looks: bothLooks, Out: ask.out, ByLook: true, Made: file.Pictures()}, file, nil
}

func takeAndFrame(ctx context.Context, run *capture.Run, file *release.File) error {
	list, err := takeFeatures(ctx, run, file)
	if list != nil {
		defer tells(list.Absent, run.Config)
	}
	if err != nil {
		return err
	}
	framed, err := file.Frame(ctx, run.Config, filepath.Join(run.Out, "frames"), list.Absent)
	fmt.Printf("capture: wrote %d framed pictures in %s\n", framed, file.Pictures())
	return err
}

// takeFeatures saves a picture of each feature, or stops with each one that never arrived.
func takeFeatures(ctx context.Context, run *capture.Run, file *release.File) (*capture.List, error) {
	wanted := file.Wanted(run.Config, run.Looks)
	list, failed := run.Take(ctx, wanted)
	if list == nil {
		return nil, failed
	}
	if err := errors.Join(lost(list), failed); err != nil {
		return list, err
	}
	list.Only(wanted)
	return list, saves(run, list)
}

// lost names each requirement whose picture a release wants and no test left.
func lost(list *capture.List) error {
	faults := make([]error, len(list.Missing))
	for at, shot := range list.Missing {
		faults[at] = errors.New(shot.String())
	}
	return errors.Join(faults...)
}
