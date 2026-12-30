// Package site builds an app's map of its screens, as a folder of static files any site can serve from any path.
package site

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

//go:embed page
var sources embed.FS

// widths are how wide each frame's picture is saved: twice its width on the map, then in a page that is one file.
var widths = map[string]struct{ small, light int }{
	"phone":       {420, 640},
	"fold-closed": {460, 640},
	"fold-open":   {640, 900},
	"tablet":      {480, 900},
	"window":      {720, 900},
}

// Built is what a build made.
type Built struct{ Screens, Devices int }

// site is one app's map, ready to write.
type site struct {
	devices []*device
	// files are every file of the map but its pictures, by name.
	files map[string][]byte
}

func newSite(c *config.Config) (*site, error) {
	devices, err := newDevices(c)
	if err != nil {
		return nil, err
	}
	files, err := newFiles(c, devices)
	return &site{devices, files}, err
}

// Build writes the map into the folder out: its page, its style, its code, its data and its pictures.
func Build(c *config.Config, out string) (Built, error) {
	made, err := newSite(c)
	if err != nil {
		return Built{}, err
	}
	places, folder := placesOf(made.devices), openFolder(c, out)
	if err := folder.clash(places, made.files); err != nil {
		return Built{}, err
	}
	return Built{Screens: len(places) / 2, Devices: len(made.devices)}, folder.fill(c, places, made.files)
}

func newDevices(c *config.Config) ([]*device, error) {
	devices := make([]*device, len(c.Devices))
	for at, one := range c.Devices {
		read, err := newDevice(c, one)
		if err != nil {
			return nil, err
		}
		devices[at] = read
	}
	return devices, nil
}

// newFiles is every file of the map but its pictures, by name.
func newFiles(c *config.Config, devices []*device) (map[string][]byte, error) {
	page, err := newPage(c)
	if err != nil {
		return nil, err
	}
	data, err := newData(c, devices)
	if err != nil {
		return nil, err
	}
	style, err := newStyle(c)
	if err != nil {
		return nil, err
	}
	code, err := sources.ReadFile("page/journey.js")
	return map[string][]byte{"index.html": page, "data.js": data, "journey.css": style, "journey.js": code}, err
}

func newPage(c *config.Config) ([]byte, error) {
	says := func(words string) func() string { return func() string { return words } }
	page, err := template.New("index.html").Funcs(template.FuncMap{
		// The headline's own full stop has no place in a window's title.
		"app": says(c.App), "title": says(strings.TrimSuffix(c.Map.Headline, ".")), "says": says(c.Map.Says),
	}).ParseFS(sources, "page/index.html")
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := page.Execute(&out, nil); err != nil {
		return nil, fmt.Errorf("writing the page: %w", err)
	}
	return out.Bytes(), nil
}

func newData(c *config.Config, devices []*device) ([]byte, error) {
	whole := atlas{App: c.App, Title: c.Title, Headline: c.Map.Headline}
	for _, one := range devices {
		whole.Variants = append(whole.Variants, pair[*variant]{one.Name, one.variant(c)})
	}
	// Marshal writes < as an escape, so a closing tag in the app's words can't end the script they are in.
	told, err := json.Marshal([]atlas{whole})
	if err != nil {
		return nil, fmt.Errorf("writing the data: %w", err)
	}
	return fmt.Appendf(nil, "const MAPS = %s;\n", told), nil
}

// newStyle is the page's style, with the app's own ink at the end of it.
func newStyle(c *config.Config) ([]byte, error) {
	style, err := sources.ReadFile("page/journey.css")
	if ink := c.Map.Ink; ink.Light != "" {
		const own = ":root { --ink: %s; }\n@media (prefers-color-scheme: dark) { :root { --ink: %s; } }\n"
		style = fmt.Appendf(style, own, ink.Light, ink.Dark)
	}
	return style, err
}

// OneFile writes the whole map as one page, with a light copy of each picture inside it.
func OneFile(c *config.Config, path string) error {
	made, err := newSite(c)
	if err != nil {
		return err
	}
	pictures, err := lightPictures(c, placesOf(made.devices))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, inlined(made.files, pictures), 0o644)
}

// inlined is the page with each file it asks for written into it.
func inlined(files map[string][]byte, pictures []byte) []byte {
	return []byte(strings.NewReplacer(
		`<link rel="stylesheet" href="journey.css" />`, "<style>"+string(files["journey.css"])+"</style>",
		`<script src="data.js"></script>`, "<script>const INSIDE = "+string(pictures)+";\n"+string(files["data.js"])+"</script>",
		`<script src="journey.js"></script>`, "<script>"+string(files["journey.js"])+"</script>",
	).Replace(string(files["index.html"])))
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

// lightPictures is a light copy of each picture as an address that holds it, by its device and screen, in JSON.
func lightPictures(c *config.Config, places []place) ([]byte, error) {
	folder, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	inside := map[string]string{}
	for _, one := range places {
		if one.scale == "small" {
			continue
		}
		body, err := one.lighter(c, filepath.Join(folder, "light.jpg"))
		if err != nil {
			return nil, err
		}
		inside[one.device+"/"+one.screen] = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(body)
	}
	return json.Marshal(inside)
}

func (p place) lighter(c *config.Config, light string) ([]byte, error) {
	if err := picture.Shrink(c.Picture(p.device, p.screen), light, widths[p.frame].light, 40); err != nil {
		return nil, err
	}
	return os.ReadFile(light)
}
