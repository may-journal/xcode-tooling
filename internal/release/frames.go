package release

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/capture"
	"github.com/may-journal/xcode-tooling/internal/picture"
)

const (
	// storeLook is the look of the App Store pictures, but for a device with a look of its own.
	storeLook = "light"
	// quality is that of a saved picture, high enough for the App Store.
	quality = 90
)

// Frame puts each store feature under its headline in the app's brand, and saves it as a JPG beside the release file.
// The work folder keeps the frames as PNG, so a small change between two runs leaves a file as it was.
func (f *File) Frame(ctx context.Context, c *capture.Config, work string, absent []capture.Shot) (int, error) {
	names, lines := f.frames()
	if err := compose(ctx, c, work, names, lines, absent); err != nil {
		return 0, err
	}
	shows := map[string][]string{}
	for _, size := range c.Sizes {
		shows[size.Folder] = shown(size, names, absent)
	}
	if err := f.clear(shows); err != nil {
		return 0, err
	}
	return f.saveAll(ctx, c, work, shows)
}

// saveAll writes every device's pictures, and counts them.
func (f *File) saveAll(ctx context.Context, c *capture.Config, work string, shows map[string][]string) (int, error) {
	count := 0
	for _, size := range c.Sizes {
		if err := f.save(ctx, size, work, shows[size.Folder]); err != nil {
			return 0, err
		}
		count += len(shows[size.Folder])
	}
	return count, nil
}

// shown is the names of the frames that a device has, without each one that its test says is not there.
func shown(size capture.Size, names []string, absent []capture.Shot) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return slices.ContainsFunc(absent, func(shot capture.Shot) bool {
			_, feature, _ := strings.Cut(name, "-")
			return shot.Device == size.Folder && shot.Look == size.LookOf(storeLook) && shot.Name() == feature
		})
	})
}

// frames are the store features' file names, and what the compose tool reads of each.
func (f *File) frames() (names, lines []string) {
	for _, feature := range f.Features {
		if feature.inStore() {
			name := fmt.Sprintf("%02d-%s", len(names)+1, feature.name())
			names = append(names, name)
			lines = append(lines, feature.name()+"\t"+name+"\t"+feature.Headline+"\n")
		}
	}
	return names, lines
}

func compose(ctx context.Context, c *capture.Config, work string, names, lines []string, absent []capture.Shot) error {
	if names == nil {
		return nil
	}
	config, frames := filepath.Join(work, "frames.json"), filepath.Join(work, "frames.tsv")
	if err := capture.WriteJSON(config, c.ForFrames(storeLook, names, absent)); err != nil {
		return err
	}
	if err := os.WriteFile(frames, []byte(strings.Join(lines, "")), 0o644); err != nil {
		return err
	}
	return capture.Script(ctx, "screenshots-compose.sh", nil, config, frames, capture.RawFolder, filepath.Join(work, "framed"))
}

var framed = regexp.MustCompile(`^\d{2,}-\d{4}\.\d+-.+\.jpg$`)

// clear takes out each picture that the release no longer shows, and all of a device that is no longer in the store.
func (f *File) clear(shows map[string][]string) error {
	files, err := filepath.Glob(filepath.Join(literal.Replace(f.Pictures()), "*", "*.jpg"))
	if err != nil {
		return err
	}
	old := slices.DeleteFunc(files, func(file string) bool {
		names, name := shows[filepath.Base(filepath.Dir(file))], filepath.Base(file)
		return !framed.MatchString(name) || slices.Contains(names, strings.TrimSuffix(name, ".jpg"))
	})
	for _, file := range old {
		if err := os.Remove(file); err != nil {
			return err
		}
	}
	return nil
}

// literal keeps a mark in a path from being part of a pattern.
var literal = strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`)

// save writes a device's pictures.
func (f *File) save(ctx context.Context, size capture.Size, work string, names []string) error {
	folder := filepath.Join(f.Pictures(), size.Folder)
	for _, name := range names {
		from := filepath.Join(work, "framed", capture.ShotIn(size.Folder, size.LookOf(storeLook)), name+".png")
		if err := picture.Replace(ctx, from, filepath.Join(folder, name+".jpg"), size.Width, quality); err != nil {
			return err
		}
	}
	return nil
}
