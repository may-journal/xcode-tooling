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
	// storeLook is the look of the App Store pictures.
	storeLook = "light"
	// quality is that of a saved picture, high enough for the App Store.
	quality = 90
)

// Frame puts each store feature under its headline in the app's brand, and saves it as a JPG beside the release file.
// The work folder keeps the frames as PNG, so a small change between two runs leaves a file as it was.
func (f *File) Frame(ctx context.Context, c *capture.Config, work string) (int, error) {
	names, lines := f.frames()
	if err := compose(ctx, c, work, names, lines); err != nil {
		return 0, err
	}
	for _, size := range c.Sizes {
		if err := f.save(ctx, size, work, names); err != nil {
			return 0, err
		}
	}
	return len(names) * len(c.Sizes), nil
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

func compose(ctx context.Context, c *capture.Config, work string, names, lines []string) error {
	if names == nil {
		return nil
	}
	config, frames := filepath.Join(work, "frames.json"), filepath.Join(work, "frames.tsv")
	if err := capture.WriteJSON(config, c.ForFrames(storeLook, names)); err != nil {
		return err
	}
	if err := os.WriteFile(frames, []byte(strings.Join(lines, "")), 0o644); err != nil {
		return err
	}
	return capture.Script(ctx, "screenshots-compose.sh", nil, config, frames, capture.RawFolder, filepath.Join(work, "framed"))
}

var framed = regexp.MustCompile(`^\d{2,}-\d{4}\.\d+-.+\.jpg$`)

// save writes a device's pictures, and takes out each one the release no longer shows.
func (f *File) save(ctx context.Context, size capture.Size, work string, names []string) error {
	folder := filepath.Join(f.Pictures(), size.Folder)
	isOld := func(name string) bool {
		return framed.MatchString(name) && !slices.Contains(names, strings.TrimSuffix(name, ".jpg"))
	}
	if err := capture.Drop(folder, isOld); err != nil {
		return err
	}
	for _, name := range names {
		from := filepath.Join(work, "framed", capture.ShotIn(size.Folder, storeLook), name+".png")
		if err := picture.Replace(ctx, from, filepath.Join(folder, name+".jpg"), size.Width, quality); err != nil {
			return err
		}
	}
	return nil
}
