package capture

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/swift"
)

// secondKey is the config's name for the second target. The capture script reads its scheme, and the tests a run adds.
const secondKey = "secondTarget"

// Second is another target whose tests name moments, such as one that drives an app of Apple's. Only a simulator runs it.
type Second struct {
	Target, Scheme string
	// Folder has the target's Swift files. It is the one named for the target when the config names none.
	Folder string
}

func (s *Second) folder() string { return cmp.Or(s.Folder, s.Target) }

func (s *Second) fault() string {
	switch {
	case s == nil:
		return ""
	case s.Target == "" || s.Scheme == "":
		return secondKey + " needs a target and a scheme"
	case !isInside(s.folder()):
		return fmt.Sprintf("%s has the folder %s, which is not one in the app", secondKey, s.folder())
	}
	return ""
}

// isInside is whether a folder is one in the app, and not the app itself.
func isInside(folder string) bool { return filepath.IsLocal(folder) && filepath.Clean(folder) != "." }

// under is the start of each path in the target's folder, or nothing without a second target. A folder with no tests is a
// fault, since each test would go to the first target.
func (s *Second) under(root string, funcs []swift.Func) (string, error) {
	if s == nil {
		return "", nil
	}
	folder := filepath.Join(root, s.folder())
	if !s.IsIn(root) {
		return "", fmt.Errorf("%w for the tests of %s at %s", ErrNoFile, s.Target, folder)
	}
	folder += string(filepath.Separator)
	if !slices.ContainsFunc(funcs, func(one swift.Func) bool { return isUnder(one.File, folder) }) {
		return "", fmt.Errorf("the config %w: no Swift file in %s has a test of %s", ErrFaults, folder, s.Target)
	}
	return folder, nil
}

// split is the tests of the config's own target, then those of the second.
func split(tests []Test) (own, second []Test) {
	for _, test := range tests {
		if test.Second {
			second = append(second, test)
		} else {
			own = append(own, test)
		}
	}
	return own, second
}

// asks puts in a run's config what each target is asked for. A Mac with no test to run is left out.
func (c *Config) asks(run map[string]any, looks []string, tests []Test) {
	own, second := split(tests)
	run["test"] = asked(c.target(Size{}), own)
	delete(run, secondKey)
	if second != nil {
		run[secondKey] = map[string]any{"scheme": c.Second.Scheme, "test": asked(c.Second.Target, second)}
	}
	sizes := c.sized(looks, func(size Size, one map[string]any) {
		if size.Platform == mac {
			one["test"] = asked(c.target(size), own)
		}
	})
	run["sizes"] = slices.DeleteFunc(sizes, func(one any) bool { return own == nil && one.(map[string]any)["platform"] == mac })
}

// keyOf is a test's path as the results have it. Each target can have a test of the same path, so the second's are marked.
func (t Test) keyOf(path string) string { return markedIf(t.Second, keyOf(path)) }

func markedIf(second bool, key string) string {
	if second {
		return secondKey + " " + key
	}
	return key
}

// readBoth reads what both targets left for one device in one look.
func readBoth(ctx context.Context, at Shot) (results, error) {
	all := results{}
	var faults []error
	for _, second := range []bool{false, true} {
		end := ""
		if second {
			end = ".second"
		}
		read, err := readResults(ctx, ShotIn(at.Device, at.Look)+end)
		faults = append(faults, err)
		for key, one := range read {
			all[markedIf(second, key)] = one
		}
	}
	return all, errors.Join(faults...)
}

// markedTests is some tests, each marked as the second target's or not.
func markedTests(tests []Test, second bool) []Test {
	for at := range tests {
		tests[at].Second = second
	}
	return tests
}

// isUnder is whether a file is in the second target's folder.
func isUnder(file, folder string) bool { return folder != "" && strings.HasPrefix(file, folder) }

// IsIn is whether the app has the target's folder. An app with no second target lacks nothing.
func (s *Second) IsIn(root string) bool {
	if s == nil {
		return true
	}
	info, err := os.Stat(filepath.Join(root, s.folder()))
	return err == nil && info.IsDir()
}

// IsIdle is whether a run asks a device for no test, as with a Mac when every test is in the second target.
func (r *Run) IsIdle(size Size) bool {
	own, second := split(r.Tests)
	return size.Platform == mac && own == nil && second != nil
}

// isPassedOver is whether a shot is one that only the second target takes, on a Mac, which never runs it.
func (r *Run) isPassedOver(shot Shot) bool {
	takes := slices.DeleteFunc(slices.Clone(r.Tests), func(test Test) bool { return test.Requirement != shot.Requirement || !test.Names(shot.Moment) })
	only := &Run{Tests: takes}
	return slices.ContainsFunc(r.Config.Sizes, func(size Size) bool { return size.Folder == shot.Device && only.IsIdle(size) })
}

// pathOf is a test's path, which starts with its target when that is the second.
func (r *Run) pathOf(test Test) string {
	if test.Second {
		return r.Config.Second.Target + "/" + test.Path
	}
	return test.Path
}
