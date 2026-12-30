package page

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// Node is an element, or a run of text, whose name is empty.
type Node struct {
	Name string
	// Text is a text's content, or a doctype's words. An action that prints is
	// a text of its own.
	Text   string
	File   string
	Line   int
	Parent *Node
	attrs  attrs
	kids   []*Node
	// arms are the template branches around the node, outermost first.
	arms []arm
}

// arm is one side of a template branch.
type arm struct {
	// branch numbers the branch in its Doc, and side its arms from 0.
	branch, side int
	// loops marks the side of a {{range}} that repeats.
	loops bool
}

// Attrs returns every attribute in the order written, or those of one name.
func (n *Node) Attrs(names ...string) []Attr {
	if len(names) == 0 {
		return n.attrs.list
	}
	var found []Attr
	for _, a := range n.attrs.list {
		if slices.Contains(names, a.Name) {
			found = append(found, a)
		}
	}
	return found
}

// Has reports whether the element has the attribute whichever way its template
// actions go.
func (n *Node) Has(name string) bool {
	return slices.Contains(n.attrs.always, name)
}

// Value is what the first attribute of a name shows, or empty.
func (n *Node) Value(name string) string {
	for _, a := range n.Attrs(name) {
		return Printed(a.Value)
	}
	return ""
}

// Role is the first role the element claims, in lowercase.
func (n *Node) Role() string {
	first, _, _ := strings.Cut(strings.ToLower(n.Value("role")), " ")
	return first
}

// Within is the nearest element around n of one of the names, or nil.
func (n *Node) Within(names ...string) *Node {
	for up := n.Parent; up != nil; up = up.Parent {
		if slices.Contains(names, up.Name) {
			return up
		}
	}
	return nil
}

// Any reports whether test accepts any node inside n. It does not look inside
// one that skip accepts.
func (n *Node) Any(skip, test func(*Node) bool) bool {
	return slices.ContainsFunc(n.kids, func(kid *Node) bool {
		return !skip(kid) && (test(kid) || kid.Any(skip, test))
	})
}

// Repeats reports whether a {{range}} may write the node more than once.
func (n *Node) Repeats() bool {
	return slices.ContainsFunc(n.arms, func(a arm) bool { return a.loops })
}

// Meets reports whether one page can show both nodes, which two arms of the
// same branch never do.
func (n *Node) Meets(other *Node) bool {
	for i := range min(len(n.arms), len(other.arms)) {
		if n.arms[i].branch != other.arms[i].branch {
			return true
		}
		if n.arms[i].side != other.arms[i].side {
			return false
		}
	}
	return true
}

// Finding is a problem with the element.
func (n *Node) Finding(message, fix string) kit.Finding {
	return kit.Finding{File: n.File, Line: n.Line, Message: message, Fix: fix}
}

// FindingAt is a problem with one attribute of the element.
func (n *Node) FindingAt(a Attr, message, fix string) kit.Finding {
	return kit.Finding{File: n.File, Line: a.Line, Message: message, Fix: fix}
}
