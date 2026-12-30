package page

import "slices"

// builder turns tokens into a tree.
type builder struct {
	doc *Doc
	// open are the elements that hold the next node, outermost first.
	open []*Node
	// branches are the template branches around the next node.
	branches []*fork
	// count numbers the branches of the Doc.
	count int
}

// fork is an open {{if}}, {{with}} or {{range}}.
type fork struct {
	arm arm
	// before is what was open when it started, where each arm starts.
	before []*Node
	// after is what the first arm left open, where the branch ends.
	after []*Node
}

// voids are the elements that never hold anything.
var voids = []string{Doctype, "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr"}

// ends names the open element that a start tag closes. Only those whose content
// a check reads are here.
var ends = map[string]string{"body": "head", "a": "a", "button": "button"}

// build makes the Doc of a file from its tokens.
func build(file string, tokens []token) *Doc {
	root := &Node{}
	b := &builder{doc: &Doc{File: file, root: root}, open: []*Node{root}}
	for _, t := range tokens {
		b.take(t)
	}
	return b.doc
}

// take follows one token.
func (b *builder) take(t token) {
	switch t.kind {
	case kindText:
		b.add(&Node{Text: t.text}, t)
	case kindStart:
		b.start(t)
	case kindEnd:
		b.end(t.name)
	case kindAction:
		b.act(t)
	}
}

// add puts a node inside the innermost open element.
func (b *builder) add(n *Node, t token) {
	holder := b.open[len(b.open)-1]
	n.File, n.Line, n.Parent = t.file, t.line, holder
	for _, f := range b.branches {
		n.arms = append(n.arms, f.arm)
	}
	holder.kids = append(holder.kids, n)
}

// start adds an element, and opens it when it may hold something.
func (b *builder) start(t token) {
	if closing, found := ends[t.name]; found {
		b.end(closing)
	}
	n := &Node{Name: t.name, Text: t.text, attrs: t.attrs}
	b.add(n, t)
	b.doc.elements = append(b.doc.elements, n)
	if !slices.Contains(voids, t.name) && !closesItself(n, t) {
		b.open = append(slices.Clip(b.open), n)
	}
}

// closesItself reports whether a tag's last slash counts, as it does only in a
// drawing or a formula.
func closesItself(n *Node, t token) bool {
	return t.closed && (n.Name == "svg" || n.Name == "math" || n.Within("svg", "math") != nil)
}

// end closes the innermost open element of a name, and all it holds. An end tag
// that nothing opened means nothing.
func (b *builder) end(name string) {
	for at := len(b.open) - 1; at > 0; at-- {
		if b.open[at].Name == name {
			b.open = b.open[:at]
			return
		}
	}
}

// act follows a template action.
func (b *builder) act(t token) {
	switch t.action.verb {
	case verbOutput:
		b.add(&Node{Text: t.text}, t)
	case verbIf, verbWith, verbRange:
		b.count++
		b.branches = append(b.branches, &fork{arm: arm{branch: b.count, loops: t.action.verb == verbRange}, before: b.open})
	case verbElse:
		b.turn()
	case verbEnd:
		b.join()
	}
}

// turn starts the next arm of the innermost branch.
func (b *builder) turn() {
	if len(b.branches) == 0 {
		return
	}
	f := b.branches[len(b.branches)-1]
	if f.after == nil {
		f.after = b.open
	}
	f.arm.side++
	f.arm.loops = false
	b.open = f.before
}

// join ends the innermost branch.
func (b *builder) join() {
	if len(b.branches) == 0 {
		return
	}
	f := b.branches[len(b.branches)-1]
	b.branches = b.branches[:len(b.branches)-1]
	if f.after != nil {
		b.open = f.after
	}
}
