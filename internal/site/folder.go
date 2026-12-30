package site

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	root, head string
	// before are the pictures an earlier build put there.
	before []string
	// ours says that an earlier build put its files there too.
	ours bool
}

// openFolder reads what an earlier build left in the folder.
func openFolder(c *config.Config, root string) *folder {
	f := &folder{root: root, head: fmt.Sprintf("Written by journey from %s. Edit that file.", c.Path)}
	// With no list, no earlier build was here.
	body, _ := os.ReadFile(filepath.Join(root, list))
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if f.ours = lines[0] == f.head; f.ours {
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
		each(places, func(one place) error { return copyFile(filepath.Join(work, one.path), filepath.Join(f.root, one.path)) }),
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

// save makes one picture of the map: the app's own as it is, or a small one.
func (p place) save(ctx context.Context, c *config.Config, root string) error {
	from, to := c.Picture(p.device, p.screen), filepath.Join(root, p.path)
	if p.scale == "large" {
		return copyFile(from, to)
	}
	return picture.Shrink(ctx, from, to, widths[p.frame].small, 82)
}

func (f *folder) listed(places []place) string {
	lines := []string{f.head}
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

func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	target, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)
	return errors.Join(err, target.Close())
}
