package journey

import (
	"slices"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// Node is a screen in the tree of what leads where.
type Node struct {
	config.Screen
	// Up is the screen it hangs from, or nil for the first one and for one that nothing leads to.
	Up       *Node
	Children []*Node
	// Column and Depth are where it stands in its part of the map, where a column is the room of one screen.
	Column float64
	Depth  int
}

// Tree is the screens of one device, each under the nearest one that leads to it.
type Tree struct {
	// Nodes are in the order of the config.
	Nodes []*Node
	First *Node
}

// Grow hangs each screen from the one that reaches it by the shortest path from the first.
func Grow(screens []config.Screen) Tree {
	tree := Tree{Nodes: make([]*Node, len(screens))}
	for at, screen := range screens {
		tree.Nodes[at] = &Node{Screen: screen}
	}
	if len(tree.Nodes) == 0 {
		return tree
	}
	tree.First = tree.Nodes[0]
	// The line grows as it is walked, so the nearest screens come first.
	line := []*Node{tree.First}
	for at := 0; at < len(line); at++ {
		line = append(line, tree.hang(line[at])...)
	}
	return tree
}

// hang puts under a node each screen it branches to that has no place yet.
func (t Tree) hang(up *Node) []*Node {
	for _, name := range up.branches() {
		if node := t.Find(name); node != nil && node != t.First && node.Up == nil {
			node.Up = up
			up.Children = append(up.Children, node)
		}
	}
	return up.Children
}

func (n *Node) branches() []string {
	if n.Branches != nil {
		return n.Branches
	}
	names := make([]string, len(n.Leads))
	for at, way := range n.Leads {
		names[at] = way.To
	}
	return names
}

// Find is the node of a screen, or nil.
func (t Tree) Find(name string) *Node {
	at := slices.IndexFunc(t.Nodes, func(node *Node) bool { return node.Name == name })
	if at < 0 {
		return nil
	}
	return t.Nodes[at]
}

// Reached says whether a way leads to the node from the first screen.
func (t Tree) Reached(node *Node) bool { return node == t.First || node.Up != nil }

// Above is the screens from the first one down to the one this hangs from.
func (n *Node) Above() []*Node {
	if n.Up == nil {
		return nil
	}
	return append(n.Up.Above(), n.Up)
}

// Tapped is what to tap on the screen above to reach this one.
func (n *Node) Tapped() string {
	if n.Up == nil {
		return ""
	}
	says, _ := n.Up.Leads.Find(n.Name)
	return says
}
