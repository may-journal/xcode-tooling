package site

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// newDevice reads one device's screens, and the size of each of its pictures.
func newDevice(c *config.Config, one config.Device, whole bool) (*device, error) {
	d := &device{
		Device:  one,
		Labels:  spokenLabels(c.Labels, one),
		Says:    journey.Spoken(c.Map.Says, one),
		Journey: c.Title,
		instead: c.LayoutOf(one).Instead,
		tree:    journey.Grow(journey.WithMissing(c, one)),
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
	d.size = d.sizes[d.tree.First.Name]
	return nil
}

func spokenLabels(labels config.Labels, one config.Device) config.Labels {
	return config.Labels{
		Back:        journey.Spoken(labels.Back, one),
		Choose:      journey.Spoken(labels.Choose, one),
		Missing:     journey.Spoken(labels.Missing, one),
		Next:        journey.Spoken(labels.Next, one),
		Others:      journey.Spoken(labels.Others, one),
		Requirement: journey.Spoken(labels.Requirement, one),
		Where:       journey.Spoken(labels.Where, one),
	}
}

// parts are the first screen's branches in the parts of the map, then what no screen leads to.
func (d *device) parts(c *config.Config) []part {
	var parts []part
	for at, one := range c.Map.Parts {
		nodes := d.branches(c, at)
		// A device can lack every screen of a part, and an empty part has nowhere for its line to go.
		if len(nodes) == 0 {
			continue
		}
		if len(parts) == 0 {
			one.Says = cmp.Or(c.LayoutOf(d.Device).Says, one.Says)
		}
		parts = append(parts, d.part(len(parts), one.Words, nodes))
	}
	if outside := d.outside(); len(outside) > 0 {
		words := c.Map.Outside
		words.Title = cmp.Or(words.Title, c.Labels.Missing)
		last := d.part(len(parts), words, outside)
		last.Alone = true
		parts = append(parts, last)
	}
	return parts
}

func (d *device) part(at int, words config.Words, nodes []*journey.Node) part {
	row := journey.Lay(nodes)
	return part{
		Address: d.Name + "/parts/" + string(rune('1'+at)),
		Words:   config.Words{Title: journey.Spoken(words.Title, d.Device), Says: journey.Spoken(words.Says, d.Device)},
		Row:     row,
		Nodes:   d.of(row.Nodes),
	}
}

// branches are the first screen's that one part names. A branch that no part names joins the last one.
func (d *device) branches(c *config.Config, at int) []*journey.Node {
	var there []*journey.Node
	for _, node := range d.tree.First.Children {
		if home := homeOf(c.Map.Parts, node.Name); home == at || home < 0 && at == len(c.Map.Parts)-1 {
			there = append(there, node)
		}
	}
	return there
}

func homeOf(parts []config.Part, name string) int {
	return slices.IndexFunc(parts, func(part config.Part) bool { return slices.Contains(part.Names, name) })
}

func (d *device) outside() []*journey.Node {
	return slices.DeleteFunc(slices.Clone(d.tree.Nodes), d.tree.Reached)
}

// Instead is the screens the device lacks, each with the one that stands in for it, as JSON for the page's code.
func (d *device) Instead() (string, error) {
	pairs := map[string]string{}
	for _, pair := range d.instead {
		pairs[pair.To] = pair.Says
	}
	body, err := json.Marshal(pairs)
	return string(body), err
}
