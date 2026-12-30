package css

import (
	"fmt"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// File is one parsed stylesheet.
type File struct {
	Path  string
	Lines int
	// Set is every stylesheet the check reads, this one too, since layers and motion cross files.
	Set  []*File
	root *Rule
}

// Rule is a style rule, or an at-rule with or without a block.
type Rule struct {
	// At is the at-rule's name in lower case, without its @. A style rule has none.
	At       string
	Prelude  []Token
	Line     int
	HasBlock bool
	Parent   *Rule
	Rules    []*Rule
	Decls    []Decl
}

// Decl is one property with its value. A property's name is in lower case, but a custom property
// keeps its own spelling.
type Decl struct {
	Name      string
	Value     []Token
	Important bool
	Line      int
	In        *Rule
	// place grows through the file, since a line may hold two declarations.
	place int
}

// Find makes a finding on a line of this file.
func (f *File) Find(line int, message, fix string) kit.Finding {
	return kit.Finding{File: f.Path, Line: line, Message: message, Fix: fix}
}

// Parse reads one stylesheet. A block that does not close is an error, since every rule after it
// would be judged as something it isn't.
func Parse(path, text string) (*File, error) {
	p := parser{path: path, rest: scan(text)}
	root := &Rule{At: "stylesheet", HasBlock: true}
	if err := p.block(root); err != nil {
		return nil, err
	}
	file := &File{Path: path, Lines: countLines(text), root: root}
	file.Set = []*File{file}
	return file, nil
}

func countLines(text string) int {
	return len(strings.Split(strings.TrimSuffix(text, "\n"), "\n"))
}

type parser struct {
	path string
	rest []Token
}

func (p *parser) block(owner *Rule) error {
	for {
		p.skip()
		if len(p.rest) == 0 {
			return p.ended(owner)
		}
		if p.rest[0].Is("}") {
			return p.closed(owner)
		}
		if err := p.statement(owner); err != nil {
			return err
		}
	}
}

// skip drops what may stand between two statements.
func (p *parser) skip() {
	for len(p.rest) > 0 && (p.rest[0].Kind == Space || p.rest[0].Is(";")) {
		p.rest = p.rest[1:]
	}
}

func (p *parser) ended(owner *Rule) error {
	if owner.Parent == nil {
		return nil
	}
	return fmt.Errorf("%s:%d: the block that opens here never closes; add its }", p.path, owner.Line)
}

func (p *parser) closed(owner *Rule) error {
	if owner.Parent == nil {
		return fmt.Errorf("%s:%d: this } closes no block; remove it", p.path, p.rest[0].Line)
	}
	p.rest = p.rest[1:]
	return nil
}

func (p *parser) statement(owner *Rule) error {
	head := p.head()
	if len(p.rest) > 0 && p.rest[0].Is("{") {
		p.rest = p.rest[1:]
		rule := owner.add(head, p.lineOf(head))
		rule.HasBlock = true
		return p.block(rule)
	}
	if head[0].Kind == At {
		owner.add(head, head[0].Line)
		return nil
	}
	owner.declare(head, -len(p.rest))
	return nil
}

// lineOf is where a rule starts. A block with no selector starts at its brace.
func (p *parser) lineOf(head []Token) int {
	if len(head) > 0 {
		return head[0].Line
	}
	if len(p.rest) > 0 {
		return p.rest[0].Line
	}
	return 1
}

// head takes the tokens up to the ; or { or } that ends this selector, at-rule or declaration.
func (p *parser) head() []Token {
	end := 0
	if isCustom(p.rest) {
		end = customEnd(p.rest)
	} else {
		end = plainEnd(p.rest)
	}
	head := Trim(p.rest[:end])
	p.rest = p.rest[end:]
	return head
}

func isCustom(tokens []Token) bool {
	if !strings.HasPrefix(tokens[0].Text, "--") || len(tokens) < 2 {
		return false
	}
	after := Trim(tokens[1:min(len(tokens), 3)])
	return len(after) > 0 && after[0].Is(":")
}

func plainEnd(tokens []Token) int {
	depth := 0
	for i, t := range tokens {
		if t.IsAny("{", "}") || depth <= 0 && t.Is(";") {
			return i
		}
		depth += step(t)
	}
	return len(tokens)
}

// customEnd lets a custom property's value hold blocks of its own.
func customEnd(tokens []Token) int {
	depth := 0
	for i, t := range tokens {
		if depth == 0 && t.IsAny(";", "}") {
			return i
		}
		depth += step(t)
	}
	return len(tokens)
}

// step is how much deeper the text is after a token.
func step(t Token) int {
	if t.Kind == Function || t.IsAny("(", "[", "{") {
		return 1
	}
	if t.IsAny(")", "]", "}") {
		return -1
	}
	return 0
}

func (r *Rule) add(head []Token, line int) *Rule {
	rule := &Rule{Prelude: head, Line: line, Parent: r}
	if len(head) > 0 && head[0].Kind == At {
		rule.At = strings.ToLower(head[0].Text[1:])
		rule.Prelude = Trim(head[1:])
	}
	r.Rules = append(r.Rules, rule)
	return rule
}

// declare adds a declaration. Text without a colon is none, and a browser drops it too.
func (r *Rule) declare(head []Token, place int) {
	name, value, found := Cut(head, ":")
	if !found || len(name) != 1 {
		return
	}
	decl := Decl{Name: name[0].Text, Line: name[0].Line, In: r, place: place}
	if !decl.IsCustom() {
		decl.Name = strings.ToLower(decl.Name)
	}
	decl.Value, _, decl.Important = Cut(value, "!")
	r.Decls = append(r.Decls, decl)
}

// Cut splits tokens at the first one that is this mark, outside any bracket.
func Cut(tokens []Token, mark string) (before, after []Token, found bool) {
	depth := 0
	for i, t := range tokens {
		if depth == 0 && t.Is(mark) {
			return Trim(tokens[:i]), Trim(tokens[i+1:]), true
		}
		depth += step(t)
	}
	return Trim(tokens), nil, false
}

// IsCustom reports whether the declaration sets a custom property.
func (d Decl) IsCustom() bool { return strings.HasPrefix(d.Name, "--") }

// Rules lists every rule of the file, at any depth, as the file orders them.
func (f *File) Rules() []*Rule { return f.root.within() }

func (r *Rule) within() []*Rule {
	var found []*Rule
	for _, rule := range r.Rules {
		found = append(append(found, rule), rule.within()...)
	}
	return found
}

// Decls lists every declaration of the file, at any depth.
func (f *File) Decls() []Decl { return f.root.AllDecls() }

// AllDecls lists the declarations of a rule and of every rule inside it.
func (r *Rule) AllDecls() []Decl {
	found := append([]Decl(nil), r.Decls...)
	for _, rule := range r.Rules {
		found = append(found, rule.AllDecls()...)
	}
	return found
}

// Inside reports whether a rule sits in an at-rule of one of these names, at any depth.
func (r *Rule) Inside(names ...string) bool {
	return r.Above(func(rule *Rule) bool {
		return Token{Kind: Ident, Text: rule.At}.IsAny(names...)
	}) != nil
}

// Above is the nearest rule that holds true, from this one outward, or nil.
func (r *Rule) Above(holds func(*Rule) bool) *Rule {
	for rule := r; rule != nil; rule = rule.Parent {
		if holds(rule) {
			return rule
		}
	}
	return nil
}
