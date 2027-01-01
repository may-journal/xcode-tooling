package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/may-journal/xcode-tooling/internal/picture"
)

// factOf is what the capture run says of a picture, or else what the note in the app's own one says.
func (a *App) factOf(device, name string) *fact {
	if held := a.captures.fact(device, name); held != nil {
		return held
	}
	if held := noted(filepath.Join(Pictures, device, name+".jpg")); held != nil {
		return held
	}
	a.bare[device] = append(a.bare[device], name)
	return nil
}

// noted reads the note in one of the app's own pictures, or nothing from one with no note or a broken one.
func noted(path string) *fact {
	// A picture that can't be read has no note either, and stops the build by its size.
	body, _ := os.ReadFile(path)
	var held *fact
	if json.Unmarshal([]byte(picture.Note(body)), &held) != nil {
		return nil
	}
	return held
}

// note is what a capture's picture keeps for a map that is built without the captures. An app can publish its pictures,
// so what the test tapped is only in the ones whose WHEN does not say it.
func (a *App) note(device, name string) (string, error) {
	l := &linker{moments: a.held[device]}
	held := l.find(name)
	kept := *held.fact
	if held.moves(l.find(held.after())) {
		kept.Says = ""
	}
	body, err := json.Marshal(kept)
	return string(body), err
}
