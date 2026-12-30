package swift

import (
	"slices"
	"strings"
)

// Func is a function with a body.
type Func struct {
	Name string
	// Types are the ones it is in, from the outside in.
	Types []string
	// Labels are its parameters as a caller names them, such as _:at:, or nothing when it takes none.
	Labels string
	// Testing is whether Swift Testing runs it, as @Test says.
	Testing bool
	body    []token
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

// Call is one call in a body, with the text it gives first. Text is blank when it is not plain text.
type Call struct{ Name, Text string }

// Calls are what the body calls, in order.
func (f Func) Calls() []Call {
	var calls []Call
	for at, one := range f.body {
		if one.kind != word || !tokenAt(f.body, at+1).is("(") {
			continue
		}
		call := Call{Name: one.says}
		if first := tokenAt(f.body, at+2); first.kind == text {
			call.Text = first.says
		}
		calls = append(calls, call)
	}
	return calls
}

// tokenAt is a token by its place, or a blank one past the end.
func tokenAt(tokens []token, at int) token {
	if at < len(tokens) {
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

// passTo stops at a mark that is in no brackets, and says whether it is there before the next declaration.
func (p *parser) passTo(want string) bool {
	for depth := 0; p.at < len(p.tokens); p.at++ {
		one := p.tokens[p.at]
		if depth == 0 && one.is(want, "}", "func") {
			return one.is(want)
		}
		depth += one.turn([]string{"(", "["}, []string{")", "]"})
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
	if !p.passTo("{") {
		return
	}
	one.body = p.group("{", "}")
	p.found.Funcs = append(p.found.Funcs, one)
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
