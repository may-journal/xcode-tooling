// Package capture takes the pictures that an app's requirement tests name, and lists them.
package capture

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/swift"
)

// asks is the call by which a test names a moment, as apple-ui-testing-library has it.
const asks = "moment"

// Test is a requirement's test that names a moment.
type Test struct {
	// Requirement is the number of what it proves, such as 0102.1.
	Requirement string
	// Path is how xcodebuild names it, after its target.
	Path string
	// Paths are that one and the function's others, where an alias gives its suite more names.
	Paths []string
	// Second is whether it is in the second target of the config.
	Second bool
	// Moments are the ones it names in plain text.
	Moments []string
	// Open is whether it can name others, such as from a function that it calls.
	Open bool
}

// Names is whether the test can take a picture of a moment.
func (t Test) Names(moment string) bool { return t.Open || slices.Contains(t.Moments, moment) }

// testName is what apple-ui-testing-library reads a requirement from, so any words can follow the number.
// A name with a space in it has backticks.
var testName = regexp.MustCompile("^`?test(\\d{4})_(\\d+)(?:\\D.*)?$")

// requirementOf is the number in a test's name, or nothing.
func requirementOf(name string) string {
	if found := testName.FindStringSubmatch(name); found != nil {
		return found[1] + "." + found[2]
	}
	return ""
}

// Tests finds every requirement test in the app's Swift files that names a moment, in the order of the requirements.
// Those in the second target's folder are its own, and each other one is the first's.
func Tests(root string, beside *Second) ([]Test, error) {
	source, err := read(root)
	if err != nil {
		return nil, err
	}
	second, err := beside.under(root, source.Funcs)
	if err != nil {
		return nil, err
	}
	helpers := helpersIn(source.Funcs)
	var tests []Test
	for _, one := range source.Funcs {
		tests = append(tests, markedTests(testsOf(one, helpers, source.Aliases), isUnder(one.File, second))...)
	}
	slices.SortStableFunc(tests, func(a, b Test) int {
		return cmp.Or(cmp.Compare(a.Requirement, b.Requirement), cmp.Compare(a.Path, b.Path))
	})
	return tests, nil
}

// testsOf is a function as a test, once for each type that its suite stands for, or none when it names no moment.
func testsOf(one swift.Func, helpers helpers, aliases []swift.Alias) []Test {
	test := Test{Requirement: requirementOf(one.Name)}
	if test.Requirement == "" || !helpers.reachedBy(one) {
		return nil
	}
	for _, use := range one.Uses() {
		test.reads(use, helpers.has(one, use))
	}
	for _, types := range standsFor(aliases, one.Types) {
		test.Paths = append(test.Paths, pathOf(one, types))
	}
	return test.each()
}

// each is the test once for each of its paths.
func (t Test) each() []Test {
	tests := make([]Test, len(t.Paths))
	for at, path := range t.Paths {
		tests[at] = t
		tests[at].Path = path
	}
	return tests
}

// reads adds a moment that the test names in plain text. Any other way to a moment leaves it open.
func (t *Test) reads(use swift.Use, shoots bool) {
	if names(use) && use.Text != "" {
		t.Moments = append(t.Moments, use.Text)
		return
	}
	t.Open = t.Open || shoots
}

// names is whether a use is the call that names a moment.
func names(use swift.Use) bool { return use.Called && use.Name == asks }

// helper is a function, or a property, that a test can reach a moment through.
type helper struct {
	swift.Func
	shoots bool
}

// helpers are the app's functions by name. A subscript and an operator are not among them.
type helpers map[string][]*helper

// helpersIn finds each function that names a moment, or that uses one which does.
func helpersIn(all []swift.Func) helpers {
	found := helpers{}
	for _, one := range all {
		if requirementOf(one.Name) == "" {
			found[one.Name] = append(found[one.Name], &helper{Func: one})
		}
	}
	for found.spreads() {
	}
	return found
}

// spreads marks each function that uses a marked one, and says whether there was any.
func (h helpers) spreads() bool {
	any := false
	for _, same := range h {
		for _, one := range same {
			if !one.shoots && h.reachedBy(one.Func) {
				one.shoots, any = true, true
			}
		}
	}
	return any
}

// reachedBy is whether a function can name a moment, by itself or through another.
func (h helpers) reachedBy(one swift.Func) bool {
	return slices.ContainsFunc(one.Uses(), func(use swift.Use) bool { return h.has(one, use) })
}

// has is whether a use in a function can name a moment.
func (h helpers) has(in swift.Func, use swift.Use) bool {
	return names(use) || slices.ContainsFunc(h.meant(in, use), func(one *helper) bool { return one.shoots })
}

// meant is what a use can stand for: the ones of the nearest type around it, or else every one of that name.
func (h helpers) meant(in swift.Func, use swift.Use) []*helper {
	for depth := len(in.Types); use.Own && depth > 0; depth-- {
		isNear := func(one *helper) bool { return slices.Equal(one.Types, in.Types[:depth]) }
		if slices.ContainsFunc(h[use.Name], isNear) {
			return slices.DeleteFunc(slices.Clone(h[use.Name]), func(one *helper) bool { return !isNear(one) })
		}
	}
	return h[use.Name]
}

// pathOf is a test as xcodebuild names it. Swift Testing adds the labels, and XCTest has none.
func pathOf(one swift.Func, types []string) string {
	name := one.Name
	if one.Testing {
		name += "(" + one.Labels + ")"
	}
	return strings.Join(append(slices.Clone(types), name), "/")
}

// standsFor is the types a test is in, by their own names. An alias can stand for a type in each target, and
// xcodebuild passes over a test that its target lacks.
func standsFor(aliases []swift.Alias, types []string) [][]string {
	var all [][]string
	for _, alias := range aliases {
		if slices.Index(types, alias.Name) == 0 {
			all = append(all, slices.Concat(alias.Types, types[1:]))
		}
	}
	if all == nil {
		return [][]string{types}
	}
	return all
}

// read reads every Swift file of the app.
func read(root string) (swift.File, error) {
	var all swift.File
	paths, err := swiftFiles(root)
	if err != nil {
		return all, err
	}
	for _, path := range paths {
		body, err := os.ReadFile(path)
		if err != nil {
			return all, err
		}
		file := swift.Read(string(body))
		for at := range file.Funcs {
			file.Funcs[at].File = path
		}
		all.Funcs = append(all.Funcs, file.Funcs...)
		all.Aliases = append(all.Aliases, file.Aliases...)
	}
	return all, nil
}

// swiftFiles are the app's own, and none in a hidden folder, where builds and packages are.
func swiftFiles(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case isHidden(entry):
			return filepath.SkipDir
		case filepath.Ext(path) == ".swift":
			paths = append(paths, path)
		}
		return nil
	})
	return paths, err
}

// isHidden is whether an entry is a folder such as .build. The app's root can be a lone dot.
func isHidden(entry fs.DirEntry) bool {
	return entry.IsDir() && entry.Name() != "." && strings.HasPrefix(entry.Name(), ".")
}
