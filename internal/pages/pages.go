// Package pages writes an app's journey as Markdown, one page for each screen, for a reader on GitHub.
package pages

import (
	"bytes"
	"embed"
	"fmt"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
)

//go:embed templates
var sources embed.FS

var templates = template.Must(template.ParseFS(sources, "templates/*.tmpl"))

// Set is every page of one journey, ready to write.
type Set struct {
	config *config.Config
	tree   journey.Tree
	// made is the line that leads each page, which says who wrote it.
	made  string
	ready map[string][]byte
}

// screenPage and firstPage are what the templates read.
type screenPage struct {
	Made, Title, Crumbs, Says, Others, Elsewhere string
	Tables                                       []string
}

type firstPage struct {
	Made, Title, Says string
	Sections          []config.Words
}

// New makes every page in memory, so a fault leaves the ones in the app as they were.
func New(c *config.Config) (*Set, error) {
	s := &Set{
		config: c,
		tree:   journey.Grow(screens(c)),
		made:   fmt.Sprintf("<!-- Written by journey.sh from %s. Edit that file. -->", c.Path),
		ready:  map[string][]byte{},
	}
	for _, node := range s.tree.Nodes {
		if err := s.fill(node.Name, "screen.md.tmpl", s.screen(node)); err != nil {
			return nil, err
		}
	}
	return s, s.fill("README", "first.md.tmpl", s.first())
}

// screens are the config's own that have a picture.
func screens(c *config.Config) []config.Screen {
	var pictured []config.Screen
	for _, screen := range c.Screens {
		if !screen.Missing {
			pictured = append(pictured, screen)
		}
	}
	return pictured
}

func (s *Set) fill(name, page string, with any) error {
	var out bytes.Buffer
	if err := templates.ExecuteTemplate(&out, page, with); err != nil {
		return fmt.Errorf("writing the page %s: %w", name, err)
	}
	s.ready[name] = append(bytes.TrimRight(out.Bytes(), "\n"), '\n')
	return nil
}

// screen is one screen's page: its picture opens the first way on, and every way on stands beside or below it.
func (s *Set) screen(node *journey.Node) screenPage {
	cells := []cell{{node.Title, s.picture(node.Name, 300, node.Leads[0].To)}}
	for _, way := range node.Leads {
		cells = append(cells, cell{way.Says, s.picture(way.To, 150, way.To)})
	}
	beside := min(4, len(cells))
	return screenPage{
		Made:      s.made,
		Title:     node.Title,
		Crumbs:    s.crumbs(node),
		Says:      node.Says + " " + s.requirement(node.Requirement),
		Tables:    append([]string{table(cells[:beside])}, tables(cells[beside:], 5)...),
		Others:    s.config.Labels.Others,
		Elsewhere: s.elsewhere(node.Name),
	}
}

func (s *Set) crumbs(node *journey.Node) string {
	steps := []string{fmt.Sprintf("[%s](README.md)", s.config.Title)}
	for _, above := range node.Above() {
		steps = append(steps, fmt.Sprintf("[%s](%s.md)", above.Title, above.Name))
	}
	return strings.Join(append(steps, node.Title), " › ")
}

// elsewhere is the same screen on every other device that has it. Each picture opens at its full size.
func (s *Set) elsewhere(name string) string {
	var cells []cell
	for _, device := range s.config.Devices[1:] {
		if journey.Grow(journey.OnDevice(s.config, device)).Find(name) != nil {
			source := s.link(s.config.Picture(device.Name, name))
			cells = append(cells, cell{device.Title, image(source, source, 220, device.Title)})
		}
	}
	if cells == nil {
		return ""
	}
	return table(cells)
}

// first is every use case by its screens, then the use cases with no picture yet.
func (s *Set) first() firstPage {
	page := firstPage{Made: s.made, Title: s.config.Title, Says: s.config.Says}
	for _, part := range s.config.Parts {
		cells := make([]cell, len(part.Names))
		for at, name := range part.Names {
			cells[at] = cell{s.tree.Find(name).Title, s.picture(name, 170, name)}
		}
		says := strings.Join(append([]string{part.Says}, tables(cells, 5)...), "\n\n")
		page.Sections = append(page.Sections, config.Words{Title: part.Title, Says: says})
	}
	for _, layout := range s.config.Layouts {
		page.Sections = append(page.Sections, layout.Words)
	}
	return s.withMissing(page)
}

func (s *Set) withMissing(page firstPage) firstPage {
	var lines []string
	for _, screen := range s.config.Screens {
		if screen.Missing {
			lines = append(lines, fmt.Sprintf("- %s: %s", s.requirement(screen.Requirement), screen.Says))
		}
	}
	if lines != nil {
		page.Sections = append(page.Sections, config.Words{Title: s.config.Labels.Missing, Says: strings.Join(lines, "\n")})
	}
	return page
}

// requirement is a link to a requirement, by its number and the name its doc gives it.
func (s *Set) requirement(number string) string {
	found, _ := journey.FindRequirement(s.config.Paths.Requirements, number)
	return fmt.Sprintf("[%s %s](%s)", found.Number, found.Name, s.link(found.Doc))
}

// picture is a screen on the first device, which opens the page of the screen `to`.
func (s *Set) picture(name string, width int, to string) string {
	source := s.config.Picture(s.config.Devices[0].Name, name)
	return image(to+".md", s.link(source), width, s.tree.Find(name).Title)
}

// link is an address on a page, for a file in the app.
func (s *Set) link(path string) string {
	to, err := filepath.Rel(s.config.Paths.Pages, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(to)
}
