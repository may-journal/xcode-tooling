// Package config is what a map shows of an app: its devices, their screens and what to tap between them.
// The package app reads it from the app's requirement docs, its journey diagram and its tests, and nobody writes it.
package config

import (
	"fmt"
	"path/filepath"
)

// Config is one app's journey.
type Config struct {
	// App names the app, on the map's bar and in its window's title.
	App string
	// Title is what the journey is called, which leads every breadcrumb.
	Title string
	// Headline is the map's own, with one line under it in Says.
	Headline, Says string
	Labels         Labels
	Ink            Ink
	// Pictures is the folder that holds a folder of pictures for each device.
	Pictures string
	Devices  []Device
	// Groups are the parts of the map, one for each requirement doc, in the order of the journey diagram.
	Groups []Group
	// Waiting are the requirements that no device has a picture of, in that order too. Only an app's own map has them.
	Waiting []Waiting
}

// Labels are the words a reader sees that are not about one app.
type Labels struct{ Back, Choose, Next, Requirement, Where string }

// Words are a title and what is said under it.
type Words struct{ Title, Says string }

// Group is one requirement doc, by its number.
type Group struct {
	Words
	Name string
}

// Waiting is a requirement doc with the ones in it that wait for a picture.
type Waiting struct {
	Group
	Requirements []Requirement
}

// Requirement is one requirement, by its number.
type Requirement struct{ Number, Name string }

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

// Screen is one moment of a requirement, with its picture.
type Screen struct {
	Words
	Name        string
	Requirement string
	Group       string
	Leads       Ways
}

// Device is one device with its screens, of which the first is what the app opens on.
type Device struct {
	Name, Title string
	// Frame is how the map draws it: phone, fold-closed, fold-open, tablet or window.
	Frame string
	// Width is how wide its pictures are saved.
	Width int
	// Swaps are the words the device says in place of others, such as click for tap.
	Swaps   Ways
	Screens []Screen
}

// Ink is the color of the map's line on a light page and on a dark one.
type Ink struct{ Light, Dark string }

// Lacks says how many requirements have no picture, or nothing when each has one.
func (c *Config) Lacks() string {
	count := 0
	for _, doc := range c.Waiting {
		count += len(doc.Requirements)
	}
	switch count {
	case 0:
		return ""
	case 1:
		return "1 requirement has no picture yet"
	}
	return fmt.Sprintf("%d requirements have no picture yet", count)
}

// Picture is where a screen's picture is.
func (c *Config) Picture(device, name string) string {
	return filepath.Join(c.Pictures, device, name+".jpg")
}
