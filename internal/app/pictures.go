package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// momentName is a picture's name: its requirement, then its moment, such as 0101.2-open.
var momentName = regexp.MustCompile(`^(\d{4}\.\d+)-[A-Za-z0-9][\w-]*$`)

// kept are the names of the pictures the app has of a device. A file with any other name is the app's own.
func kept(device string) []string {
	// Every picture that matches the pattern is there to read, and a folder that is not there has none.
	files, _ := filepath.Glob(filepath.Join(pictures, device, "*.jpg"))
	names := make([]string, len(files))
	for at, file := range files {
		names[at] = strings.TrimSuffix(filepath.Base(file), ".jpg")
	}
	return some(names, momentName.MatchString)
}

// shown are the names of the pictures the map shows of a device. With fresh, they are the ones of the capture run, or
// the app's own where the run could not take one.
func (a *App) shown(device string, fresh bool) []string {
	names := kept(device)
	taken, ran := a.captures.of(device)
	if !ran || !fresh {
		return names
	}
	names = some(names, func(name string) bool { return a.captures.lacks(device, name) })
	for _, one := range taken {
		names = append(names, one.name())
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// Changes is how many pictures a save replaced or added, how many it dropped and how many it left as they were.
type Changes struct{ Saved, Dropped, Same int }

// Save keeps the captures as the app's own pictures, and drops each picture whose moment is gone. It makes them all
// first, so one that fails changes nothing.
func (a *App) Save(ctx context.Context) (Changes, error) {
	var changes Changes
	work, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return changes, err
	}
	defer os.RemoveAll(work)
	for _, device := range a.Config.Devices {
		err = errors.Join(err, a.shrink(ctx, work, device))
	}
	if err != nil {
		return changes, err
	}
	for _, device := range a.Config.Devices {
		err = errors.Join(err, a.replace(work, device.Name, &changes))
	}
	return changes, err
}

// measure is the size of a picture of the device, from the capture run or from the app, or no size without one.
func (a *App) measure(device string) picture.Size {
	var files []string
	taken, _ := a.captures.of(device)
	for _, one := range taken {
		files = append(files, filepath.Join(a.captures.folder, one.Picture))
	}
	for _, name := range kept(device) {
		files = append(files, filepath.Join(pictures, device, name+".jpg"))
	}
	for _, file := range files {
		if size, err := picture.Measure(file); err == nil {
			return size
		}
	}
	return picture.Size{}
}

// shrink makes a JPG of each capture of a device.
func (a *App) shrink(ctx context.Context, work string, device config.Device) error {
	taken, _ := a.captures.of(device.Name)
	for _, one := range taken {
		from, to := filepath.Join(a.captures.folder, one.Picture), filepath.Join(work, device.Name, one.name()+".jpg")
		if err := picture.Save(ctx, from, to, device.Width); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) replace(work, device string, changes *Changes) error {
	taken, ran := a.captures.of(device)
	if !ran {
		return nil
	}
	for _, one := range taken {
		from, to := filepath.Join(work, device, one.name()+".jpg"), a.Config.Picture(device, one.name())
		if picture.Same(from, to) {
			changes.Same++
			continue
		}
		if err := picture.Copy(from, to); err != nil {
			return err
		}
		changes.Saved++
	}
	return a.drop(device, changes)
}

// drop takes away each picture whose moment no test has any more.
func (a *App) drop(device string, changes *Changes) error {
	stays := a.shown(device, true)
	for _, name := range kept(device) {
		if slices.Contains(stays, name) {
			continue
		}
		if err := os.Remove(a.Config.Picture(device, name)); err != nil {
			return err
		}
		changes.Dropped++
	}
	return nil
}

// ErrCheckedIn is a config for the map in git.
var ErrCheckedIn = errors.New("the requirement docs and the tests are the config")

// CheckedIn stops on a config for the map that the app checked in. Anyone would have to keep it by hand.
func CheckedIn(ctx context.Context) error {
	if exec.CommandContext(ctx, "git", "rev-parse", "--is-inside-work-tree").Run() != nil {
		// Outside git, nothing is checked in.
		return nil
	}
	out, err := exec.CommandContext(ctx, "git", "ls-files", "--", ":(glob)**/journey.json", ":(glob)"+pictures+"/**/*.json").Output()
	if err != nil {
		return fmt.Errorf("asking git what is checked in: %w", err)
	}
	if found := strings.Fields(string(out)); len(found) > 0 {
		return fmt.Errorf("%s is checked in, but %w; run git rm on it", strings.Join(found, ", "), ErrCheckedIn)
	}
	return nil
}
