package site

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// page is what the templates read. Whole is a page that is one file, with its style, code and pictures inside it.
type page struct {
	App, Name, Headline, Says string
	Labels                    config.Labels
	Devices                   []*device
	Whole                     bool
	// Style and Script are the page's own, which Assets puts in its head.
	Style, Script string
	// Pictures are in a page that is one file, once each, however often the page shows them.
	Pictures []shared
}

// shared is a picture that a page holds once, and draws wherever a frame asks for it.
type shared struct {
	Address string
	Size    picture.Size
	Source  template.URL
}

// ID is the name the frames ask for it by.
func (s shared) ID() string { return "picture/" + s.Address }

// device is one device's map and its screens.
type device struct {
	config.Device
	Labels  config.Labels
	Says    string
	Journey string
	First   *screen
	Parts   []part
	Screens []*screen

	tree    journey.Tree
	instead map[string]string
	screens map[string]*screen
	size    picture.Size
	sizes   map[string]picture.Size
	// whole says that the pictures are in the page itself, by their address.
	whole bool
}

// Look is the classes that size everything drawn for the device.
func (d *device) Look() string {
	if d.size.Width > d.size.Height {
		return "look--" + d.Frame + " look--low"
	}
	return "look--" + d.Frame
}

// part is one part of the map. Alone is one that no line leads to.
type part struct {
	Address string
	config.Words
	Alone bool
	Row   journey.Part
	Nodes []*screen
}

// Name is the part's title without its full stop, for the bar.
func (p part) Name() string { return strings.TrimSuffix(p.Title, ".") }

// Span is the class that says how many columns wide the part is.
func (p part) Span() string { return numbered("span", p.Row.Span) }

// screen is one screen: a place on the map, and a page of its own.
type screen struct {
	*journey.Node
	device *device
}

func (s *screen) Address() string       { return s.device.Name + "/" + s.Node.Name }
func (s *screen) Device() string        { return s.device.Name }
func (s *screen) Journey() string       { return s.device.Journey }
func (s *screen) Look() string          { return s.device.Look() }
func (s *screen) Labels() config.Labels { return s.device.Labels }
func (s *screen) Tap() string           { return s.Tapped() }

// Place is the classes that say where the screen stands in its part.
func (s *screen) Place() string {
	return numbered("column", s.Column) + " " + numbered("row", float64(s.Row)) + " " + numbered("depth", float64(s.Depth))
}

func (s *screen) Children() []*screen { return s.device.of(s.Below()) }
func (s *screen) Above() []*screen    { return s.device.of(s.Node.Above()) }

// Ways are the ways on, each with what to tap.
func (s *screen) Ways() []way {
	ways := make([]way, len(s.Leads))
	for at, one := range s.Leads {
		ways[at] = way{screen: s.device.screens[one.To], Tap: one.Says}
	}
	return ways
}

type way struct {
	*screen
	Tap string
}

// Small is the screen's picture for the map and for a way on. The words beside it name it already.
func (s *screen) Small() frame { return s.frame("small", "") }

// Large is the screen's picture for the opening and for its own page.
func (s *screen) Large() frame { return s.frame("large", s.Title) }

func (s *screen) frame(scale, alt string) frame {
	size, pictured := s.device.sizes[s.Node.Name]
	if !pictured {
		size = s.device.size
	}
	one := frame{Frame: s.device.Frame, size: size, Alt: alt, Loading: "lazy"}
	// A window much taller than its device's screen, such as one of settings, is narrower than the rest.
	one.Slim = float64(size.Height)/float64(size.Width) > 1.6*float64(s.device.size.Height)/float64(s.device.size.Width)
	if s.Missing {
		one.Blank = s.device.Labels.Missing
		return one
	}
	if s.device.whole {
		one.Key = s.Address()
		return one
	}
	one.Source = "img/" + s.device.Name + "/" + scale + "/" + s.Node.Name + ".jpg"
	return one
}

// frame is a picture in its device.
type frame struct {
	Frame, Blank, Source, Key, Alt, Loading string
	Slim                                    bool
	size                                    picture.Size
}

// Size is the class that gives the frame its picture's proportions.
func (f frame) Size() string { return sizeClass(f.size) }
func (f frame) Width() int   { return f.size.Width }
func (f frame) Height() int  { return f.size.Height }

// Shared is where the page holds the picture.
func (f frame) Shared() template.URL { return link(shared{Address: f.Key}.ID()) }

func sizeClass(size picture.Size) string { return fmt.Sprintf("size-%dx%d", size.Width, size.Height) }

// numbered is a class such as column-1_5, which the style gives the number 1.5.
func numbered(name string, value float64) string {
	return name + "-" + strings.ReplaceAll(strconv.FormatFloat(value, 'f', -1, 64), ".", "_")
}

func (d *device) of(nodes []*journey.Node) []*screen {
	all := make([]*screen, len(nodes))
	for at, node := range nodes {
		all[at] = d.screens[node.Name]
	}
	return all
}

// link is the address of something in the page. It is already in the form an address has, so nothing in it is escaped.
func link(address string) template.URL { return template.URL("#" + address) }

// Link is where the bar's links and the page's own ones go.
func (d *device) Link() template.URL { return link(d.Name) }

// Top is the opening of the device's map, before its first part.
func (d *device) Top() template.URL  { return link(d.Name + "/parts/0") }
func (p part) Link() template.URL    { return link(p.Address) }
func (s *screen) Link() template.URL { return link(s.Address()) }

// Home is the map the screen is on.
func (s *screen) Home() template.URL { return s.device.Link() }

// Assets are the page's style and code: two files beside it, or both inside a page that is one file.
func (p *page) Assets() template.HTML {
	if p.Whole {
		return template.HTML("<style>" + p.Style + "</style>\n    <script type=\"module\">" + p.Script + "</script>")
	}
	return `<link rel="stylesheet" href="journey.css">
    <script src="journey.js" defer></script>`
}
