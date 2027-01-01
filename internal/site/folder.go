package site

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

// list is the file that names every picture a build put in the folder, so the next one knows them as its own.
const list = "journey-pictures.txt"

// ErrOwnFile is a file of the site's own where one of the map would go.
var ErrOwnFile = errors.New("name an empty folder")

// folder is where the map goes. It can hold other files, which stay as they are.
type folder struct {
	root string
	// before are the pictures an earlier build put there.
	before []string
	// ours says that an earlier build put its files there too.
	ours bool
}

// signed starts the list of every build, whatever release of this wrote it.
const signed = "Written by journey"

// openFolder reads what an earlier build left in the folder.
func openFolder(root string) *folder {
	f := &folder{root: root}
	// With no list, no earlier build was here.
	body, _ := os.ReadFile(filepath.Join(root, list))
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if f.ours = strings.HasPrefix(lines[0], signed); f.ours {
		f.before = lines[1:]
	}
	return f
}

// clash stops on a file of the site's own where one of the map would go.
func (f *folder) clash(places []place, files map[string][]byte) error {
	var asked []string
	if !f.ours {
		asked = append(slices.Sorted(maps.Keys(files)), list)
	}
	for _, one := range places {
		if !slices.Contains(f.before, one.path) {
			asked = append(asked, one.path)
		}
	}
	own := slices.DeleteFunc(asked, func(name string) bool {
		_, err := os.Stat(filepath.Join(f.root, name))
		return err != nil
	})
	if len(own) > 0 {
		return fmt.Errorf("%s already has its own %s; %w", f.root, strings.Join(own, ", "), ErrOwnFile)
	}
	return nil
}

// fill puts the map in the folder. The pictures are all made somewhere else first, so one that fails changes nothing.
func (f *folder) fill(ctx context.Context, c *config.Config, places []place, files map[string][]byte) error {
	work, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := each(places, func(one place) error { return one.save(ctx, c, work) }); err != nil {
		return err
	}
	// The list goes first, so the next build knows the pictures as its own whatever happens to this one.
	if err := f.write(list, []byte(f.listed(places))); err != nil {
		return err
	}
	return errors.Join(
		each(places, func(one place) error {
			return picture.Copy(filepath.Join(work, one.path), filepath.Join(f.root, one.path))
		}),
		each(slices.Sorted(maps.Keys(files)), func(name string) error { return f.write(name, files[name]) }),
		f.clear(places),
	)
}

// each does something with every item, and stops at the first that fails.
func each[T any](items []T, do func(T) error) error {
	for _, item := range items {
		if err := do(item); err != nil {
			return err
		}
	}
	return nil
}

// save makes one picture of the map: the app's own, or a small one.
func (p place) save(ctx context.Context, c *config.Config, root string) error {
	to, width := filepath.Join(root, p.path), widths[p.frame].small
	if p.scale == "large" {
		return bare(to, picture.Copy(c.Picture(p.device, p.screen), to))
	}
	return bare(to, picture.Shrink(ctx, c.Picture(p.device, p.screen), to, width, 82))
}

// bare takes the note out of a copy that a reader gets, once it is made. The map's links say all that anyone needs.
func bare(path string, err error) error {
	if err != nil {
		return err
	}
	return picture.Annotate(path, "")
}

func (f *folder) listed(places []place) string {
	lines := []string{signed + " from the app's requirement docs and tests."}
	for _, one := range places {
		lines = append(lines, one.path)
	}
	return strings.Join(lines, "\n") + "\n"
}

// clear takes away the pictures of a screen that has left the journey.
func (f *folder) clear(places []place) error {
	gone := slices.DeleteFunc(slices.Clone(f.before), func(path string) bool {
		return slices.ContainsFunc(places, func(one place) bool { return one.path == path })
	})
	return each(gone, func(path string) error {
		if err := os.Remove(filepath.Join(f.root, path)); !os.IsNotExist(err) {
			return err
		}
		return nil
	})
}

func (f *folder) write(name string, body []byte) error {
	if err := os.MkdirAll(f.root, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.root, name), body, 0o644)
}
