// Package picture measures an app's pictures and saves smaller ones. It shrinks with sips, which every Mac has.
package picture

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // reads the size of a saved picture
	_ "image/png"  // reads the size of a capture
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// Size is how many pixels wide and high a picture is.
type Size struct{ Width, Height int }

// Measure is a picture's size.
func Measure(path string) (Size, error) {
	file, err := os.Open(path)
	if err != nil {
		return Size{}, fmt.Errorf("no picture at %s", path)
	}
	defer file.Close()
	told, _, err := image.DecodeConfig(file)
	if err != nil {
		return Size{}, fmt.Errorf("reading the picture %s: %w", path, err)
	}
	return Size{told.Width, told.Height}, nil
}

// Shrink saves a JPG of that quality, no wider than width or than it was.
func Shrink(ctx context.Context, from, to string, width, quality int) error {
	size, err := Measure(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return sips(ctx, from, to, "-s", "format", "jpeg", "-s", "formatOptions", strconv.Itoa(quality),
		"--resampleWidth", strconv.Itoa(min(width, size.Width)))
}

// Save keeps a capture as a JPG no wider than width, after a cut to the window it was taken in, if any.
func Save(ctx context.Context, capture, to string, width int, crop []int) error {
	if crop != nil {
		folder, err := os.MkdirTemp("", "journey-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(folder)
		cut := filepath.Join(folder, "cut.png")
		// The window fills the top left corner, but sips takes an offset of 0 0 for the middle.
		// One pixel to the right is the nearest it can cut, which loses the window's left edge.
		if err := sips(ctx, capture, cut, "--cropToHeightWidth", strconv.Itoa(crop[1]), strconv.Itoa(crop[0]), "--cropOffset", "0", "1"); err != nil {
			return err
		}
		capture = cut
	}
	return Shrink(ctx, capture, to, width, 70)
}

func sips(ctx context.Context, from, to string, options ...string) error {
	out, err := exec.CommandContext(ctx, "sips", append(options, from, "--out", to)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("sips could not save %s: %w: %s", from, err, out)
	}
	return nil
}
