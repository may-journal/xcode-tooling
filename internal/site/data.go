package site

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// pairs is a JSON object that keeps its keys in order.
type pairs[T any] []pair[T]

type pair[T any] struct {
	key   string
	value T
}

// MarshalJSON writes the pairs as one object.
func (p pairs[T]) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for at, one := range p {
		if at > 0 {
			out.WriteByte(',')
		}
		key, err := json.Marshal(one.key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(one.value)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&out, "%s:%s", key, value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

// atlas is the whole map as the page's code reads it.
type atlas struct {
	App      string          `json:"app"`
	Title    string          `json:"title"`
	Headline string          `json:"headline"`
	Variants pairs[*variant] `json:"variants"`
}

// variant is one device's map.
type variant struct {
	Title     string            `json:"title"`
	Frame     string            `json:"frame"`
	Size      [2]int            `json:"size"`
	Says      string            `json:"says"`
	First     string            `json:"first"`
	Nodes     pairs[node]       `json:"nodes"`
	Labels    map[string]string `json:"labels"`
	Elsewhere words             `json:"elsewhere"`
	Sections  []section         `json:"sections"`
	Outside   []string          `json:"outside"`
	Instead   pairs[string]     `json:"instead"`
}

type words struct {
	Title string `json:"title"`
	Says  string `json:"says"`
}

type section struct {
	words
	Branches []string `json:"branches"`
}

// node is one screen. Size is there only when it differs from the device's.
type node struct {
	words
	Requirement string      `json:"requirement"`
	Ways        [][2]string `json:"ways"`
	Children    []string    `json:"children"`
	Picture     bool        `json:"picture"`
	Size        *[2]int     `json:"size,omitempty"`
}

func (d *device) variant(c *config.Config) *variant {
	size := pixels(d.size)
	made := &variant{
		Title: d.Title, Frame: d.Frame, Size: size, Says: d.Says, First: d.tree.First.Name,
		Labels: d.labels(), Elsewhere: d.elsewhere(c), Sections: d.sections, Outside: namesOf(d.outside()),
	}
	for _, one := range d.tree.Nodes {
		made.Nodes = append(made.Nodes, pair[node]{one.Name, d.node(one, size)})
	}
	for _, way := range c.LayoutOf(d.Device).Instead {
		made.Instead = append(made.Instead, pair[string]{way.To, way.Says})
	}
	return made
}

func (d *device) node(one *journey.Node, usual [2]int) node {
	told := node{
		words:       words{one.Title, one.Says},
		Requirement: one.Requirement,
		Ways:        make([][2]string, len(one.Leads)),
		Children:    namesOf(one.Children),
		Picture:     !one.Missing,
	}
	for at, way := range one.Leads {
		told.Ways[at] = [2]string{way.To, way.Says}
	}
	if size := pixels(d.sizes[one.Name]); told.Picture && size != usual {
		told.Size = &size
	}
	return told
}

func (d *device) labels() map[string]string {
	return map[string]string{
		"back": d.Labels.Back, "choose": d.Labels.Choose, "missing": d.Labels.Missing, "next": d.Labels.Next,
		"others": d.Labels.Others, "requirement": d.Labels.Requirement, "where": d.Labels.Where,
	}
}

func pixels(size picture.Size) [2]int { return [2]int{size.Width, size.Height} }

func namesOf(nodes []*journey.Node) []string {
	names := make([]string, len(nodes))
	for at, one := range nodes {
		names[at] = one.Name
	}
	return names
}
