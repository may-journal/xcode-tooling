package app

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// node is one node of the journey diagram, with the requirements or the whole docs that its words name.
type node struct {
	id      string
	persona bool
	names   []string
}

// shows says whether the node names the requirement, or the doc it is in.
func (n *node) shows(one *requirement) bool {
	number, _, _ := strings.Cut(one.number, ".")
	return slices.Contains(n.names, one.number) || slices.Contains(n.names, number)
}

// arrow leads from one node to another.
type arrow struct{ from, to *node }

// diagram is the app's journey, in the order its file tells it.
type diagram struct {
	nodes  []*node
	arrows []arrow
}

var (
	block  = regexp.MustCompile("(?s)```mermaid\n(.*?)```")
	named  = regexp.MustCompile(`\bReqs?\s+(\d{4}(?:\.\d+)?(?:\s*,\s*\d{4}(?:\.\d+)?)*)`)
	number = regexp.MustCompile(`\d{4}(?:\.\d+)?`)
	// other is a line that has no node or arrow for the map.
	other = regexp.MustCompile(`^(?:$|%%|flowchart\b|graph\b|subgraph\b|end$|direction\b|classDef\b|class\b|style\b|linkStyle\b|click\b)`)
	id    = regexp.MustCompile(`^[A-Za-z0-9_]+`)
	kind  = regexp.MustCompile(`^:::([\w-]+)`)
	// link is an arrow, with words in the middle or in bars after it.
	link = regexp.MustCompile(`^<?(?:--+>|==+>|-\.+->|--\s.+?\s--+>|==\s.+?\s==+>|-\.\s.+?\s\.+->)(?:\|[^|]*\|)?`)
	bars = regexp.MustCompile(`\|[^|]*\|$`)
	// plain is a line between nodes with no way along it.
	plain = regexp.MustCompile(`^(?:--+|==+|-\.+-)(?:\|[^|]*\|)?`)
)

// readDiagram reads the first diagram in the file whose nodes name requirements, and names each line it can't read.
func readDiagram(path string, faults *faults) (*diagram, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: no journey diagram at %s", ErrNoFile, path)
	}
	blocks := some(block.FindAllStringSubmatch(string(body), -1), func(found []string) bool { return named.MatchString(found[1]) })
	if len(blocks) == 0 {
		faults.add("no node of a diagram in %s names a requirement, such as Req 0101", path)
		return &diagram{}, nil
	}
	return parseDiagram(blocks[0][1], faults), nil
}

func parseDiagram(body string, faults *faults) *diagram {
	read := &diagram{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSuffix(strings.TrimSpace(line), ";")
		if !other.MatchString(line) && !read.line(line) {
			faults.add("the journey diagram has %q, which this can't read", line)
		}
	}
	return read
}

// line reads nodes with arrows between them, and says whether it could.
func (d *diagram) line(line string) bool {
	from, rest, ok := d.nodesOf(line)
	for ok && rest != "" {
		var to []*node
		between := between(rest)
		if between == "" {
			return false
		}
		if to, rest, ok = d.nodesOf(strings.TrimSpace(rest[len(between):])); ok {
			d.link(from, to, between)
		}
		from = to
	}
	return ok
}

// link joins nodes the way that the text between them points.
func (d *diagram) link(from, to []*node, between string) {
	if strings.HasSuffix(bars.ReplaceAllString(between, ""), ">") {
		d.join(from, to)
	}
	if strings.HasPrefix(between, "<") {
		d.join(to, from)
	}
}

// between is the arrow or the plain line that a text starts with.
func between(text string) string {
	if found := link.FindString(text); found != "" {
		return found
	}
	return plain.FindString(text)
}

func (d *diagram) join(from, to []*node) {
	for _, one := range from {
		for _, other := range to {
			d.arrows = append(d.arrows, arrow{one, other})
		}
	}
}

// nodesOf reads the nodes that a line starts with, which an & joins, and returns what is after them.
func (d *diagram) nodesOf(line string) ([]*node, string, bool) {
	var all []*node
	for {
		one, rest, ok := d.nodeOf(line)
		if !ok {
			return nil, "", false
		}
		all = append(all, one)
		if line, ok = strings.CutPrefix(rest, "&"); !ok {
			return all, rest, true
		}
		line = strings.TrimSpace(line)
	}
}

func (d *diagram) nodeOf(line string) (*node, string, bool) {
	name := id.FindString(line)
	words, rest, ok := shape(line[len(name):])
	if name == "" || !ok {
		return nil, "", false
	}
	made := d.node(name)
	if found := named.FindStringSubmatch(words); found != nil {
		made.names = number.FindAllString(found[1], -1)
	}
	if found := kind.FindStringSubmatch(rest); found != nil {
		made.persona = found[1] == "persona"
		rest = rest[len(found[0]):]
	}
	return made, strings.TrimSpace(rest), true
}

func (d *diagram) node(id string) *node {
	if held := one(d.nodes, func(node *node) bool { return node.id == id }); held != nil {
		return held
	}
	made := &node{id: id}
	d.nodes = append(d.nodes, made)
	return made
}

// deeper is how far a letter goes into the brackets of a node's shape, or out of them.
var deeper = map[rune]int{'(': 1, '[': 1, '{': 1, ')': -1, ']': -1, '}': -1}

// quotes are words in which a bracket is only a letter.
var quotes = regexp.MustCompile(`"[^"]*"`)

// shape reads the brackets after a node's name, with the words in them, and returns what is after them.
func shape(text string) (words, rest string, ok bool) {
	// Blanks in place of the quoted words keep every other letter where it is.
	bare := quotes.ReplaceAllStringFunc(text, func(quoted string) string { return strings.Repeat(" ", len(quoted)) })
	depth := 0
	for at, letter := range bare {
		depth += deeper[letter]
		if depth == 0 && at == 0 {
			return "", text, true
		}
		if depth == 0 {
			return text[:at+1], text[at+1:], true
		}
	}
	return "", "", text == ""
}

// place is where the diagram first names a requirement or its doc, or after every node when it never does.
func (d *diagram) place(one *requirement) int {
	at := slices.IndexFunc(d.nodes, func(node *node) bool { return node.shows(one) })
	if at < 0 {
		return len(d.nodes)
	}
	return at
}

// placeOf is where the diagram first names anything in a doc.
func (d *diagram) placeOf(one *doc) int {
	first := len(d.nodes)
	for _, held := range one.requirements {
		first = min(first, d.place(held))
	}
	return first
}

// before is the nodes with an arrow to this one.
func (d *diagram) before(to *node) []*node {
	var all []*node
	for _, one := range d.arrows {
		if one.to == to {
			all = append(all, one.from)
		}
	}
	return all
}

// walk is every node an arrow reaches from a persona, the nearest first, then the rest.
func (d *diagram) walk() []*node {
	line := some(d.nodes, func(node *node) bool { return node.persona })
	for at := 0; at < len(line); at++ {
		line = joined(line, d.beyond(line[at]))
	}
	return joined(line, d.nodes)
}

// beyond is the nodes with an arrow from this one.
func (d *diagram) beyond(from *node) []*node {
	var all []*node
	for _, one := range d.arrows {
		if one.from == from {
			all = append(all, one.to)
		}
	}
	return all
}

// joined is a list with each of some more nodes that is not in it yet.
func joined(line, more []*node) []*node {
	for _, one := range more {
		if !slices.Contains(line, one) {
			line = append(line, one)
		}
	}
	return line
}
