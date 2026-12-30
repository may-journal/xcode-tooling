package main

import (
	"regexp"
	"slices"
	"strings"
)

var (
	python     = regexp.MustCompile(`^(?:python|pip)w?[0-9.]*$`)
	assignment = regexp.MustCompile(`^(\w+)\+?=(.*)$`)
	variable   = regexp.MustCompile(`^\$\{?(\w+)(?:(?::?[-=])([^}]*))?`)
	// commandOption is the option before a shell's text, alone or with others as in -euc.
	commandOption = regexp.MustCompile(`^-[a-z]*c$`)
	number        = regexp.MustCompile(`^[0-9.]+[smhd]?$`)
)

func set(list string) map[string]bool {
	found := map[string]bool{}
	for _, one := range strings.Fields(list) {
		found[one] = true
	}
	return found
}

var (
	shells = set("sh bash zsh dash ksh")
	// keywords stand before a command.
	keywords = set("if then else elif do while until ! {")
	// starters run the command that follows them and their options.
	starters = map[string]starter{
		"env": {pairs: set("-u -C -P --unset --chdir")}, "exec": {pairs: set("-a")}, "command": {looks: set("-v -V")},
		"sudo":  {pairs: set("-u -g -h -p -C -r -t -T -U -D -R --user --group --host --prompt --chdir")},
		"nohup": {}, "nice": {pairs: set("-n")}, "timeout": {pairs: set("-s -k --signal --kill-after")},
		"xargs":      {pairs: set("-n -I -P -L -s -d -a -E -R -J -S")},
		"xcrun":      {pairs: set("--sdk -sdk --toolchain -toolchain"), looks: set("-f -find --find")},
		"caffeinate": {pairs: set("-t -w")}, "arch": {pairs: set("-arch -d -e")}, "stdbuf": {pairs: set("-i -o -e")},
		"time": {pairs: set("-f -o")},
	}
	// executes are the options of find that start a command.
	executes = set("-exec -execdir -ok -okdir")
)

// starter is a command that runs another. Its pairs are the options that take a value of their own, and its
// looks those that only find a command.
type starter struct{ pairs, looks map[string]bool }

func base(path string) string { return path[strings.LastIndexByte(path, '/')+1:] }

// firstWord is the text up to the first space.
func firstWord(text string) string {
	word, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	return word
}

// pythonNames is each variable that holds the name of Python.
func pythonNames(commands [][]word) map[string]bool {
	names := map[string]bool{}
	for _, words := range commands {
		names[loopVariable(words)] = true
		for _, one := range words {
			names[pythonVariable(one.text)] = true
		}
	}
	delete(names, "")
	return names
}

func isPythonWord(one word) bool { return isPythonPath(one.text) }

// loopVariable is the variable of a loop over names of Python, or empty.
func loopVariable(words []word) string {
	if len(words) < 4 || words[0].text != "for" || !slices.ContainsFunc(words[3:], isPythonWord) {
		return ""
	}
	return words[1].text
}

// pythonVariable is the variable that the text sets to Python, or empty.
func pythonVariable(text string) string {
	found := assignment.FindStringSubmatch(text)
	if found == nil || !isPythonPath(found[2]) {
		return ""
	}
	return found[1]
}

func isPythonPath(text string) bool { return python.MatchString(base(firstWord(text))) }

// runs is the line where the command runs Python, or 0.
func runs(words []word, names map[string]bool) int {
	words = program(words)
	if len(words) == 0 {
		return 0
	}
	if isNamed(words[0].text, names) {
		return words[0].line
	}
	if inner := scripts(words); inner != nil {
		return first(inner, names)
	}
	if at := slices.IndexFunc(words, func(w word) bool { return executes[w.text] }); at >= 0 {
		return runs(words[at+1:], names)
	}
	return 0
}

func first(commands [][]word, names map[string]bool) int {
	for _, words := range commands {
		if line := runs(words, names); line > 0 {
			return line
		}
	}
	return 0
}

// isNamed reports whether the text names Python, by itself, in a variable or as a variable's default.
func isNamed(text string, names map[string]bool) bool {
	if found := variable.FindStringSubmatch(text); found != nil {
		return names[found[1]] || isPythonPath(found[2])
	}
	return isPythonPath(text)
}

// scripts is the commands in the text that a shell gets, as in sh -c "...".
func scripts(words []word) [][]word {
	name := base(words[0].text)
	if name == "eval" {
		return split(joined(words[1:]), words[0].line)
	}
	at := 1 + slices.IndexFunc(words, func(w word) bool { return commandOption.MatchString(w.text) })
	if !shells[name] || at == 0 || at == len(words) {
		return nil
	}
	return split(words[at].text, words[at].line)
}

func joined(words []word) string {
	var parts []string
	for _, one := range words {
		parts = append(parts, one.text)
	}
	return strings.Join(parts, " ")
}

// program drops what stands before the program a command runs: keywords, settings and starters with their options.
func program(words []word) []word {
	for len(words) > 0 {
		text := words[0].text
		starts, isStarter := starters[base(text)]
		switch {
		case keywords[text], assignment.MatchString(text):
			words = words[1:]
		case isStarter:
			words = starts.options(words[1:])
		default:
			return words
		}
	}
	return nil
}

// options drops a starter's own words, and every word when it only looks for a command.
func (s starter) options(words []word) []word {
	for len(words) > 0 {
		text := words[0].text
		switch {
		case s.looks[text]:
			return nil
		case s.pairs[text]:
			words = words[min(2, len(words)):]
		case strings.HasPrefix(text, "-"), number.MatchString(text):
			words = words[1:]
		default:
			return words
		}
	}
	return nil
}
