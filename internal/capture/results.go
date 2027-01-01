package capture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var (
	// ErrNeverRan is a test that names a moment and was turned off, though its run passed.
	ErrNeverRan = errors.New("never ran")
	// ErrNeverMatched is a test that a run asked for and no device has. Xcode passes over such a test in silence.
	ErrNeverMatched = errors.New("never matched")
)

// node is one part of the results that Xcode saves: a suite, a test, one case of it, or what the test said.
type node struct {
	Type       string `json:"nodeType"`
	Name       string
	Identifier string `json:"nodeIdentifier"`
	Result     string
	Children   []node
}

// all is the node with every one under it.
func (n node) all() []node {
	found := []node{n}
	for _, child := range n.Children {
		found = append(found, child.all()...)
	}
	return found
}

// passed is whether the test and each case of it passed, or left through Swift Testing's Test.cancel.
func (n node) passed() bool {
	return !slices.ContainsFunc(n.all(), func(one node) bool {
		switch one.Result {
		case "", "Passed", "Expected Failure":
			return false
		}
		return one.Result != "Skipped" || !one.cancelled()
	})
}

// cancelled is whether a skipped test says that it cancelled itself. One that was turned off says something else.
func (n node) cancelled() bool {
	return slices.ContainsFunc(n.all(), func(one node) bool {
		return one.Type == "Skip Message" && (strings.HasPrefix(one.Name, "Test cancelled") || strings.HasPrefix(one.Name, "Test case cancelled"))
	})
}

// turnedOff is whether a test never ran, and did not cancel itself.
func (n node) turnedOff() bool { return n.Result == "Skipped" && !n.cancelled() }

// results are a run's tests on one device in one look, each by its path.
type results map[string]node

// turnedOn is the result of every test but the ones that were turned off.
func (r results) turnedOn() []node {
	return slices.DeleteFunc(slices.Collect(maps.Values(r)), node.turnedOff)
}

// keyOf is a test's path without empty brackets, which Xcode's results give an XCTest and its command does not.
func keyOf(path string) string { return strings.TrimSuffix(path, "()") }

// readResults reads what Xcode saved for one device in one look, or nothing when it saved none.
func readResults(ctx context.Context, at Shot) (results, error) {
	bundle := filepath.Join(RawFolder, ShotIn(at.Device, at.Look)+".xcresult")
	if _, err := os.Stat(bundle); err != nil {
		return nil, nil
	}
	out, err := exec.CommandContext(ctx, "xcrun", "xcresulttool", "get", "test-results", "tests", "--path", bundle).Output()
	if err != nil {
		return nil, fmt.Errorf("reading the results in %s: %w", bundle, err)
	}
	return resultsIn(out)
}

// resultsIn finds each test in what Xcode's result tool printed.
func resultsIn(printed []byte) (results, error) {
	var read struct{ TestNodes []node }
	if err := json.Unmarshal(printed, &read); err != nil {
		return nil, fmt.Errorf("reading what xcresulttool printed: %w", err)
	}
	found := results{}
	for _, one := range (node{Children: read.TestNodes}).all() {
		if one.Type == "Test Case" {
			found[keyOf(one.Identifier)] = one
		}
	}
	return found, nil
}

// judge puts each wanted shot that never arrived in the list, and fails with each test that did not run.
func (r *Run) judge(ctx context.Context, list *List, wanted []Shot) error {
	var faults []error
	ran := results{}
	for _, at := range EachPlace(r.Config, r.Looks, "", "") {
		read, err := readResults(ctx, at)
		maps.Copy(ran, read)
		faults = append(faults, err, r.sort(list, wanted, at, read))
	}
	inOrder := func(a, b Shot) int { return slices.Index(wanted, a) - slices.Index(wanted, b) }
	slices.SortFunc(list.Missing, inOrder)
	slices.SortFunc(list.Absent, inOrder)
	return errors.Join(append(faults, r.match(list, ran))...)
}

// sort lists the shots that never arrived from one place.
func (r *Run) sort(list *List, wanted []Shot, at Shot, read results) error {
	var faults []error
	for _, shot := range wanted {
		if shot.place() == at && !list.Has(shot) {
			faults = append(faults, r.lacks(list, shot, read))
		}
	}
	return errors.Join(faults...)
}

// lacks lists a shot as absent when another device took it, and every test of its requirement that ran here passed
// without it. Any other is missing.
func (r *Run) lacks(list *List, shot Shot, read results) error {
	if list.isElsewhere(shot) && r.passed(shot.Requirement, read) {
		list.Absent = append(list.Absent, shot)
		return nil
	}
	list.Missing = append(list.Missing, shot)
	return r.off(shot, read)
}

// isElsewhere is whether another device took the same moment.
func (l *List) isElsewhere(shot Shot) bool {
	return slices.ContainsFunc(l.Captures, func(one Picture) bool { return one.Name() == shot.Name() && one.Device != shot.Device })
}

// resultsOf are the results of each test here that is one of these. With no tests they are all that were turned on, since
// nothing says which one leaves a number.
func (r *Run) resultsOf(read results, isOne func(Test) bool) []node {
	if r.Tests == nil {
		return read.turnedOn()
	}
	var found []node
	for _, test := range r.Tests {
		if one, ran := read[keyOf(test.Path)]; ran && isOne(test) {
			found = append(found, one)
		}
	}
	return found
}

// passed is whether a requirement has a test here, and none that did not pass.
func (r *Run) passed(requirement string, read results) bool {
	found := r.resultsOf(read, func(test Test) bool { return test.Requirement == requirement })
	return len(found) > 0 && !slices.ContainsFunc(found, func(one node) bool { return !one.passed() })
}

// off names a test for a missing shot that was turned off, or nothing.
func (r *Run) off(shot Shot, read results) error {
	found := r.resultsOf(read, func(test Test) bool { return test.Requirement == shot.Requirement && test.Names(shot.Moment) })
	at := slices.IndexFunc(found, node.turnedOff)
	if at < 0 {
		return nil
	}
	return fmt.Errorf("%s %w on %s", found[at].Identifier, ErrNeverRan, shot.Device)
}

// match lists each test that no device ran. One that some target lacks is fine once another device ran it.
func (r *Run) match(list *List, ran results) error {
	var faults []error
	for _, test := range r.Tests {
		isRun := func(path string) bool { _, has := ran[keyOf(path)]; return has }
		if !slices.ContainsFunc(test.Paths, isRun) {
			list.NeverMatched = append(list.NeverMatched, test.Path)
			faults = append(faults, fmt.Errorf("%s %w, so no device ran it", test.Path, ErrNeverMatched))
		}
	}
	return errors.Join(faults...)
}
