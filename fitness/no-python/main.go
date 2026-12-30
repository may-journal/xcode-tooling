// no-python keeps this repo's programs in Swift and Go.
//
// macOS ships only a stub of Python, so a script in it needs Xcode's copy, whose
// version nobody here picks. Each language also needs its own tests and its own
// readers. A tool for an app is Swift, a check is Go, and a shell script only
// starts them.
package main

import (
	"path"
	"regexp"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

const fix = "write it in Swift or Go"

var (
	// isShell finds a shell script by its name, and shellLine by its first line.
	isShell   = regexp.MustCompile(`(?i)\.(?:sh|bash|zsh|ksh|command)$`)
	shellLine = regexp.MustCompile(`^#!.*\b(?:ba|z|k|da)?sh\b`)
	// pythonLine is a first line that hands the file to Python.
	pythonLine = regexp.MustCompile(`^#!.*\bpython[0-9.]*\b`)
	// isWorkflow finds a workflow, or an action one runs.
	isWorkflow = regexp.MustCompile(`(?i)^\.github/.*\.ya?ml$|(?:^|/)action\.ya?ml$`)
	isPython   = regexp.MustCompile(`(?i)\.py[iw]?$`)
)

var rule = kit.Check{Name: "no-python", Files: `.`, Run: func(repo *kit.Repo) ([]kit.Finding, error) {
	files, err := repo.Files("")
	var found []kit.Finding
	for _, file := range files {
		for _, one := range judge(file) {
			found = append(found, kit.Finding{File: file.Path, Line: one.line, Message: one.text, Fix: fix})
		}
	}
	return found, err
}}

// note is what is wrong at a line.
type note struct {
	line int
	text string
}

func judge(file kit.File) []note {
	if isPython.MatchString(file.Path) {
		return []note{{0, "this is a Python file"}}
	}
	if pythonLine.MatchString(file.Text) {
		return []note{{1, "Python runs this file"}}
	}
	if isWorkflow.MatchString(file.Path) {
		return inWorkflow(file.Text)
	}
	return ifShell(file)
}

func ifShell(file kit.File) []note {
	if !isShell.MatchString(path.Base(file.Path)) && !shellLine.MatchString(file.Text) {
		return nil
	}
	return inShell(file.Text, 1)
}

// inShell notes each command of a shell script that runs Python.
func inShell(text string, line int) []note {
	commands := split(text, line)
	names := pythonNames(commands)
	var found []note
	for _, words := range commands {
		if at := runs(words, names); at > 0 {
			found = append(found, note{at, "this command runs Python"})
		}
	}
	return found
}

func main() { kit.Main(rule) }
