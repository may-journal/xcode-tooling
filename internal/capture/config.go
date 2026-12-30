package capture

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ErrNoFile is a file that is not there, and ErrFaults is one with something to fix in it.
var (
	ErrNoFile = errors.New("no file")
	ErrFaults = errors.New("needs a fix")
)

// Pixels are across and down.
type Pixels struct{ Width, Height int }

// Size is one device of the app's screenshots config.
type Size struct {
	// Folder names the device.
	Folder string
	// Width is how wide its framed picture is.
	Width int
	// Screen is the corner of the capture that the app fills, when that is not all of it.
	Screen   *Pixels
	Platform string
	Test     string
	// Store is false for a device that the App Store has no pictures of.
	Store *bool
}

// Config is the app's screenshots config, which sets the devices and the brand.
type Config struct {
	Test  string
	Sizes []Size
	// held is the whole file, so a run passes on every key.
	held map[string]any
}

// ReadJSON reads a JSON file into a value.
func ReadJSON(path string, into any) error {
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w at %s", ErrNoFile, path)
	}
	if err != nil {
		return err
	}
	reader := json.NewDecoder(bytes.NewReader(body))
	reader.UseNumber()
	if err := reader.Decode(into); err != nil {
		return fmt.Errorf("%s %w: %w", path, ErrFaults, err)
	}
	return nil
}

// LoadConfig reads the app's screenshots config.
func LoadConfig(path string) (*Config, error) {
	c := &Config{}
	if err := ReadJSON(path, c); err != nil {
		return nil, err
	}
	if err := ReadJSON(path, &c.held); err != nil {
		return nil, err
	}
	if fault := c.fault(); fault != "" {
		return nil, fmt.Errorf("%s %w: %s", path, ErrFaults, fault)
	}
	return c, nil
}

func (c *Config) fault() string {
	if len(c.Sizes) == 0 {
		return "it sets no sizes"
	}
	for at, size := range c.Sizes {
		if !isPlain(size.Folder) {
			return fmt.Sprintf("size %d needs a folder with a plain name", at+1)
		}
		if c.target(size) == "" {
			return fmt.Sprintf("%s has no test, whose first part names the tests' target", size.Folder)
		}
	}
	return ""
}

// isPlain is whether a name stays in the folder it is put in.
func isPlain(name string) bool {
	return name != "" && name == filepath.Base(name) && filepath.IsLocal(name)
}

// ForStore is the config without the devices that the App Store has no pictures of.
func (c *Config) ForStore() *Config {
	store := &Config{Test: c.Test, held: maps.Clone(c.held)}
	var held []any
	for at, size := range c.Sizes {
		if size.Store == nil || *size.Store {
			store.Sizes = append(store.Sizes, size)
			held = append(held, c.held["sizes"].([]any)[at])
		}
	}
	store.held["sizes"] = held
	return store
}

// target is the one whose tests a device runs. Only a Mac has its own.
func (c *Config) target(size Size) string {
	test := c.Test
	if size.Platform == "mac" && size.Test != "" {
		test = size.Test
	}
	target, _, _ := strings.Cut(test, "/")
	return target
}

// ShotIn names the folder of the capture script that holds a device in a look.
func ShotIn(device, look string) string { return device + "." + look }

// sized is every size of the config in each look, changed by change.
func (c *Config) sized(looks []string, change func(Size, map[string]any)) []any {
	var all []any
	for _, look := range looks {
		for at, size := range c.Sizes {
			one := maps.Clone(c.held["sizes"].([]any)[at].(map[string]any))
			one["folder"], one["look"] = ShotIn(size.Folder, look), look
			change(size, one)
			all = append(all, one)
		}
	}
	return all
}

// forRun is the config of a run of these tests alone, which takes bare pictures.
func (c *Config) forRun(tests []Test, looks []string) map[string]any {
	run := maps.Clone(c.held)
	run["bare"] = true
	if run["output"] == nil {
		// The capture script asks where its framed pictures go, though a bare run has none.
		run["output"] = RawFolder
	}
	run["test"] = asked(c.target(Size{}), tests)
	run["sizes"] = c.sized(looks, func(size Size, one map[string]any) {
		if size.Platform == "mac" {
			one["test"] = asked(c.target(size), tests)
		}
	})
	return run
}

// asked is the tests as xcodebuild names them in a target, with a space between them.
func asked(target string, tests []Test) string {
	names := make([]string, len(tests))
	for at, test := range tests {
		names[at] = target + "/" + test.Path
	}
	return strings.Join(slices.Compact(names), " ")
}

// ForFrames is the config that puts these frames in the app's brand, from the captures in one look.
func (c *Config) ForFrames(look string, frames []string) map[string]any {
	run := maps.Clone(c.held)
	run["sizes"] = c.sized([]string{look}, func(Size, map[string]any) {})
	brand, _ := run["brand"].(map[string]any)
	keywords, _ := brand["keywords"].(map[string]any)
	if keywords == nil {
		return run
	}
	// The compose tool stops at a keyword of a frame it does not draw, such as a numbered one.
	keywords = maps.Clone(keywords)
	maps.DeleteFunc(keywords, func(frame string, _ any) bool { return !slices.Contains(frames, frame) })
	brand = maps.Clone(brand)
	brand["keywords"] = keywords
	run["brand"] = brand
	return run
}

// WriteJSON saves a value as JSON, and makes its folder.
func WriteJSON(path string, value any) error {
	var body bytes.Buffer
	writer := json.NewEncoder(&body)
	writer.SetEscapeHTML(false)
	writer.SetIndent("", "  ")
	if err := writer.Encode(value); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body.Bytes(), 0o644)
}
