// Package config reads an app's journey: its screens, what to tap between them, its devices and its words.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Config is one app's journey, in the order its file tells it.
type Config struct {
	// Path is where the file is, from the app's root. The pictures are beside it.
	Path string
	// App names the app, on the map's bar and in its window's title.
	App string
	// Title is what the journey is called, which leads every breadcrumb.
	Title string
	// Says is one line under the title of the first page.
	Says    string
	Paths   Paths
	Labels  Labels
	Devices []Device
	Layouts []Layout
	// Parts are the first page's, each with its screens.
	Parts   []Part
	Map     Map
	Screens []Screen
}

// Paths are the places the app keeps things, from its root.
type Paths struct{ Pages, Requirements, Site string }

// Labels are the words a reader sees that are not about one app. An app can say any of them its own way.
type Labels struct{ Back, Choose, Missing, Next, Others, Requirement, Where string }

// Words are a title and one line under it.
type Words struct{ Title, Says string }

// Way is a way on: the screen it leads to, and what to tap.
type Way struct{ To, Says string }

// Ways are the ways on from a screen, in order.
type Ways []Way

// Find is what to tap to reach a screen, if any way leads to it.
func (w Ways) Find(to string) (string, bool) {
	for _, way := range w {
		if way.To == to {
			return way.Says, true
		}
	}
	return "", false
}

// Screen is one screen, or one with no picture yet.
type Screen struct {
	Words
	Name        string
	Requirement string
	// Frame is the number of its capture.
	Frame int
	Leads Ways
	// Branches picks the ways on that the map draws. Without any, it draws them all.
	Branches []string
	// Missing is a screen with no picture yet. It is From another, where Tap says how to reach it, or from none.
	Missing   bool
	From, Tap string
}

// Part is a part of the first page or of the map, with its screens.
type Part struct {
	Words
	Names []string
}

// Device is one device, with what it says and shows in its own way.
type Device struct {
	Name, Title string
	// Frame is how the map draws it: phone, fold-closed, fold-open, tablet or window.
	Frame string
	// Width is how wide its pictures are saved.
	Width int
	// Crop is the size of the window its captures were taken in, when that is not the whole screen.
	Crop    []int
	Layout  string
	Swaps   Ways
	Changes []Screen
}

// Layout is what a kind of device shows differently.
type Layout struct {
	Words
	Name string
	// Instead names the screens it has no use for, each with the one that stands in for it.
	Instead Ways
	Changes []Screen
}

// Map is what the map says, beside its screens.
type Map struct {
	Headline, Says string
	Ink            Ink
	Parts          []Part
	// Outside is the part for what no screen leads to.
	Outside Words
}

// Ink is the color of the map's line on a light screen and on a dark one.
type Ink struct{ Light, Dark string }

// ErrNoFile is a config that is not there, and ErrNotJSON is one that can't be read.
var (
	ErrNoFile  = errors.New("no config")
	ErrNotJSON = errors.New("not JSON")
)

// Load reads the config and names every fault in how it is written. A fault leaves a blank, so the rest can still be read.
func Load(path string) (*Config, []string, error) {
	path = fromRoot(path)
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("%w at %s; name it in JOURNEY_CONFIG", ErrNoFile, path)
	}
	defer file.Close()
	told, err := parse(file)
	if err != nil {
		return nil, nil, fmt.Errorf("%s is %w: %v", path, ErrNotJSON, err)
	}
	faults := &reader{}
	read := readConfig(faults.thing("the config", told))
	read.Path = path
	return read, faults.faults, nil
}

// fromRoot is the path as the app's root sees it, so the pages say the same on every machine.
func fromRoot(path string) string {
	if root, err := os.Getwd(); err == nil && filepath.IsAbs(path) {
		if inside, err := filepath.Rel(real(root), real(path)); err == nil {
			return inside
		}
	}
	return filepath.Clean(path)
}

// real is a path with no link in it, or the path itself when it is not there.
func real(path string) string {
	if found, err := filepath.EvalSymlinks(path); err == nil {
		return found
	}
	return path
}

// Picture is where a screen's picture is. The first device's are beside the config, and each other one has a folder.
func (c *Config) Picture(device, name string) string {
	folder := filepath.Dir(c.Path)
	if device != c.Devices[0].Name {
		folder = filepath.Join(folder, device)
	}
	return filepath.Join(folder, name+".jpg")
}

// LayoutOf is what a device's layout changes, or nothing.
func (c *Config) LayoutOf(device Device) Layout {
	for _, layout := range c.Layouts {
		if layout.Name == device.Layout {
			return layout
		}
	}
	return Layout{}
}
