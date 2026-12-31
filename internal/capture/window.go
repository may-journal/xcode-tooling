package capture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
)

// shares are how much of a picture's width and height its app's window fills.
type shares struct{ across, down float64 }

var whole = shares{1, 1}

// cut saves the top left corner of a picture that the app's window fills, or all of it.
func cut(from, to string, window *Pixels) (shares, error) {
	if window == nil {
		return whole, copyFile(from, to)
	}
	shot, err := decode(from)
	if err != nil {
		return whole, err
	}
	all := shot.Bounds()
	corner := image.Rect(0, 0, window.Width, window.Height).Add(all.Min).Intersect(all)
	if corner.Empty() || corner == all {
		return whole, copyFile(from, to)
	}
	shown := image.NewNRGBA(image.Rect(0, 0, corner.Dx(), corner.Dy()))
	draw.Draw(shown, shown.Bounds(), shot, corner.Min, draw.Src)
	return shares{share(corner.Dx(), all.Dx()), share(corner.Dy(), all.Dy())}, encode(to, shown)
}

func share(part, all int) float64 { return float64(part) / float64(all) }

func decode(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	shot, err := png.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("reading the picture %s: %w", path, err)
	}
	return shot, nil
}

func encode(path string, shot image.Image) error {
	var body bytes.Buffer
	if err := png.Encode(&body, shot); err != nil {
		return err
	}
	return os.WriteFile(path, body.Bytes(), 0o644)
}

func copyFile(from, to string) error {
	body, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, body, 0o644)
}

// movePlaces saves where each part is as a share of the cut picture, and keeps all else the test said.
func movePlaces(from, to string, by shares) error {
	if by == whole {
		return copyFile(from, to)
	}
	var told map[string]any
	if err := ReadJSON(from, &told); err != nil {
		return err
	}
	parts, _ := told["parts"].([]any)
	for _, part := range parts {
		sides, _ := part.(map[string]any)
		widen(sides, "x", by.across)
		widen(sides, "width", by.across)
		widen(sides, "y", by.down)
		widen(sides, "height", by.down)
	}
	return WriteJSON(to, told)
}

// widen makes a side a share of the cut picture. Anything but a number stays as it was.
func widen(sides map[string]any, side string, by float64) {
	number, _ := sides[side].(json.Number)
	if was, err := number.Float64(); err == nil {
		sides[side] = was / by
	}
}
