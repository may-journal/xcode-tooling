package journey

import (
	"math"
	"slices"
)

// Across is how many columns one row of a part holds before the next screens start a row of their own. More of them
// would leave a small window no room for the words.
const Across = 5

// Part is the screens of one part of the map, laid out in rows.
type Part struct {
	// Nodes are the ones at the top of each group: the ones a line leads to, then the lone ones.
	Nodes []*Node
	// Span is how many columns are between the first and the last.
	Span float64
}

// spot is a node at a column and depth of its own group.
type spot struct {
	node   *Node
	column float64
	depth  int
}

// Lay gives each node its column and row. A parent stands over the middle of its children, and a lone node under
// all the others.
func Lay(led, lone []*Node) Part {
	part := Part{Nodes: append(slices.Clone(led), lone...)}
	for _, node := range lone {
		node.Lone = true
	}
	row := 0
	for _, nodes := range append(bands(led), bands(lone)...) {
		next := row
		for _, spot := range together(groups(nodes)) {
			spot.node.Column, spot.node.Depth, spot.node.Row = spot.column, spot.depth, row+spot.depth
			part.Span, next = max(part.Span, spot.column), max(next, spot.node.Row+1)
		}
		row = next
	}
	return part
}

// bands are the nodes in as many rows as keep each one within Across. A node with a wider group has a row alone.
func bands(nodes []*Node) [][]*Node {
	var all [][]*Node
	for len(nodes) > 0 {
		many := 1
		for many < len(nodes) && spanOf(nodes[:many+1]) < Across {
			many++
		}
		all, nodes = append(all, nodes[:many]), nodes[many:]
	}
	return all
}

func spanOf(nodes []*Node) float64 {
	span := 0.0
	for _, spot := range together(groups(nodes)) {
		span = max(span, spot.column)
	}
	return span
}

func groups(nodes []*Node) [][]spot {
	all := make([][]spot, len(nodes))
	for at, node := range nodes {
		all[at] = group(node)
	}
	return all
}

// group is a node over the middle of its children's groups.
func group(node *Node) []spot {
	spots := []spot{{node: node}}
	below := together(groups(node.Below()))
	middle := middleOf(below)
	for _, one := range below {
		spots = append(spots, spot{one.node, one.column - middle, one.depth + 1})
	}
	return spots
}

// middleOf is halfway between the first and the last spot of the top row.
func middleOf(spots []spot) float64 {
	first, last, found := 0.0, 0.0, false
	for _, one := range spots {
		if one.depth != 0 {
			continue
		}
		if !found {
			first, found = one.column, true
		}
		last = one.column
	}
	return (first + last) / 2
}

// together stands groups side by side, and starts the first column at 0.
func together(all [][]spot) []spot {
	var placed []spot
	edge := map[int]float64{}
	for _, one := range all {
		push := pushOf(one, edge)
		for _, s := range one {
			s.column += push
			placed = append(placed, s)
			edge[s.depth] = max(edgeAt(edge, s.depth), s.column)
		}
	}
	least := math.Inf(1)
	for _, s := range placed {
		least = min(least, s.column)
	}
	for at := range placed {
		placed[at].column -= least
	}
	return placed
}

// pushOf is how far a group moves so that it is a column clear of the ones before it, at every depth.
func pushOf(group []spot, edge map[int]float64) float64 {
	if len(edge) == 0 {
		return 0
	}
	push := math.Inf(-1)
	for _, s := range group {
		push = max(push, edgeAt(edge, s.depth)+1-s.column)
	}
	return push
}

func edgeAt(edge map[int]float64, depth int) float64 {
	if at, ok := edge[depth]; ok {
		return at
	}
	return math.Inf(-1)
}
