package page

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// unit is one template: a file's own text, or what a define or block holds.
type unit struct {
	name, file string
	tokens     []token
	// isDefault marks a block, which a define of its name replaces.
	isDefault bool
}

// split cuts a file's tokens into its units. The first is the file's own text.
func split(file string, tokens []token) []*unit {
	own := &unit{name: file, file: file}
	units := []*unit{own}
	for at := 0; at < len(tokens); at++ {
		t := tokens[at]
		if !definesUnit(t) {
			own.tokens = append(own.tokens, t)
			continue
		}
		end := endOf(tokens, at)
		inner := split(file, tokens[at+1:end])
		inner[0].name, inner[0].isDefault = t.action.name, t.action.verb == verbBlock
		units = append(units, inner...)
		if inner[0].isDefault {
			// A block shows what it holds where it stands.
			t.action.verb = verbTemplate
			own.tokens = append(own.tokens, t)
		}
		at = end
	}
	return units
}

// definesUnit reports whether a token starts a define or a block.
func definesUnit(t token) bool {
	return t.kind == kindAction && (t.action.verb == verbDefine || t.action.verb == verbBlock)
}

// endOf is the index of the {{end}} of the action at start, or the end
// when it has none.
func endOf(tokens []token, start int) int {
	depth := 0
	for at := start; at < len(tokens); at++ {
		if tokens[at].kind == kindAction {
			depth += depthOf(tokens[at].action.verb)
		}
		if depth == 0 {
			return at
		}
	}
	return len(tokens)
}

// site is every unit of the repo.
type site struct {
	units []*unit
	// shown marks each unit that some Doc holds.
	shown map[*unit]bool
}

// docs builds a Doc for each root, and for each file that fills it differently.
func docs(files []kit.File) []*Doc {
	s := &site{shown: map[*unit]bool{}}
	for _, file := range files {
		s.units = append(s.units, split(file.Path, lex(file.Path, file.Text))...)
	}
	built := s.build(s.roots())
	// What is left no root shows, such as a block that every page replaces.
	for _, u := range s.units {
		if !s.shown[u] {
			built = append(built, s.docsOf(u)...)
		}
	}
	for _, doc := range built {
		doc.all = built
	}
	return built
}

// build makes the Docs of each root.
func (s *site) build(roots []*unit) []*Doc {
	var built []*Doc
	for _, root := range roots {
		built = append(built, s.docsOf(root)...)
	}
	return built
}

// roots are the units that no other unit includes.
func (s *site) roots() []*unit {
	included := map[*unit]bool{}
	for _, u := range s.units {
		for _, found := range s.includes(u) {
			included[found] = included[found] || found != u
		}
	}
	return slices.DeleteFunc(slices.Clone(s.units), func(u *unit) bool { return included[u] })
}

// includes are the units that u may show, by any file's definition.
func (s *site) includes(u *unit) []*unit {
	var found []*unit
	for _, t := range u.tokens {
		if isInclude(t) {
			found = append(found, s.named(t.action.name)...)
		}
	}
	return found
}

// isInclude reports whether a token shows another unit.
func isInclude(t token) bool {
	return t.kind == kindAction && t.action.verb == verbTemplate
}

// named are the units of a name, or else the files of that name.
func (s *site) named(name string) []*unit {
	if defined := s.where(func(u *unit) bool { return u.name == name }); defined != nil {
		return defined
	}
	return s.where(func(u *unit) bool { return u.name == u.file && strings.HasSuffix(u.file, "/"+name) })
}

// where keeps the units that keep accepts.
func (s *site) where(keep func(*unit) bool) []*unit {
	var kept []*unit
	for _, u := range s.units {
		if keep(u) {
			kept = append(kept, u)
		}
	}
	return kept
}

// docsOf builds the Docs of one root.
func (s *site) docsOf(root *unit) []*Doc {
	var built []*Doc
	for _, filler := range s.fillers(root) {
		x := &expander{site: s, root: root, filler: filler}
		x.expand(root)
		built = append(built, build(filler, x.out))
	}
	return built
}

// fillers are the files that each define what the root leaves open, or the
// root's own file when nothing is open.
func (s *site) fillers(root *unit) []string {
	var fillers []string
	for _, u := range s.reach(root) {
		if u.file != root.file && s.isOpen(u, root) {
			fillers = append(fillers, u.file)
		}
	}
	if fillers == nil {
		return []string{root.file}
	}
	slices.Sort(fillers)
	return slices.Compact(fillers)
}

// isOpen reports whether another file could show its own unit in place of u, as
// the root's file names no choice.
func (s *site) isOpen(u, root *unit) bool {
	same := s.named(u.name)
	return !u.isDefault && len(same) > 1 && !definedIn(same, root.file)
}

// definedIn reports whether a file defines one of the units, a block aside.
func definedIn(units []*unit, file string) bool {
	return slices.ContainsFunc(units, func(u *unit) bool { return u.file == file && !u.isDefault })
}

// reach is every unit that root may show, at any depth.
func (s *site) reach(root *unit) []*unit {
	reached := []*unit{root}
	for at := 0; at < len(reached); at++ {
		for _, u := range s.includes(reached[at]) {
			if !slices.Contains(reached, u) {
				reached = append(reached, u)
			}
		}
	}
	return reached
}

// expander puts each include of a root in its place.
type expander struct {
	*site
	root   *unit
	filler string
	// open are the units being expanded, so one that shows itself ends.
	open []*unit
	out  []token
}

// expand adds what u shows.
func (x *expander) expand(u *unit) {
	if slices.Contains(x.open, u) {
		return
	}
	x.shown[u] = true
	x.open = append(x.open, u)
	for _, t := range u.tokens {
		if !isInclude(t) {
			x.out = append(x.out, t)
			continue
		}
		if found := x.pick(t.action.name); found != nil {
			x.expand(found)
		}
	}
	x.open = x.open[:len(x.open)-1]
}

// pick is the unit a name means here: the filler's, else the root file's, else any.
// A block counts only when nothing defines the name.
func (x *expander) pick(name string) *unit {
	var best *unit
	for _, u := range x.named(name) {
		if best == nil || x.rank(u) > x.rank(best) {
			best = u
		}
	}
	return best
}

// rank orders the units of one name.
func (x *expander) rank(u *unit) int {
	switch {
	case u.isDefault:
		return 0
	case u.file == x.filler:
		return 3
	case u.file == x.root.file:
		return 2
	}
	return 1
}
