// Package release reads the file that says what a release shows, and frames its App Store pictures.
package release

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/capture"
)

// Feature is one thing the release shows: a moment of a requirement's test.
type Feature struct {
	Requirement string
	Moment      string
	Headline    string
	// Show is where it goes: store, website or both.
	Show []string
}

func (f Feature) name() string { return f.Requirement + "-" + f.Moment }

func (f Feature) inStore() bool { return slices.Contains(f.Show, "store") }

// File is a release file.
type File struct {
	Path     string `json:"-"`
	Release  string
	Features []Feature
}

// Load reads a release file, and names every fault in it.
func Load(path string) (*File, error) {
	f := &File{Path: path}
	if err := capture.ReadJSON(path, f); err != nil {
		return nil, err
	}
	return f, faulty(path, f.faults())
}

func faulty(path string, faults []string) error {
	if len(faults) == 0 {
		return nil
	}
	return fmt.Errorf("%s %w:\n  %s", path, capture.ErrFaults, strings.Join(faults, "\n  "))
}

// Pictures is the folder for the framed pictures, beside the file.
func (f *File) Pictures() string { return strings.TrimSuffix(f.Path, filepath.Ext(f.Path)) }

var (
	number = regexp.MustCompile(`^\d{4}\.\d+$`)
	moment = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	line   = regexp.MustCompile(`^[^\t\r\n]*[^\s][^\t\r\n]*$`)
)

func (f *File) faults() []string {
	var faults []string
	if name := filepath.Base(f.Pictures()); f.Release != name {
		faults = append(faults, fmt.Sprintf("release is %q, and the file is named for %q", f.Release, name))
	}
	if len(f.Features) == 0 {
		faults = append(faults, "it lists no features")
	}
	for at, feature := range f.Features {
		for _, fault := range append(feature.faults(), feature.again(f.Features[:at])...) {
			faults = append(faults, fmt.Sprintf("feature %d %s", at+1, fault))
		}
	}
	return faults
}

// again is a fault when an earlier feature shows the same.
func (f Feature) again(earlier []Feature) []string {
	if slices.ContainsFunc(earlier, func(one Feature) bool { return one.name() == f.name() }) {
		return []string{fmt.Sprintf("shows %s of %s again", f.Moment, f.Requirement)}
	}
	return nil
}

func (f Feature) faults() []string {
	var faults []string
	for _, rule := range []struct {
		kept bool
		says string
	}{
		{number.MatchString(f.Requirement), fmt.Sprintf("has the requirement %q, which is no number such as 0102.1", f.Requirement)},
		{moment.MatchString(f.Moment), fmt.Sprintf("has the moment %q, which is no name such as open", f.Moment)},
		{f.isShown(), "needs a show list of store, website or both"},
		{!f.inStore() || line.MatchString(f.Headline), "is in the store, so it needs a headline on one line"},
	} {
		if !rule.kept {
			faults = append(faults, rule.says)
		}
	}
	return faults
}

func (f Feature) isShown() bool {
	isUnknown := func(place string) bool { return place != "store" && place != "website" }
	return len(f.Show) > 0 && !slices.ContainsFunc(f.Show, isUnknown)
}

// Tests are the app's tests that take the features' pictures.
func (f *File) Tests(all []capture.Test) ([]capture.Test, error) {
	var picked []capture.Test
	var faults []string
	for _, feature := range f.Features {
		proofs := feature.tests(all)
		if proofs == nil {
			faults = append(faults, fmt.Sprintf("%s has no test that names the moment %s", feature.Requirement, feature.Moment))
		}
		picked = append(picked, slices.DeleteFunc(proofs, func(test capture.Test) bool { return holds(picked, test) })...)
	}
	return picked, faulty(f.Path, faults)
}

func (f Feature) tests(all []capture.Test) []capture.Test {
	var proofs []capture.Test
	for _, test := range all {
		if test.Requirement == f.Requirement && test.Names(f.Moment) {
			proofs = append(proofs, test)
		}
	}
	return proofs
}

func holds(tests []capture.Test, test capture.Test) bool {
	return slices.ContainsFunc(tests, func(one capture.Test) bool { return one.Path == test.Path && one.Second == test.Second })
}

// Wanted is every feature on each device in each look.
func (f *File) Wanted(c *capture.Config, looks []string) []capture.Shot {
	var all []capture.Shot
	for _, feature := range f.Features {
		all = append(all, capture.EachPlace(c, looks, feature.Requirement, feature.Moment)...)
	}
	return all
}
