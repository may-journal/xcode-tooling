package app

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// store is what the map reads of the app's capture config.
type store struct {
	Scheme string
	Sizes  []size
	Tokens string
	Brand  struct{ Keyword *tint }
}

// size is one device of the capture config. Capture is the whole picture, and Screen the window cut from it.
type size struct {
	Folder, Title, Device, Platform string
	picture.Size
	Capture, Screen picture.Size
}

func readStore(path string) (*store, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: no capture config at %s", ErrNoFile, path)
	}
	read := &store{}
	if err := json.Unmarshal(body, read); err != nil {
		return nil, fmt.Errorf("%s %w: %v", path, ErrNotJSON, err)
	}
	return read, nil
}

// plainName is a name that is safe as a folder, as an address and in the style.
var plainName = regexp.MustCompile(`^[A-Za-z0-9][\w-]*$`)

// devices are the sizes as the map draws them. A size of no store picture can leave its width out, so it is measured.
func (s *store) devices(measure func(string) picture.Size, faults *faults) []config.Device {
	if len(s.Sizes) == 0 {
		faults.add("%s has no sizes", storeFile)
	}
	s.checkNames(faults)
	all := make([]config.Device, len(s.Sizes))
	for at, one := range s.Sizes {
		if one.screen() == (picture.Size{}) {
			one.Size = measure(one.Folder)
		}
		all[at] = one.asDevice()
	}
	return all
}

// checkNames names each folder that is no plain name, or that two sizes have.
func (s *store) checkNames(faults *faults) {
	seen := map[string]bool{}
	for _, one := range s.Sizes {
		if seen[one.Folder] {
			faults.add("two sizes have the folder %s", one.Folder)
		}
		if !plainName.MatchString(one.Folder) {
			faults.add("the size %q has no plain folder name; use letters, digits, - and _", one.Folder)
		}
		seen[one.Folder] = true
	}
}

// drawn is how the map draws one kind of device.
type drawn struct {
	// width is how wide its pictures are saved, which is about twice what a page shows.
	width int
	// usual is the size of a screen with no size and no picture to measure.
	usual picture.Size
}

var frames = map[string]drawn{
	"phone":       {804, picture.Size{Width: 1206, Height: 2622}},
	"fold-closed": {960, picture.Size{Width: 1398, Height: 2034}},
	"fold-open":   {1200, picture.Size{Width: 1902, Height: 1338}},
	"tablet":      {1100, picture.Size{Width: 2064, Height: 2752}},
	"window":      {1280, picture.Size{Width: 1440, Height: 900}},
}

func (s size) asDevice() config.Device {
	kind := s.frame()
	device := config.Device{Name: s.Folder, Title: s.title(), Frame: kind, Width: frames[kind].width, Size: s.screen()}
	if device.Size == (picture.Size{}) {
		device.Size = frames[kind].usual
	}
	if kind == "window" {
		device.Swaps = config.Ways{{To: "Tap", Says: "Click"}, {To: "tap", Says: "click"}, {To: "taps", Says: "clicks"}, {To: "tapped", Says: "clicked"}}
	}
	return device
}

// screen is how big the device's own screen is, or its window.
func (s size) screen() picture.Size {
	for _, one := range []picture.Size{s.Screen, s.Capture} {
		if one != (picture.Size{}) {
			return one
		}
	}
	return s.Size
}

// title is the size's own, or its folder as Apple writes it.
func (s size) title() string {
	if s.Title != "" {
		return s.Title
	}
	words := strings.FieldsFunc(s.Folder, func(letter rune) bool { return letter == '-' || letter == '_' })
	for at, word := range words {
		if known, ok := map[string]string{"iphone": "iPhone", "ipad": "iPad"}[strings.ToLower(word)]; ok {
			words[at] = known
		}
	}
	return capital(strings.Join(words, " "))
}

// frame tells a kind of device by its platform, its simulator and the shape of its screen. A window cut from an iPad
// stands in for a phone that folds.
func (s size) frame() string {
	cut := s.Screen != (picture.Size{}) && s.Screen != s.Capture
	switch {
	case s.Platform == "mac":
		return "window"
	case strings.HasPrefix(s.Device, "iPad") && !cut:
		return "tablet"
	}
	return phoneFrame(s.screen())
}

// phoneFrame tells a phone from one that folds, whose screen is nearer to a square.
func phoneFrame(screen picture.Size) string {
	long, short := max(screen.Width, screen.Height), min(screen.Width, screen.Height)
	switch {
	case 10*long >= 18*short:
		return "phone"
	case screen.Width > screen.Height:
		return "fold-open"
	}
	return "fold-closed"
}

// capital is the words with a capital first letter, unless the word has one of its own, such as iPhone.
func capital(words string) string {
	first, _, _ := strings.Cut(words, " ")
	if words == "" || strings.ToLower(first) != first {
		return words
	}
	letters := []rune(words)
	return strings.ToUpper(string(letters[0])) + string(letters[1:])
}
