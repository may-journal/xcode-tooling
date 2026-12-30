// Package page reads the repo's HTML as a browser would, whether a file is a
// plain page or a Go html/template.
//
// The lexer turns a file into tags, text and template actions. Each {{define}}
// and {{block}} then becomes a unit of its own. Every unit that no other includes is a root, and its includes expand in place.
// Last, the tokens of each root become a tree, a Doc, which the checks judge.
//
// A layout whose content several files define gives one Doc for each of them.
// Each node knows the {{if}} arm it sits in, so two arms never count together.
package page

import (
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// pattern finds the files that endings names.
const pattern = `(?i)\.(html?|gohtml|html\.tmpl)$`

// endings are the names of files that hold HTML.
var endings = []string{".html", ".htm", ".gohtml", ".html.tmpl"}

// Rule is a check that judges each Doc of the repo on its own.
func Rule(name string, judge func(*Doc) []kit.Finding) kit.Check {
	return kit.Check{Name: name, Files: pattern, Run: func(repo *kit.Repo) ([]kit.Finding, error) {
		files, err := repo.Files(endings...)
		if err != nil {
			return nil, err
		}
		var found []kit.Finding
		for _, doc := range docs(files) {
			found = append(found, judge(doc)...)
		}
		return found, nil
	}}
}

// Doc is one page, or one fragment of a page, with its includes in place.
type Doc struct {
	// File is where a finding about the whole page belongs.
	File string
	// root holds every node.
	root *Node
	// elements lists the tree's elements in page order.
	elements []*Node
	// all are the Docs of the whole repo.
	all []*Doc
}

// Elements returns every element of the given names in page order, or all of
// them with no name.
func (d *Doc) Elements(names ...string) []*Node {
	if len(names) == 0 {
		return d.elements
	}
	return Where(d.elements, func(n *Node) bool { return slices.Contains(names, n.Name) })
}

// Live is Elements without what a <template> element holds, which no one sees
// until a script copies it.
func (d *Doc) Live(names ...string) []*Node {
	return Where(d.Elements(names...), func(n *Node) bool { return n.Within("template") == nil })
}

// IsPage reports whether the Doc is a whole page, which a partial is not.
func (d *Doc) IsPage() bool {
	return len(d.Live(Doctype, "html", "head", "body")) > 0
}

// Finding is a problem with the page as a whole. It points at the <html> tag
// when the page's own file holds one, and at the first line otherwise.
func (d *Doc) Finding(message, fix string) kit.Finding {
	line := 1
	for _, n := range d.Live("html") {
		if n.File == d.File {
			line = n.Line
		}
	}
	return kit.Finding{File: d.File, Line: line, Message: message, Fix: fix}
}

// Where keeps the nodes that keep accepts.
func Where(nodes []*Node, keep func(*Node) bool) []*Node {
	var kept []*Node
	for _, n := range nodes {
		if keep(n) {
			kept = append(kept, n)
		}
	}
	return kept
}

// Repeated returns each node that one page shows beside an earlier one of the list,
// or shows more than once.
func Repeated(nodes []*Node) []*Node {
	var repeated []*Node
	for i, n := range nodes {
		if n.Repeats() || slices.ContainsFunc(nodes[:i], n.Meets) {
			repeated = append(repeated, n)
		}
	}
	return repeated
}

// Around returns every element that may share a page with this Doc. That is its own
// for a page, and any of the repo for a fragment.
func (d *Doc) Around() []*Node {
	if d.IsPage() {
		return d.elements
	}
	var around []*Node
	for _, doc := range d.all {
		around = append(around, doc.elements...)
	}
	return around
}
