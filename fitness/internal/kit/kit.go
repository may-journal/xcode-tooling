// Package kit is what this repo's own checks share: the files they read, their
// settings, and how they answer Fitness Runner. It uses the standard library
// alone, so a check adds no dependency.
//
// A check is a folder of fitness/ with a README.md and a main.go:
//
//	var rule = kit.Check{Name: "no-todo", Files: `\.css$`, Run: judge}
//
//	func main() { kit.Main(rule) }
//
// Its settings are the fields of a struct, whose values are the defaults:
//
//	var settings = struct {
//		MaxLines int `json:"maxLines" says:"The most lines one file may have."`
//	}{MaxLines: 300}
//
// The .fitnessrc.json of a repo sets them under the check's name, as noTodo for
// no-todo. A name or a type that is wrong there fails the check.
package kit

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Check is one rule about the repo.
type Check struct {
	// Name is the check's folder.
	Name string
	// Files is an RE2 pattern for the paths the check reads. Fitness skips the
	// check when a commit changes none of them.
	Files string
	// Settings points to a struct that holds each setting's default, or is nil.
	Settings any
	// Run returns what breaks the rule. An error fails the check too.
	Run func(repo *Repo) ([]Finding, error)
}

// Finding is one place that breaks a rule.
type Finding struct {
	// File is the path from the repo's root.
	File string `json:"file,omitempty"`
	// Line counts from 1, and 0 means the whole file.
	Line int `json:"line,omitempty"`
	// Rule is the check's name, which Answer fills in.
	Rule string `json:"rule"`
	// Message says what is wrong.
	Message string `json:"message"`
	// Fix says what to do instead.
	Fix string `json:"fix,omitempty"`
}

// String is the line a person reads.
func (f Finding) String() string {
	line := f.Message
	if f.Fix != "" {
		line += "; " + f.Fix
	}
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", f.File, f.Line, line)
	}
	if f.File != "" {
		return f.File + ": " + line
	}
	return line
}

// Result is the one JSON object a check prints.
type Result struct {
	Ok           bool      `json:"ok"`
	Errors       []string  `json:"errors"`
	FilesChecked int       `json:"filesChecked"`
	Findings     []Finding `json:"findings,omitempty"`
}

// Main answers Fitness Runner for the check, then exits.
func Main(c Check) {
	os.Exit(run(c, os.Args[1:], os.Stdout))
}

// run answers args on out, and returns the exit code.
func run(c Check, args []string, out io.Writer) int {
	var answer any
	code := 0
	if slices.Contains(args, "--describe") {
		answer = describe(c)
	} else {
		result := Answer(c, &Repo{Root: rootIn(args)})
		answer, code = result, exitCode(result)
	}
	if json.NewEncoder(out).Encode(answer) != nil {
		return 1
	}
	return code
}

// exitCode is 0 for a pass and 1 for a failure.
func exitCode(r Result) int {
	if r.Ok {
		return 0
	}
	return 1
}

// rootIn is the folder that --root names, or the working folder.
func rootIn(args []string) string {
	for i, arg := range args {
		if root, found := strings.CutPrefix(arg, "--root="); found {
			return root
		}
		if arg == "--root" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return "."
}

// Answer judges the repo. A check that breaks fails, since it would otherwise
// let the commit through.
func Answer(c Check, repo *Repo) (result Result) {
	defer func() {
		if broke := recover(); broke != nil {
			result = failed(repo, fmt.Errorf("%s broke: %v", c.Name, broke))
		}
	}()
	if err := configure(c, repo); err != nil {
		return failed(repo, err)
	}
	found, err := c.Run(repo)
	if err != nil {
		return failed(repo, err)
	}
	return answered(c, repo, found)
}

// failed is the result of a check that could not judge.
func failed(repo *Repo, err error) Result {
	return Result{Errors: []string{err.Error()}, FilesChecked: len(repo.read)}
}

// answered is the result for the findings, in file and line order, each once.
func answered(c Check, repo *Repo, found []Finding) Result {
	for i := range found {
		found[i].Rule = c.Name
	}
	slices.SortStableFunc(found, inOrder)
	found = slices.Compact(found)
	lines := make([]string, len(found))
	for i, f := range found {
		lines[i] = f.String()
	}
	return Result{Ok: len(found) == 0, Errors: lines, FilesChecked: len(repo.read), Findings: found}
}

// inOrder sorts findings by file, then line, then message.
func inOrder(a, b Finding) int {
	if order := strings.Compare(a.File, b.File); order != 0 {
		return order
	}
	if a.Line != b.Line {
		return a.Line - b.Line
	}
	return strings.Compare(a.Message, b.Message)
}
