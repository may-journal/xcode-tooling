package picture

import (
	"bytes"
	"context"
	"image"
	"os"
	"path/filepath"
)

const (
	// seen is how far a color must move, out of 255, before a reader could see it.
	seen = 12
	// keptBelow is the share of pixels that two runs of one screen can differ by, as with a blinking cursor.
	keptBelow = 0.0002
)

// Replace saves a picture as a JPG no wider than width, and leaves the old file alone when it shows the same.
func Replace(ctx context.Context, from, to string, width, quality int) error {
	folder, err := os.MkdirTemp("", "picture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	fresh := filepath.Join(folder, "fresh.jpg")
	if err := Shrink(ctx, from, fresh, width, quality); err != nil {
		return err
	}
	if Same(fresh, to) {
		return nil
	}
	return Copy(fresh, to)
}

// Copy copies a file, and makes its folder.
func Copy(from, to string) error {
	body, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return write(to, body)
}

// write saves a file, and makes its folder.
func write(to string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, body, 0o644)
}

// Keep saves a picture over an old one, and says whether the file changed. An old one that shows the same stays as it
// is, but for its note.
func Keep(from, to string) (bool, error) {
	body, err := os.ReadFile(from)
	if err != nil {
		return false, err
	}
	// With no old picture, there is nothing to keep.
	old, _ := os.ReadFile(to)
	if Same(from, to) {
		if body, err = withNote(old, Note(body)); err != nil || bytes.Equal(old, body) {
			return false, err
		}
	}
	return true, write(to, body)
}

// Same is whether two picture files look alike. One that can't be read looks like no other.
func Same(one, other string) bool {
	a, b := decode(one), decode(other)
	if a == nil || b == nil || a.Bounds() != b.Bounds() {
		return false
	}
	return float64(changed(a, b)) < keptBelow*float64(a.Bounds().Dx()*a.Bounds().Dy())
}

// changed is how many pixels a reader could see change.
func changed(a, b image.Image) int {
	count := 0
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if differs(a, b, x, y) {
				count++
			}
		}
	}
	return count
}

func decode(path string) image.Image {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	read, _, err := image.Decode(file)
	if err != nil {
		return nil
	}
	return read
}

func differs(a, b image.Image, x, y int) bool {
	red, green, blue, _ := a.At(x, y).RGBA()
	otherRed, otherGreen, otherBlue, _ := b.At(x, y).RGBA()
	return apart(red, otherRed) || apart(green, otherGreen) || apart(blue, otherBlue)
}

func apart(one, other uint32) bool {
	return max(one, other)-min(one, other) >= seen<<8
}
