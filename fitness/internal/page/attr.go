package page

import (
	"html"
	"slices"
	"strings"
)

// Attr is one attribute as written, with its entities read.
type Attr struct {
	// Name is in lowercase.
	Name string
	// Value may hold template actions; Printed leaves only those that print.
	Value string
	Line  int
}

// attrs is what a tag holds.
type attrs struct {
	list []Attr
	// always names each attribute the tag has whichever way its actions go.
	always []string
}

// branch is an {{if}}, {{with}} or {{range}} inside a tag.
type branch struct {
	// arms names the attributes that each arm so far holds.
	arms [][]string
	// complete is set once a plain {{else}} means that one arm must run.
	complete bool
}

// tagReader reads the attributes of one tag.
type tagReader struct {
	*lexer
	found attrs
	// branches are the open ones, and the first stands for the tag itself.
	branches []*branch
}

// space is what may stand between two attributes.
const space = " \t\r\n\f/"

// attributes reads up to the end of a tag. It also reports whether the tag
// closes itself.
func (l *lexer) attributes() (attrs, bool) {
	r := &tagReader{lexer: l, branches: []*branch{{arms: [][]string{nil}}}}
	for r.skip(space); r.pos < len(r.src) && r.src[r.pos] != '>'; r.skip(space) {
		if !r.control() {
			r.attribute()
		}
	}
	isClosed := r.pos > 0 && r.src[r.pos-1] == '/'
	r.pos = min(r.pos+1, len(r.src))
	r.found.always = r.branches[0].arms[0]
	return r.found, isClosed
}

// skip moves past each byte that is in chars.
func (l *lexer) skip(chars string) {
	for l.pos < len(l.src) && strings.IndexByte(chars, l.src[l.pos]) >= 0 {
		l.pos++
	}
}

// controlAt is the action at pos that prints nothing, and its end, or -1.
func (l *lexer) controlAt() (action, int) {
	end := actionEnd(l.src, l.pos)
	if end < 0 {
		return action{}, -1
	}
	read := readAction(l.src[l.pos:end])
	if prints(read) {
		return read, -1
	}
	return read, end
}

// control reads an action between attributes that prints nothing itself.
func (r *tagReader) control() bool {
	read, end := r.controlAt()
	if end < 0 {
		return false
	}
	r.pos = end
	top := r.branches[len(r.branches)-1]
	switch {
	case slices.Contains(openers, read.verb):
		r.branches = append(r.branches, &branch{arms: [][]string{nil}})
	case read.verb == verbElse:
		top.arms = append(top.arms, nil)
		top.complete = !read.chained
	case read.verb == verbEnd:
		r.closeBranch(top)
	}
	return true
}

// closeBranch gives the enclosing arm each attribute that every arm holds.
func (r *tagReader) closeBranch(top *branch) {
	if len(r.branches) == 1 {
		return
	}
	r.branches = r.branches[:len(r.branches)-1]
	if !top.complete {
		return
	}
	for _, name := range top.arms[0] {
		if !slices.ContainsFunc(top.arms, func(arm []string) bool { return !slices.Contains(arm, name) }) {
			r.hold(name)
		}
	}
}

// hold notes that the open arm has an attribute.
func (r *tagReader) hold(name string) {
	top := r.branches[len(r.branches)-1]
	last := len(top.arms) - 1
	top.arms[last] = append(top.arms[last], name)
}

// attribute reads one name, and its value when it has one.
func (r *tagReader) attribute() {
	line := r.lineAt(r.pos)
	one := Attr{Name: strings.ToLower(r.attrName()), Line: line}
	end := r.pos
	r.skip(" \t\r\n\f")
	if r.pos < len(r.src) && r.src[r.pos] == '=' {
		r.pos++
		r.skip(" \t\r\n\f")
		one.Value = html.UnescapeString(r.value())
	} else {
		r.pos = end
	}
	r.found.list = append(r.found.list, one)
	r.hold(one.Name)
}

// attrName reads a name, which takes at least one byte, so an = may start it.
func (r *tagReader) attrName() string {
	start := r.pos
	for r.pos < len(r.src) && !r.nameStops(start) {
		r.pos = max(r.pos+1, actionEnd(r.src, r.pos))
	}
	return r.src[start:r.pos]
}

// nameStops reports whether the name from start is over at pos.
func (r *tagReader) nameStops(start int) bool {
	if _, end := r.controlAt(); end > 0 {
		return true
	}
	return r.pos > start && strings.IndexByte(space+">=", r.src[r.pos]) >= 0
}

// value reads a value, in quotes or not.
func (r *tagReader) value() string {
	if strings.HasPrefix(r.src[r.pos:], `"`) || strings.HasPrefix(r.src[r.pos:], "'") {
		return r.quoted()
	}
	return r.bare()
}

// quoted reads a value up to the quote that opened it.
func (r *tagReader) quoted() string {
	quote := r.src[r.pos]
	r.pos++
	start := r.pos
	for r.pos < len(r.src) && r.src[r.pos] != quote {
		r.pos = max(r.pos+1, actionEnd(r.src, r.pos))
	}
	value := r.src[start:r.pos]
	r.pos = min(r.pos+1, len(r.src))
	return value
}

// bare reads a value with no quotes. An {{else}} or {{end}} of a branch that the
// value did not open is the tag's own.
func (r *tagReader) bare() string {
	start, depth := r.pos, 0
	for r.pos < len(r.src) && strings.IndexByte(" \t\r\n\f>", r.src[r.pos]) < 0 {
		change, isOwn := r.nesting(depth)
		if isOwn {
			break
		}
		depth += change
		r.pos = max(r.pos+1, actionEnd(r.src, r.pos))
	}
	return r.src[start:r.pos]
}

// nesting is how the action at pos changes the depth of a bare value, and
// whether the action is the tag's own.
func (r *tagReader) nesting(depth int) (change int, isOwn bool) {
	read, end := r.controlAt()
	if end < 0 {
		return 0, false
	}
	return depthOf(read.verb), depth == 0 && !slices.Contains(openers, read.verb)
}

// depthOf is how an action changes the number of open branches.
func depthOf(verb string) int {
	if slices.Contains(openers, verb) {
		return 1
	}
	if verb == verbEnd {
		return -1
	}
	return 0
}
