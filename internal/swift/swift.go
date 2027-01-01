package swift

import (
	"slices"
	"strings"
)

// Func is a function with a body, or a property that has one. The start of a type has the type's name.
type Func struct {
	Name string
	// Types are the ones it is in, from the outside in.
	Types []string
	// Labels are its parameters as a caller names them, such as _:at:, or nothing when it takes none.
	Labels string
	// Testing is whether Swift Testing runs it, as @Test says.
	Testing bool
	// File is where it is, which the caller that read the file knows.
	File string
	body []token
}

// Alias is another name for a type, such as one that two targets each give their own suite.
type Alias struct {
	Name string
	// Types are the ones it stands for, from the outside in.
	Types []string
}

// File is what this reads of a file. A function inside another's body is part of that body.
type File struct {
	Funcs   []Func
	Aliases []Alias
}

// Use is one name in a body.
type Use struct {
	Name string
	// Text is what a call gives first, or blank when that is not plain text.
	Text string
	// Called is whether a bracket follows the name. A property, or a call with a closure alone, has none.
	Called bool
	// Own is whether the name is said of nothing or of self, so it is first looked for in the types around it.
	Own bool
}

// Uses are the names in the body, in order.
func (f Func) Uses() []Use {
	var uses []Use
	for at, one := range f.body {
		if one.kind == word {
			uses = append(uses, f.useAt(at))
		}
	}
	return uses
}

func (f Func) useAt(at int) Use {
	use := Use{Name: f.body[at].says, Called: tokenAt(f.body, at+1).is("(")}
	use.Own = !tokenAt(f.body, at-1).is(".") || tokenAt(f.body, at-2).is("self")
	if first := tokenAt(f.body, at+2); use.Called && first.kind == text {
		use.Text = first.says
	}
	return use
}

// tokenAt is a token by its place, or a blank one outside of them.
func tokenAt(tokens []token, at int) token {
	if at >= 0 && at < len(tokens) {
		return tokens[at]
	}
	return token{}
}

// parser walks a file's tokens, and keeps the types it is in.
type parser struct {
	tokens []token
	at     int
	// open are the brackets it is in, each with the types that it adds.
	open    [][]string
	testing bool
	found   File
}

// reads is how to read what a word or a mark starts. Each one moves the parser on.
var reads = map[string]func(*parser){
	"{":         (*parser).goIn,
	"}":         (*parser).goOut,
	"@":         (*parser).attribute,
	"func":      (*parser).function,
	"typealias": (*parser).alias,
	"var":       (*parser).property,
	"let":       (*parser).property,
	"init":      (*parser).start,
	"struct":    (*parser).named,
	"class":     (*parser).named,
	"enum":      (*parser).named,
	"actor":     (*parser).named,
	"extension": (*parser).named,
}

// Read reads a file.
func Read(source string) File {
	p := &parser{tokens: lex(source)}
	for p.at < len(p.tokens) {
		one := p.peek(0)
		p.at++
		if read, ok := reads[one.says]; ok && one.kind < text {
			read(p)
		}
	}
	return p.found
}

func (p *parser) peek(ahead int) token { return tokenAt(p.tokens, p.at+ahead) }

func (p *parser) goIn() { p.open = append(p.open, nil) }

func (p *parser) goOut() { p.open = p.open[:max(len(p.open)-1, 0)] }

func (p *parser) attribute() { p.testing = p.testing || p.peek(0).is("Test") }

// named reads a type's name, and goes in past its bracket. A class func or a class var is no type.
func (p *parser) named() {
	if one := p.peek(0); one.kind != word || one.is("func", "var", "let", "subscript", "override") {
		return
	}
	names := p.dotted()
	p.testing = false
	if p.passTo("{") {
		p.open = append(p.open, names)
		p.at++
	}
}

// dotted reads a type's name, with the types it is in.
func (p *parser) dotted() []string {
	names := []string{p.peek(0).says}
	for p.at++; p.peek(0).is(".") && p.peek(1).kind == word; p.at += 2 {
		names = append(names, p.peek(1).says)
	}
	return names
}

func (p *parser) alias() {
	name := p.peek(0).says
	p.at++
	if p.peek(0).is("=") {
		p.at++
		p.found.Aliases = append(p.found.Aliases, Alias{Name: name, Types: p.dotted()})
	}
}

// declares are the words that start a declaration.
var declares = []string{"func", "var", "let", "init", "deinit", "subscript", "case", "struct", "class", "enum", "actor",
	"extension", "protocol", "typealias", "import"}

// passTo stops at a mark that is in no brackets, and says whether it is there before the next declaration.
func (p *parser) passTo(want string) bool {
	for depth := 0; p.at < len(p.tokens); p.at++ {
		one := p.tokens[p.at]
		if depth == 0 && (one.is(want, "}") || one.is(declares...)) {
			return one.is(want)
		}
		// A bracket that opened before this shuts nothing here, as after let (a, b).
		depth = max(depth+one.turn([]string{"(", "["}, []string{")", "]"}), 0)
	}
	return false
}

// function reads a function, and passes its body.
func (p *parser) function() {
	one := Func{Name: p.peek(0).says, Types: slices.Concat(p.open...), Testing: p.testing}
	p.testing = false
	p.at++
	if !p.passTo("(") {
		return
	}
	one.Labels = labels(p.group("(", ")"))
	p.bodyOf(one)
}

// property reads a property that has a body or holds a closure.
func (p *parser) property() {
	one := Func{Name: p.peek(0).says, Types: slices.Concat(p.open...)}
	p.at++
	p.bodyOf(one)
}

// start reads how a type starts, by the type's name.
func (p *parser) start() {
	types, from := slices.Concat(p.open...), p.at
	if len(types) == 0 || !p.passTo("(") {
		p.at = from
		return
	}
	p.group("(", ")")
	if !p.bodyOf(Func{Name: types[len(types)-1], Types: types[:len(types)-1]}) {
		p.at = from
	}
}

// bodyOf adds a function with the body ahead, and says whether it has one. Without one it passes nothing, since an
// attribute ahead belongs to the next declaration.
func (p *parser) bodyOf(one Func) bool {
	from := p.at
	if !p.passTo("{") {
		p.at = from
		return false
	}
	one.body = p.group("{", "}")
	p.found.Funcs = append(p.found.Funcs, one)
	return true
}

// group reads what is between a mark here and the one that closes it, and passes both.
func (p *parser) group(open, shut string) []token {
	p.at++
	from := p.at
	for depth := 1; p.at < len(p.tokens); p.at++ {
		depth += p.tokens[p.at].turn([]string{open}, []string{shut})
		if depth == 0 {
			p.at++
			return p.tokens[from : p.at-1]
		}
	}
	return p.tokens[from:]
}

// labels are the first word of each parameter, each with a colon.
func labels(inside []token) string {
	var read strings.Builder
	depth, from := 0, 0
	for at, one := range inside {
		depth += one.turn([]string{"(", "[", "{", "<"}, []string{")", "]", "}", ">"})
		if depth == 0 && one.is(",") {
			read.WriteString(label(inside[from:at]))
			from = at + 1
		}
	}
	return read.String() + label(inside[from:])
}

// label is the first word of a parameter that is no attribute, as in @ViewBuilder content.
func label(parameter []token) string {
	for at, one := range parameter {
		if one.kind == word && !tokenAt(parameter, max(at-1, 0)).is("@") {
			return one.says + ":"
		}
	}
	return ""
}
