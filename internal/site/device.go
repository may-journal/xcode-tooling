package site

import (
	"cmp"
	"slices"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// device is one device's map: its tree, its words and the size of each of its pictures.
type device struct {
	config.Device
	Labels   config.Labels
	Says     string
	tree     journey.Tree
	sections []section
	size     picture.Size
	sizes    map[string]picture.Size
}

// newDevice reads one device's screens, and the size of each of its pictures.
func newDevice(c *config.Config, one config.Device) (*device, error) {
	d := &device{
		Device: one,
		Labels: spokenLabels(c.Labels, one),
		Says:   journey.Spoken(c.Map.Says, one),
		tree:   journey.Grow(journey.WithMissing(c, one)),
		sizes:  map[string]picture.Size{},
	}
	d.sections = d.parts(c)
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

// parts are the first screen's branches in the parts of the map.
func (d *device) parts(c *config.Config) []section {
	var parts []section
	for at, one := range c.Map.Parts {
		nodes := d.branches(c, at)
		// A device can lack every screen of a part, and an empty part has nowhere for its line to go.
		if len(nodes) == 0 {
			continue
		}
		if len(parts) == 0 {
			one.Says = cmp.Or(c.LayoutOf(d.Device).Says, one.Says)
		}
		parts = append(parts, section{d.spoken(one.Words), namesOf(nodes)})
	}
	return parts
}

func (d *device) spoken(told config.Words) words {
	return words{journey.Spoken(told.Title, d.Device), journey.Spoken(told.Says, d.Device)}
}

// elsewhere is what the map says of the screens that no way leads to.
func (d *device) elsewhere(c *config.Config) words {
	told := c.Map.Outside
	told.Title = cmp.Or(told.Title, c.Labels.Missing)
	return d.spoken(told)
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
