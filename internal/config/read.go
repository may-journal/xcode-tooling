package config

import (
	"cmp"
	"fmt"
	"path/filepath"
)

func readConfig(t thing) *Config {
	defer t.rest()
	return &Config{
		App:     must(t, "app", text),
		Title:   must(t, "title", text),
		Says:    must(t, "says", text),
		Paths:   readPaths(t.thing("paths", must(t, "paths", inside))),
		Labels:  readLabels(t.thing("labels", may(t, "labels", inside))),
		Devices: each(t, must(t, "devices", inside), itself, readDevice),
		Layouts: each(t, may(t, "layouts", inside), itself, readLayout),
		Parts:   readParts(t, "part", must(t, "parts", anyList), "screens"),
		Map:     readMap(t, must(t, "map", inside)),
		Screens: append(
			each(t, must(t, "screens", inside), itself, readScreen),
			each(t, may(t, "missing", inside), itself, readMissing)...),
	}
}

// itself names a thing by its own key.
func itself(key string) string { return key }

func readPaths(t thing) Paths {
	defer t.rest()
	for _, key := range []string{"pages", "requirements"} {
		if place := may(t, key, text); place != "" && !filepath.IsLocal(place) {
			t.fault("paths has a %s that is outside the app", key)
		}
	}
	return Paths{
		Pages:        orElse(t, "pages", "docs/journey"),
		Requirements: orElse(t, "requirements", "docs/requirements"),
		Site:         orElse(t, "site", ".build/journey"),
	}
}

func readLabels(t thing) Labels {
	defer t.rest()
	return Labels{
		Back:        orElse(t, "back", "Back to the map"),
		Choose:      orElse(t, "choose", "Choose a screen to look closer."),
		Missing:     orElse(t, "missing", "No picture yet"),
		Next:        orElse(t, "next", "Where to next"),
		Others:      orElse(t, "others", "On other devices"),
		Requirement: orElse(t, "requirement", "Requirement"),
		Where:       orElse(t, "where", "Where this is"),
	}
}

func orElse(t thing, key, usual string) string { return cmp.Or(may(t, key, text), usual) }

func readWords(t thing) Words {
	return Words{Title: must(t, "title", text), Says: must(t, "says", text)}
}

func readDevice(name string, t thing) Device {
	return Device{
		Name:    name,
		Title:   must(t, "title", text),
		Frame:   must(t, "frame", text),
		Width:   must(t, "width", number),
		Crop:    readCrop(t),
		Layout:  may(t, "layout", text),
		Swaps:   may(t, "words", ways),
		Changes: readChanges(t),
	}
}

// readCrop reads a width and a height.
func readCrop(t thing) []int {
	var crop []int
	for _, one := range may(t, "crop", anyList) {
		if side, ok := readNumber(one); ok {
			crop = append(crop, side)
		}
	}
	if t.has("crop") && len(crop) != 2 {
		t.fault("%s has a crop that is not a width and a height", t.name)
		return nil
	}
	return crop
}

func readLayout(name string, t thing) Layout {
	return Layout{Words: readWords(t), Name: name, Instead: may(t, "instead", ways), Changes: readChanges(t)}
}

// readChanges reads what a device or a layout says of a screen in its own way.
func readChanges(t thing) []Screen {
	named := func(screen string) string { return fmt.Sprintf("%s on %s", screen, t.name) }
	return each(t, may(t, "screens", inside), named, func(name string, t thing) Screen {
		return Screen{
			Name:        name,
			Words:       Words{Title: may(t, "title", text), Says: may(t, "says", text)},
			Requirement: may(t, "requirement", text),
			Leads:       may(t, "leads", ways),
			Branches:    may(t, "branches", names),
			Tap:         may(t, "tap", text),
		}
	})
}

func readScreen(name string, t thing) Screen {
	return Screen{
		Name:        name,
		Words:       readWords(t),
		Requirement: must(t, "requirement", text),
		Frame:       may(t, "frame", number),
		Leads:       must(t, "leads", ways),
		Branches:    may(t, "branches", names),
	}
}

func readMissing(name string, t thing) Screen {
	return Screen{
		Name:        name,
		Words:       readWords(t),
		Requirement: must(t, "requirement", text),
		Missing:     true,
		From:        may(t, "from", text),
		Tap:         may(t, "tap", text),
	}
}

// readParts reads the parts of the first page or of the map, each by its place.
func readParts(t thing, name string, parts []any, holds string) []Part {
	read := make([]Part, len(parts))
	for place, part := range parts {
		one := t.thing(fmt.Sprintf("%s %d", name, place+1), part)
		read[place] = Part{Words: readWords(one), Names: must(one, holds, names)}
		one.rest()
	}
	return read
}

func readMap(t thing, held *object) Map {
	if held == nil {
		return Map{}
	}
	one := t.thing("map", held)
	defer one.rest()
	read := Map{Headline: must(one, "headline", text), Says: must(one, "says", text)}
	read.Parts = readParts(t, "map part", must(one, "parts", anyList), "branches")
	if ink := may(one, "ink", inside); ink != nil {
		colors := t.thing("ink", ink)
		read.Ink = Ink{Light: must(colors, "light", text), Dark: must(colors, "dark", text)}
		colors.rest()
	}
	if outside := may(one, "outside", inside); outside != nil {
		words := t.thing("outside", outside)
		read.Outside = readWords(words)
		words.rest()
	}
	return read
}
