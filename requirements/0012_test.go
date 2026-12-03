package requirements

import (
	"image"
	"image/color"
	"testing"
)

// fillConfig is an 800 by 600 size with the fill layout, whose screen is the capture's top 100 by 70.
const fillConfig = `{"tokens": "tokens.css", "background": {"token": "paper"},
"brand": {"bezel": "#000000", "ink": "#00FF00", "quiet": "#FF0000", "name": "APP"},
"sizes": [{"folder": "phone", "width": 800, "height": 600, "layout": "fill",
"capture": {"width": 100, "height": 200}, "screen": {"width": 100, "height": 70}}]}`

// rowsOf is the first and last row of the picture holding a pixel of this color above row end, or -1s.
func rowsOf(picture image.Image, want color.RGBA, end int) (first, last int) {
	first, last = -1, -1
	for y := 0; y < end; y++ {
		for x := picture.Bounds().Min.X; x < picture.Bounds().Max.X; x++ {
			if !isColor(picture, x, y, want) {
				continue
			}
			if first < 0 {
				first = y
			}
			last = y
		}
	}
	return first, last
}

// spanOf is how many pixels of a row, from its first of this color to its last, the color spans.
func spanOf(picture image.Image, y int, want color.RGBA) int {
	first, last := -1, -1
	for x := picture.Bounds().Min.X; x < picture.Bounds().Max.X; x++ {
		if !isColor(picture, x, y, want) {
			continue
		}
		if first < 0 {
			first = x
		}
		last = x
	}
	if last < 0 {
		return 0
	}
	return last - first + 1
}

func Test0012_1(t *testing.T) {
	t.Parallel()
	picture := composesDay(t, tokenApp(t), fillConfig)
	top, bottom := rowsOf(picture, bezelBlack, 600)
	sharesRow(t, picture, top)
	linesUp(t, picture, top)
	// The fill margin is a fortieth of the short side, so 15 rows stay under the device.
	if gap := 599 - bottom; gap < 12 || gap > 18 {
		t.Errorf("the bezel ends %d rows above the bottom, want one margin", gap)
	}
	if wide := spanOf(picture, (top+bottom)/2, bezelBlack); wide < 640 {
		t.Errorf("the bezel spans %d of 800 pixels across, want most of the width", wide)
	}
}

// firstColumn is the first column holding a pixel of this color above row end, or -1.
func firstColumn(picture image.Image, want color.RGBA, end int) int {
	for x := picture.Bounds().Min.X; x < picture.Bounds().Max.X; x++ {
		for y := 0; y < end; y++ {
			if isColor(picture, x, y, want) {
				return x
			}
		}
	}
	return -1
}

// linesUp fails the test unless the row above row end starts at the device's left edge.
func linesUp(t *testing.T, picture image.Image, end int) {
	t.Helper()
	row, device := firstColumn(picture, color.RGBA{R: 255}, end), firstColumn(picture, bezelBlack, 600)
	if row-device > 4 || device-row > 4 {
		t.Errorf("the row starts at column %d and the device at %d, want them lined up", row, device)
	}
}

// sharesRow fails the test unless the red name and the green headline above row end overlap in height.
func sharesRow(t *testing.T, picture image.Image, end int) {
	t.Helper()
	inkTop, inkEnd := rowsOf(picture, inkGreen, end)
	nameTop, nameEnd := rowsOf(picture, color.RGBA{R: 255}, end)
	if min(inkEnd, nameEnd) < max(inkTop, nameTop, 0) {
		t.Errorf("the name spans rows %d to %d and the headline %d to %d, want one row", nameTop, nameEnd, inkTop, inkEnd)
	}
}
