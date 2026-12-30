package css

import (
	"path"
	"strings"
)

// Layer is the outermost cascade layer a rule sits in, without any layer nested in it. Rules
// outside every layer give false, and an unnamed layer gives "".
func (r *Rule) Layer() (string, bool) {
	name, found := "", false
	for rule := r; rule != nil; rule = rule.Parent {
		if rule.At == "layer" && rule.HasBlock {
			name, found = outerName(rule.Prelude), true
		}
	}
	return name, found
}

func outerName(layer []Token) string { return Text(Before(layer, ".")) }

// Orders lists the statements of a file that put layers in order, as in @layer base, page;
func (f *File) Orders() []*Rule {
	var found []*Rule
	for _, rule := range f.Rules() {
		_, isNested := rule.Layer()
		if rule.At == "layer" && !rule.HasBlock && !isNested {
			found = append(found, rule)
		}
	}
	return found
}

// LayerNames lists the outermost layers that a file's order statements name, first to last.
func (f *File) LayerNames() []string {
	var names []string
	for _, order := range f.Orders() {
		for _, layer := range Split(order.Prelude) {
			names = append(names, outerName(layer))
		}
	}
	return names
}

// OrderedBy lists the files whose layer order covers this one: of all that declare an order, the
// ones nearest in the folder tree. Two pages in folders of their own so keep orders of their own.
func (f *File) OrderedBy() []*File {
	var nearest []*File
	most := 0
	for _, other := range f.Set {
		near := f.nearness(other)
		if near > most {
			nearest, most = nil, near
		}
		if near == most && near > 0 {
			nearest = append(nearest, other)
		}
	}
	return nearest
}

// nearness is how close a file's layer order stands, or 0 when it has none. An order in this file's
// folder or one above it comes before any in a folder beside or below.
func (f *File) nearness(other *File) int {
	if len(other.Orders()) == 0 {
		return 0
	}
	folder, shared := foldersOf(other.Path), sharedFolders(f.Path, other.Path)
	if shared == len(folder) {
		return 1 + shared + len(foldersOf(f.Path))
	}
	return 1 + shared
}

func foldersOf(file string) []string { return strings.Split(path.Dir("/"+file), "/") }

func sharedFolders(one, other string) int {
	a, b := foldersOf(one), foldersOf(other)
	shared := 0
	for shared < min(len(a), len(b)) && a[shared] == b[shared] {
		shared++
	}
	return shared
}
