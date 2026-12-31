package app

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// tap is one thing the test did.
type tap struct{ Action, Label string }

// written is what a test wrote beside a picture. The builder has no use for where the parts are.
type written struct {
	Requirement, Moment, Step, After string
	Taps                             []tap
}

// fact is what the map reads of a picture's test: its step, the picture before it and what the test tapped between
// them. A picture that the app keeps has it in its note.
type fact struct {
	Step  string `json:"step,omitempty"`
	After string `json:"after,omitempty"`
	Says  string `json:"says,omitempty"`
}

// shot is one picture of the capture run, or one it did not take.
type shot struct{ Requirement, Moment, Device, Look, Picture, Places string }

func (s shot) name() string { return s.Requirement + "-" + s.Moment }

func names(shots []shot) string {
	all := make([]string, len(shots))
	for at, one := range shots {
		all[at] = one.name()
	}
	return strings.Join(all, ", ")
}

// captures is what the capture run left in its folder.
type captures struct {
	folder string
	// Captures are the pictures it took. A device could not take the Missing ones, and its app has no Absent ones.
	Captures, Missing, Absent []shot
	// NeverMatched are the paths of the tests that no device ran.
	NeverMatched []string
	facts        map[string]*fact
}

// readCaptures reads the folder of a capture run. With no run in it, there are no captures.
func readCaptures(folder string, store *store, faults *faults) (*captures, error) {
	read := &captures{folder: folder, facts: map[string]*fact{}}
	if err := read.list(store); err != nil {
		return nil, err
	}
	for _, one := range read.Captures {
		if err := read.check(one); err != nil {
			faults.add("%v", err)
		}
	}
	return read, nil
}

// list reads the run's own list of its pictures, if it is there.
func (c *captures) list(store *store) error {
	path := filepath.Join(c.folder, "captures.json")
	body, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, c); err != nil {
		return fmt.Errorf("%s %w: %v", path, ErrNotJSON, err)
	}
	c.Captures, c.Missing, c.Absent = some(c.Captures, store.shows), some(c.Missing, store.shows), some(c.Absent, store.shows)
	return nil
}

// check reads what the test wrote beside one picture, and stops on what is wrong with either.
func (c *captures) check(one shot) error {
	if !one.named() {
		return fmt.Errorf("captures.json has a picture of %q with no plain name or place", one.name())
	}
	picture, places := filepath.Join(c.folder, one.Picture), filepath.Join(c.folder, one.Places)
	if _, err := os.Stat(picture); err != nil {
		return fmt.Errorf("no capture at %s", picture)
	}
	if one.Places == "" {
		// The capture run can take a picture with nothing beside it.
		c.facts[one.Device+"/"+one.name()] = &fact{}
		return nil
	}
	return c.read(one, places)
}

// read keeps what the test wrote beside a picture, once it tells of that picture.
func (c *captures) read(one shot, places string) error {
	held, err := readWritten(places)
	if err != nil {
		return err
	}
	if told := held.Requirement + "-" + held.Moment; told != one.name() {
		return fmt.Errorf("%s tells of %s, not of %s", places, told, one.name())
	}
	c.facts[one.Device+"/"+one.name()] = &fact{held.Step, held.After, said(held.Taps)}
	return nil
}

// named says whether the names in the list are safe as files.
func (s shot) named() bool {
	return momentName.MatchString(s.name()) && filepath.IsLocal(s.Picture) && (s.Places == "" || filepath.IsLocal(s.Places))
}

func readWritten(path string) (*written, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no capture at %s", path)
	}
	read := &written{}
	if err := json.Unmarshal(body, read); err != nil {
		return nil, fmt.Errorf("%s %w: %v", path, ErrNotJSON, err)
	}
	return read, nil
}

// fact is what the run knows of a picture it took, or nil for one it did not take.
func (c *captures) fact(device, name string) *fact { return c.facts[device+"/"+name] }

// of are the device's captures.
func (c *captures) of(device string) []shot { return on(c.Captures, device) }

// on are the shots of one device.
func on(shots []shot, device string) []shot {
	return some(shots, func(one shot) bool { return one.Device == device })
}

// leaves says whether the app's own picture of a moment stays. It does when the run could not take that moment, or took
// nothing on the device or for the requirement.
func (c *captures) leaves(device, name string) bool {
	isIt := func(one shot) bool { return one.name() == name }
	switch {
	case slices.ContainsFunc(on(c.Absent, device), isIt):
		return false
	case slices.ContainsFunc(on(c.Missing, device), isIt):
		return true
	}
	return len(c.of(device)) == 0 || slices.ContainsFunc(c.NeverMatched, func(path string) bool { return testedBy(path) == numberOf(name) })
}

// testNumber is the requirement in a test's path, as in Requirements/NotesTests/test0102_3().
var testNumber = regexp.MustCompile(`\btest(\d{4})_(\d+)`)

func testedBy(path string) string {
	found := testNumber.FindStringSubmatch(path)
	if found == nil {
		return ""
	}
	return found[1] + "." + found[2]
}

// said is what the test did last, such as "Tap More, then Next to Caption".
func said(taps []tap) string {
	// A tap on something with no name tells a reader nothing. A step such as "go back" needs no name.
	taps = some(taps, func(one tap) bool { return one.Label != "" || one.Action != "tap" })
	// Two are enough to tell the way. More of them run out of their place on the map.
	taps = taps[max(0, len(taps)-2):]
	words := make([]string, len(taps))
	for at, one := range taps {
		words[at] = strings.TrimSpace(one.Action + " " + one.Label)
	}
	if len(taps) == 2 && taps[0].Action == taps[1].Action {
		words[1] = cmp.Or(taps[1].Label, words[1])
	}
	return capital(strings.Join(words, ", then "))
}
