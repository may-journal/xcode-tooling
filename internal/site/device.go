package site

import (
	"encoding/json"
	"strconv"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// newDevice reads one device's screens, and the size of each of its pictures.
func newDevice(c *config.Config, one config.Device, whole bool) (*device, error) {
	d := &device{
		Device:  one,
		Labels:  spokenLabels(c.Labels, one),
		Says:    journey.Spoken(c.Says, one),
		Journey: c.Title,
		instead: journey.Instead(c, one),
		tree:    journey.Grow(spoken(one)),
		screens: map[string]*screen{},
		sizes:   map[string]picture.Size{},
		whole:   whole,
	}
	for _, node := range d.tree.Nodes {
		d.screens[node.Name] = &screen{Node: node, device: d}
		d.Screens = append(d.Screens, d.screens[node.Name])
	}
	d.First = d.screens[d.tree.First.Name]
	d.Parts = d.parts(c)
	return d, d.measure(c)
}

func (d *device) measure(c *config.Config) error {
	for _, node := range d.tree.Nodes {
		if node.Missing {
			continue
		}
		size, err := picture.Measure(c.Picture(d.Name, node.Name))
		if err != nil {
			return err
		}
		d.sizes[node.Name] = size
	}
	d.size = d.Size
	if first, pictured := d.sizes[d.tree.First.Name]; pictured {
		d.size = first
	}
	return nil
}

// spoken are the device's screens in its own words.
func spoken(one config.Device) []config.Screen {
	screens := make([]config.Screen, len(one.Screens))
	for at, screen := range one.Screens {
		screen.Says = journey.Spoken(screen.Says, one)
		leads := make(config.Ways, len(screen.Leads))
		for place, way := range screen.Leads {
			leads[place] = config.Way{To: way.To, Says: journey.Spoken(way.Says, one)}
		}
		screen.Leads = leads
		screens[at] = screen
	}
	return screens
}

func spokenLabels(labels config.Labels, one config.Device) config.Labels {
	return config.Labels{
		Back:        journey.Spoken(labels.Back, one),
		Choose:      journey.Spoken(labels.Choose, one),
		Missing:     journey.Spoken(labels.Missing, one),
		Next:        journey.Spoken(labels.Next, one),
		Requirement: journey.Spoken(labels.Requirement, one),
		Where:       journey.Spoken(labels.Where, one),
	}
}

// parts are the requirement docs with a screen here, then the ones that no line leads to.
func (d *device) parts(c *config.Config) []part {
	var led, alone []part
	for _, group := range c.Groups {
		screens, lone := d.tree.Group(group.Name)
		switch {
		case len(screens) > 0:
			led = append(led, d.part(group.Words, screens, lone))
		case len(lone) > 0:
			alone = append(alone, d.part(group.Words, nil, lone))
			alone[len(alone)-1].Alone = true
		}
	}
	all := append(led, alone...)
	for at := range all {
		all[at].Address = d.Name + "/parts/" + strconv.Itoa(at+1)
	}
	return all
}

func (d *device) part(words config.Words, led, lone []*journey.Node) part {
	row := journey.Lay(led, lone)
	return part{
		Words: config.Words{Title: journey.Spoken(words.Title, d.Device), Says: journey.Spoken(words.Says, d.Device)},
		Row:   row,
		Nodes: d.of(row.Nodes),
	}
}

// Instead is the screens the device lacks, each with the one that stands in for it, as JSON for the page's code.
func (d *device) Instead() (string, error) {
	body, err := json.Marshal(d.instead)
	return string(body), err
}
