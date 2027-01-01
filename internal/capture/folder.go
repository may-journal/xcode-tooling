package capture

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	listFile   = "captures.json"
	ignoreFile = ".gitignore"
	// ignoresAll is what a run writes in the ignore file of its folder, so git adds nothing there.
	ignoresAll = "*\n"
)

var (
	// kept is a picture or its places, by its path in a run's folder.
	kept = regexp.MustCompile(`^((light|dark)/)?[^/]+/(\d{4}\.\d+-[^/]+|\d+)\.(png|json)$`)
	// alsoKept is each other file there, and the one that Finder leaves in a folder it shows.
	alsoKept = regexp.MustCompile(`^(captures\.json|\.gitignore|frames/frames\.(json|tsv)|frames/framed/[^/]+/[^/]+\.png|(.+/)?\.DS_Store)$`)
)

// Foreign names a file that no run left in a folder, or nothing when the folder is free for a run. A folder with
// files is a run's own only with the ignore file that a run starts with.
func Foreign(folder string) (string, error) {
	names, err := namesIn(folder)
	if err != nil || len(names) == 0 {
		return "", err
	}
	isForeign := func(name string) bool { return !kept.MatchString(name) && !alsoKept.MatchString(name) }
	if at := slices.IndexFunc(names, isForeign); at >= 0 {
		return filepath.Join(folder, names[at]), nil
	}
	return unmarked(folder, names[0])
}

// unmarked names the ignore file that no run wrote, or the first file when there is none.
func unmarked(folder, first string) (string, error) {
	body, err := os.ReadFile(filepath.Join(folder, ignoreFile))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return filepath.Join(folder, first), nil
	case string(body) == ignoresAll:
		return "", nil
	}
	return filepath.Join(folder, ignoreFile), err
}

// namesIn is every file under a folder, by its path there, or none when the folder is missing.
func namesIn(folder string) ([]string, error) {
	var names []string
	err := fs.WalkDir(os.DirFS(folder), ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			names = append(names, name)
		}
		return err
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return names, err
}

// Save puts the pictures and their list in the run's folder, which git ignores, in place of the last run's. A device
// that has no picture this time keeps its last ones, each listed with the commit it shows.
func (r *Run) Save(list *List) error {
	if err := r.ignore(); err != nil {
		return err
	}
	whole := &List{Captures: slices.Concat(list.Captures, r.older(list)), Missing: list.Missing, Absent: list.Absent,
		NeverMatched: list.NeverMatched}
	if err := r.clear(whole.Captures); err != nil {
		return err
	}
	for _, one := range list.Captures {
		if err := r.keep(one); err != nil {
			return err
		}
	}
	return WriteJSON(filepath.Join(r.Out, listFile), whole)
}

// ignore keeps the folder out of git, from before its first picture.
func (r *Run) ignore() error {
	if err := os.MkdirAll(r.Out, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.Out, ignoreFile), []byte(ignoresAll), 0o644)
}

// older is the last run's pictures of each place that has none in this list. A folder with no list has none.
func (r *Run) older(list *List) []Picture {
	var last List
	if err := ReadJSON(filepath.Join(r.Out, listFile), &last); err != nil {
		return nil
	}
	places := EachPlace(r.Config, r.Looks, "", "")
	return slices.DeleteFunc(last.Captures, func(old Picture) bool {
		isThere := func(one Picture) bool { return one.place() == old.place() }
		return !slices.Contains(places, old.place()) || slices.Contains(list.Absent, old.Shot) || slices.ContainsFunc(list.Captures, isThere)
	})
}

// place is where a shot was taken, with no moment.
func (s Shot) place() Shot { return Shot{Device: s.Device, Look: s.Look} }

// clear takes out each picture of the last run, with its places, that is not one of these.
func (r *Run) clear(stay []Picture) error {
	names, err := namesIn(r.Out)
	if err != nil {
		return err
	}
	old := slices.DeleteFunc(names, func(name string) bool {
		isIt := func(one Picture) bool { return one.Picture == name || one.Places == name }
		return !kept.MatchString(name) || slices.ContainsFunc(stay, isIt)
	})
	for _, name := range old {
		if err := os.Remove(filepath.Join(r.Out, name)); err != nil {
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

func placesOf(picture string) string { return strings.TrimSuffix(picture, ".png") + ".json" }

// folderOf is a shot's folder, from the list's.
func (r *Run) folderOf(shot Shot) string {
	if r.ByLook {
		return path.Join(shot.Look, shot.Device)
	}
	return shot.Device
}
