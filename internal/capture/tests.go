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
	// Moments are the ones it names in plain text.
	Moments []string
	// Open is whether it can name others, such as from a function that it calls.
	Open bool
}

// Names is whether the test can take a picture of a moment.
func (t Test) Names(moment string) bool { return t.Open || slices.Contains(t.Moments, moment) }

var testName = regexp.MustCompile(`^test(\d{4})_(\d+)(?:_\w+)?$`)

// requirementOf is the number in a test's name, or nothing.
func requirementOf(name string) string {
	if found := testName.FindStringSubmatch(name); found != nil {
		return found[1] + "." + found[2]
	}
	return ""
}

// Tests finds every requirement test in the app's Swift files that names a moment, in the order of the requirements.
func Tests(root string) ([]Test, error) {
	source, err := read(root)
	if err != nil {
		return nil, err
	}
	helpers := helpersIn(source.Funcs)
	var tests []Test
	for _, one := range source.Funcs {
		tests = append(tests, testsOf(one, helpers, source.Aliases)...)
	}
	slices.SortStableFunc(tests, func(a, b Test) int {
		return cmp.Or(cmp.Compare(a.Requirement, b.Requirement), cmp.Compare(a.Path, b.Path))
	})
	return tests, nil
}

// testsOf is a function as a test, once for each type that its suite stands for, or none when it names no moment.
func testsOf(one swift.Func, helpers map[string]bool, aliases []swift.Alias) []Test {
	test := Test{Requirement: requirementOf(one.Name)}
	if test.Requirement == "" || !reaches(one, helpers) {
		return nil
	}
	for _, call := range one.Calls() {
		test.reads(call, helpers)
	}
	var tests []Test
	for _, types := range standsFor(aliases, one.Types) {
		test.Path = pathOf(one, types)
		tests = append(tests, test)
	}
	return tests
}

// reads adds what a call in the test asks for.
func (t *Test) reads(call swift.Call, helpers map[string]bool) {
	if call.Name == asks && call.Text != "" {
		t.Moments = append(t.Moments, call.Text)
		return
	}
	t.Open = t.Open || helpers[call.Name]
}

// reaches is whether a function calls one of the helpers.
func reaches(one swift.Func, helpers map[string]bool) bool {
	return slices.ContainsFunc(one.Calls(), func(call swift.Call) bool { return helpers[call.Name] })
}

// helpersIn names each function that a test can reach a moment through, and the call for a moment itself.
func helpersIn(all []swift.Func) map[string]bool {
	helpers := map[string]bool{asks: true}
	for before := 0; before != len(helpers); {
		before = len(helpers)
		for _, one := range all {
			if requirementOf(one.Name) == "" && reaches(one, helpers) {
				helpers[one.Name] = true
			}
		}
	}
	return helpers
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
