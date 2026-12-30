package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// capture is one new capture, and the picture it becomes.
type capture struct {
	from, to string
	device   config.Device
}

// saveCaptures keeps new captures, named <device>/<frame>.png, once every one of a device's is there.
func saveCaptures(ctx context.Context, c *config.Config, folder string) error {
	if folder == "" {
		return nil
	}
	captures := capturesIn(c, folder)
	if err := captured(c, folder, captures); err != nil {
		return err
	}
	for _, one := range captures {
		if err := picture.Save(ctx, one.from, one.to, one.device.Width, one.device.Crop); err != nil {
			return err
		}
	}
	return nil
}

func namesOf(devices []config.Device) []string {
	names := make([]string, len(devices))
	for at, device := range devices {
		names[at] = device.Name
	}
	return names
}

// captured names every capture that is not there, or the folder when it has none for any device.
func captured(c *config.Config, folder string, captures []capture) error {
	if len(captures) == 0 {
		return fmt.Errorf("no captures of %s in %s", strings.Join(namesOf(c.Devices), " or "), folder)
	}
	from := make([]string, len(captures))
	for at, one := range captures {
		from[at] = one.from
	}
	if lost := lostOf(from); lost != nil {
		return fmt.Errorf("no capture at %s", strings.Join(lost, ", "))
	}
	return nil
}

func capturesIn(c *config.Config, folder string) []capture {
	var all []capture
	for _, device := range c.Devices {
		if !exists(filepath.Join(folder, device.Name)) {
			continue
		}
		for _, screen := range journey.OnDevice(c, device) {
			from := filepath.Join(folder, device.Name, strconv.Itoa(screen.Frame)+".png")
			all = append(all, capture{from, c.Picture(device.Name, screen.Name), device})
		}
	}
	return all
}

// pictured names every picture the config asks for that is not there.
func pictured(c *config.Config) error {
	var asked []string
	for _, device := range c.Devices {
		for _, screen := range journey.OnDevice(c, device) {
			asked = append(asked, c.Picture(device.Name, screen.Name))
		}
	}
	if lost := lostOf(asked); lost != nil {
		return fmt.Errorf("no picture at %s", strings.Join(lost, ", "))
	}
	return nil
}

// lostOf is the paths with no file, or nil.
func lostOf(paths []string) []string {
	lost := slices.DeleteFunc(paths, exists)
	if len(lost) == 0 {
		return nil
	}
	return lost
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
