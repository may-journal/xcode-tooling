// Package site builds an app's map of its screens, as a folder of static files any site can serve from any path.
package site

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

//go:embed page check
var sources embed.FS

var templates = template.Must(template.ParseFS(sources, "page/templates/*.tmpl"))

// widths are how wide each frame's picture is saved: twice its width on the map, then in a page that is one file.
var widths = map[string]struct{ small, light int }{
	"phone":       {420, 640},
	"fold-closed": {460, 640},
	"fold-open":   {640, 900},
	"tablet":      {480, 900},
	"window":      {720, 900},
}

// Built is what a build made.
type Built struct{ Screens, Missing, Devices int }

// Build writes the map into the folder out: its page, its style, its code and its pictures.
func Build(ctx context.Context, c *config.Config, out string) (Built, error) {
	shown, err := newPage(ctx, c, false)
	if err != nil {
		return Built{}, err
	}
	body, err := render(shown)
	if err != nil {
		return Built{}, err
	}
	files := map[string][]byte{"index.html": body, "journey.css": []byte(shown.Style), "journey.js": []byte(shown.Script)}
	places, folder := placesOf(shown.Devices), openFolder(out)
	if err := folder.clash(places, files); err != nil {
		return Built{}, err
	}
	built := Built{Screens: len(places) / 2, Devices: len(shown.Devices)}
	for _, one := range shown.Devices {
		built.Missing += len(one.Screens)
	}
	built.Missing -= built.Screens
	return built, folder.fill(ctx, c, places, files)
}

// OneFile writes the whole map as one page, with a light copy of each picture inside it.
func OneFile(ctx context.Context, c *config.Config, path string) error {
	shown, err := newPage(ctx, c, true)
	if err != nil {
		return err
	}
	if shown.Pictures, err = lightPictures(ctx, c, shown.Devices); err != nil {
		return err
	}
	body, err := render(shown)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

func newPage(ctx context.Context, c *config.Config, whole bool) (*page, error) {
	devices, err := newDevices(c, whole)
	if err != nil {
		return nil, err
	}
	shown := &page{
		App: c.App,
		// The headline's own full stop has no place in a window's title.
		Name:     strings.TrimSuffix(c.Headline, "."),
		Headline: c.Headline,
		Says:     c.Says,
		Labels:   c.Labels,
		Devices:  devices,
		Whole:    whole,
	}
	if shown.Style, err = newStyle(c, devices); err != nil {
		return nil, err
	}
	shown.Script, err = newScript(ctx)
	return shown, err
}

func newDevices(c *config.Config, whole bool) ([]*device, error) {
	devices := make([]*device, len(c.Devices))
	for at, one := range c.Devices {
		read, err := newDevice(c, one, whole)
		if err != nil {
			return nil, err
		}
		devices[at] = read
	}
	return devices, nil
}

func render(shown *page) ([]byte, error) {
	var out bytes.Buffer
	if err := templates.ExecuteTemplate(&out, "page.html.tmpl", shown); err != nil {
		return nil, fmt.Errorf("writing the page: %w", err)
	}
	return out.Bytes(), nil
}

// place is where one picture goes in the site, and what it is made from.
type place struct{ path, device, screen, frame, scale string }

// placesOf is every picture of the map, large and small.
func placesOf(devices []*device) []place {
	var all []place
	for _, one := range devices {
		for _, node := range one.tree.Nodes {
			if node.Missing {
				continue
			}
			for _, scale := range []string{"large", "small"} {
				path := filepath.Join("img", one.Name, scale, node.Name+".jpg")
				all = append(all, place{path, one.Name, node.Name, one.Frame, scale})
			}
		}
	}
	return all
}

// lightPictures is a light copy of each picture, with the address that holds it.
func lightPictures(ctx context.Context, c *config.Config, devices []*device) ([]shared, error) {
	folder, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	var all []shared
	for _, one := range placesOf(devices) {
		if one.scale == "small" {
			continue
		}
		light, err := one.lighter(ctx, c, filepath.Join(folder, "light.jpg"))
		if err != nil {
			return nil, err
		}
		all = append(all, light)
	}
	return all, nil
}

func (p place) lighter(ctx context.Context, c *config.Config, light string) (shared, error) {
	one := shared{Address: p.device + "/" + p.screen}
	if err := picture.Shrink(ctx, c.Picture(p.device, p.screen), light, widths[p.frame].light, 40); err != nil {
		return one, err
	}
	size, err := picture.Measure(light)
	if err != nil {
		return one, err
	}
	body, err := os.ReadFile(light)
	one.Size, one.Source = size, template.URL("data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString(body))
	return one, err
}
