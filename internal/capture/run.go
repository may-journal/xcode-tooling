package capture

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Run takes the pictures of some tests, on every device the config names.
type Run struct {
	Config *Config
	// Tests are nil for the capture test that the config names, which can leave numbered pictures.
	Tests []Test
	// Looks are light or dark, or both.
	Looks []string
	// Out is the folder for the pictures and their list.
	Out string
	// ByLook gives each look a folder of its own.
	ByLook bool
	// Made is a folder that the app keeps in git and a run writes, so a file in it changes no picture. It can be blank.
	Made string
}

// Shot is one moment on one device in one look. A numbered picture has its number for a moment, and no requirement.
type Shot struct {
	Requirement string `json:"requirement"`
	Moment      string `json:"moment"`
	Device      string `json:"device"`
	Look        string `json:"look"`
}

// Name is what the shot's files are called.
func (s Shot) Name() string { return strings.TrimPrefix(s.Requirement+"-"+s.Moment, "-") }

func (s Shot) String() string {
	return fmt.Sprintf("%s has no picture of %s on %s, in %s", cmp.Or(s.Requirement, "the release"), s.Moment, s.Device, s.Look)
}

// Picture is a shot that was taken.
type Picture struct {
	Shot
	Commit string `json:"commit"`
	// Picture and Places are files in the list's folder. Places says where each named part is.
	Picture string `json:"picture"`
	Places  string `json:"places,omitempty"`
	raw     string
}

// List is what a run took, and what a test named that never arrived.
type List struct {
	Captures []Picture `json:"captures"`
	Missing  []Shot    `json:"missing"`
	// Absent are the ones that another device took, and that no test here reached. Each one here passed, or a Mac has none.
	Absent []Shot `json:"absent"`
	// NeverMatched are the paths of the tests that no device ran, though the run asked for them. One of the second target
	// starts with its name.
	NeverMatched []string `json:"neverMatched"`
}

// Has is whether the run took a shot.
func (l *List) Has(shot Shot) bool {
	return slices.ContainsFunc(l.Captures, func(one Picture) bool { return one.Shot == shot })
}

// Only drops each picture that is not one of these shots, such as another moment of the same test.
func (l *List) Only(shots []Shot) {
	l.Captures = slices.DeleteFunc(l.Captures, func(one Picture) bool { return !slices.Contains(shots, one.Shot) })
}

// Take runs the tests, then lists what arrived and which wanted shots did not. None wanted means each moment that a
// test names or a device took, and only a run that never started has no list.
func (r *Run) Take(ctx context.Context, wanted []Shot) (*List, error) {
	commit, err := commitOf(ctx, r.Made)
	if err != nil {
		return nil, err
	}
	failed := r.shoot(ctx)
	if neverRan(failed) {
		return nil, failed
	}
	list, err := r.arrived(commit)
	if err != nil {
		return nil, err
	}
	if wanted == nil {
		wanted = r.everywhere(list)
	}
	return list, errors.Join(failed, r.judge(ctx, list, wanted))
}

func neverRan(err error) bool {
	var script *ScriptError
	return err != nil && (!errors.As(err, &script) || script.Refused())
}

// everywhere is every moment that a test names in plain text or a device took, on each device in each look.
func (r *Run) everywhere(list *List) []Shot {
	var named []Shot
	for _, one := range list.Captures {
		named = append(named, Shot{Requirement: one.Requirement, Moment: one.Moment})
	}
	for _, test := range r.Tests {
		for _, moment := range test.Moments {
			named = append(named, Shot{Requirement: test.Requirement, Moment: moment})
		}
	}
	slices.SortFunc(named, func(a, b Shot) int { return strings.Compare(a.Name(), b.Name()) })
	all := []Shot{}
	for _, one := range slices.Compact(named) {
		all = append(all, EachPlace(r.Config, r.Looks, one.Requirement, one.Moment)...)
	}
	return all
}

// EachPlace is one moment on every device in each look. A device with a look of its own has that one alone.
func EachPlace(c *Config, looks []string, requirement, moment string) []Shot {
	var all []Shot
	for _, size := range c.Sizes {
		for _, look := range size.looks(looks) {
			all = append(all, Shot{requirement, moment, size.Folder, look})
		}
	}
	return all
}

// built is what a build leaves in the app, which is no change to it.
var built = []string{":(exclude).build", ":(exclude).derivedData-screenshots"}

// commitOf is the commit the app is at. It ends in -dirty when a file has changed since, or git has not seen one.
func commitOf(ctx context.Context, made string) (string, error) {
	commit, err := gitSays(ctx, "rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("the app has no git commit to list its pictures by: %w", err)
	}
	changed, err := gitSays(ctx, slices.Concat([]string{"status", "--porcelain", "--untracked-files=normal", "--"}, built, without(made))...)
	if changed != "" {
		commit += "-dirty"
	}
	return commit, err
}

// without leaves a folder of the app out of what git says. One outside the app has no part in it.
func without(folder string) []string {
	if folder == "" || !filepath.IsLocal(folder) {
		return nil
	}
	return []string{":(exclude,literal)" + folder}
}

func gitSays(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	return strings.TrimSpace(string(out)), err
}

var (
	// named is a picture's file, by its requirement and its moment.
	named = regexp.MustCompile(`^(\d{4}\.\d+)-(.+)\.png$`)
	// numbered is one with a number alone, where nothing stands for the requirement.
	numbered = regexp.MustCompile(`^()(\d+)\.png$`)
)

// partsOf are the requirement and the moment in a picture's name, or nothing. A number counts in the config's own test.
func (r *Run) partsOf(name string) []string {
	if found := named.FindStringSubmatch(name); found != nil || r.Tests != nil {
		return found
	}
	return numbered.FindStringSubmatch(name)
}

func (r *Run) arrived(commit string) (*List, error) {
	list := &List{Captures: []Picture{}, Missing: []Shot{}, Absent: []Shot{}, NeverMatched: []string{}}
	for _, at := range EachPlace(r.Config, r.Looks, "", "") {
		files, err := filesIn(filepath.Join(RawFolder, ShotIn(at.Device, at.Look)))
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			if found := r.partsOf(filepath.Base(file)); found != nil {
				at.Requirement, at.Moment = found[1], found[2]
				list.Captures = append(list.Captures, r.pictureOf(at, file, commit))
			}
		}
	}
	return list, nil
}

// filesIn is every file in a folder, or none when it is not there.
func filesIn(folder string) ([]string, error) {
	files, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	paths := make([]string, len(files))
	for at, file := range files {
		paths[at] = filepath.Join(folder, file.Name())
	}
	return paths, nil
}

func (r *Run) pictureOf(shot Shot, raw, commit string) Picture {
	one := Picture{Shot: shot, Commit: commit, raw: raw}
	one.Picture = path.Join(r.folderOf(shot), filepath.Base(raw))
	if _, err := os.Stat(placesOf(raw)); err == nil {
		one.Places = placesOf(one.Picture)
	}
	return one
}
