package capture

import (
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
	Tests  []Test
	// Looks are light or dark, or both.
	Looks []string
	// Out is the folder for the pictures and their list.
	Out string
	// ByLook gives each look a folder of its own.
	ByLook bool
}

// Shot is one moment on one device in one look.
type Shot struct {
	Requirement string `json:"requirement"`
	Moment      string `json:"moment"`
	Device      string `json:"device"`
	Look        string `json:"look"`
}

// Name is what the shot's files are called.
func (s Shot) Name() string { return s.Requirement + "-" + s.Moment }

func (s Shot) String() string {
	return fmt.Sprintf("%s has no picture of %s on %s, in %s", s.Requirement, s.Moment, s.Device, s.Look)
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
}

// Has is whether the run took a shot.
func (l *List) Has(shot Shot) bool {
	return slices.ContainsFunc(l.Captures, func(one Picture) bool { return one.Shot == shot })
}

// Only drops each picture that is not one of these shots, such as another moment of the same test.
func (l *List) Only(shots []Shot) {
	l.Captures = slices.DeleteFunc(l.Captures, func(one Picture) bool { return !slices.Contains(shots, one.Shot) })
}

// Take runs the tests, then lists what arrived, with each wanted shot that did not. A failed run still has a list,
// unless it never started.
func (r *Run) Take(ctx context.Context, wanted []Shot) (*List, error) {
	commit, err := commitOf(ctx)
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
	list.Missing = slices.DeleteFunc(slices.Clone(wanted), list.Has)
	return list, failed
}

func neverRan(err error) bool {
	var script *ScriptError
	return err != nil && (!errors.As(err, &script) || script.Refused())
}

// Wanted is every moment the tests name in plain text, on each device in each look.
func (r *Run) Wanted() []Shot {
	var named []Shot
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

// EachPlace is one moment on every device in each look.
func EachPlace(c *Config, looks []string, requirement, moment string) []Shot {
	var all []Shot
	for _, size := range c.Sizes {
		for _, look := range looks {
			all = append(all, Shot{requirement, moment, size.Folder, look})
		}
	}
	return all
}

// commitOf is the commit the app is at, with -dirty after it when a file in it has changed since.
func commitOf(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "describe", "--always", "--dirty", "--abbrev=40", "--exclude=*").Output()
	if err != nil {
		return "", fmt.Errorf("the app has no git commit to list its pictures by: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// named is a picture's file, by its requirement and its moment. A numbered frame has neither.
var named = regexp.MustCompile(`^(\d{4}\.\d+)-(.+)\.png$`)

func (r *Run) arrived(commit string) (*List, error) {
	list := &List{Captures: []Picture{}}
	for _, at := range EachPlace(r.Config, r.Looks, "", "") {
		files, err := filesIn(filepath.Join(RawFolder, ShotIn(at.Device, at.Look)))
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			if found := named.FindStringSubmatch(filepath.Base(file)); found != nil {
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
	one.Picture = path.Join(r.place(shot), filepath.Base(raw))
	if _, err := os.Stat(placesOf(raw)); err == nil {
		one.Places = placesOf(one.Picture)
	}
	return one
}

func placesOf(picture string) string { return strings.TrimSuffix(picture, ".png") + ".json" }

// place is a shot's folder, from the list's.
func (r *Run) place(shot Shot) string {
	if r.ByLook {
		return path.Join(shot.Look, shot.Device)
	}
	return shot.Device
}

// Save puts the pictures and their list in the run's folder, which git ignores, in place of the last run's.
func (r *Run) Save(list *List) error {
	if err := r.clear(); err != nil {
		return err
	}
	for _, one := range list.Captures {
		if err := r.keep(one); err != nil {
			return err
		}
	}
	if err := WriteJSON(filepath.Join(r.Out, "captures.json"), list); err != nil {
		return err
	}
	return r.ignore()
}

// ignore keeps the folder out of git, unless it says for itself what git ignores.
func (r *Run) ignore() error {
	path := filepath.Join(r.Out, ".gitignore")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte("*\n"), 0o644)
}

var kept = regexp.MustCompile(`^\d{4}\.\d+-.+\.(png|json)$`)

// clear takes out the pictures and places of the last run, and nothing else.
func (r *Run) clear() error {
	for _, at := range EachPlace(r.Config, r.Looks, "", "") {
		if err := Drop(filepath.Join(r.Out, r.place(at)), kept.MatchString); err != nil {
			return err
		}
	}
	return nil
}

// Drop deletes each file in a folder whose name is one to drop.
func Drop(folder string, isOld func(string) bool) error {
	files, err := filesIn(folder)
	if err != nil {
		return err
	}
	for _, file := range files {
		if !isOld(filepath.Base(file)) {
			continue
		}
		if err := os.Remove(file); err != nil {
			return err
		}
	}
	return nil
}

// keep copies a picture with its places. One that shows more than the app's window is cut to it.
func (r *Run) keep(one Picture) error {
	size := r.Config.Sizes[slices.IndexFunc(r.Config.Sizes, func(size Size) bool { return size.Folder == one.Device })]
	to := filepath.Join(r.Out, one.Picture)
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	by, err := cut(one.raw, to, size.Screen)
	if err != nil || one.Places == "" {
		return err
	}
	return movePlaces(placesOf(one.raw), filepath.Join(r.Out, one.Places), by)
}
