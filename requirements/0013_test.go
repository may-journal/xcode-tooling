package requirements

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var (
	keyBlue  = color.RGBA{B: 255}
	caretRed = color.RGBA{R: 255}
)

// bleedConfig is a size under a bleed brand with a black bezel, green ink and these other keys.
// Its 100 by 200 screen gives a device taller than the room under the headline.
func bleedConfig(brand string, wide, tall int) string {
	return fmt.Sprintf(`{"tokens": "tokens.css", "background": {"token": "paper"},
"brand": {"layout": "bleed", "bezel": "#000000", "ink": "#00FF00"%s},
"sizes": [{"folder": "phone", "width": %d, "height": %d,
"capture": {"width": 100, "height": 200}, "screen": {"width": 100, "height": 200}}]}`, brand, wide, tall)
}

// bleedSet composes these frames under a bleed brand with these other keys, and fails the test on an error.
func bleedSet(t *testing.T, root, brand string, env []string, frames ...string) {
	t.Helper()
	out, code := composesFrames(t, root, bleedConfig(brand, 400, 700), env, frames...)
	sees(t, out, code, 0)
}

// columnsOf is the first and last column of the picture holding a pixel of this color above row end, or -1s.
func columnsOf(picture image.Image, want color.RGBA, end int) (first, last int) {
	first, last = -1, -1
	for x := picture.Bounds().Min.X; x < picture.Bounds().Max.X; x++ {
		for y := 0; y < end; y++ {
			if isColor(picture, x, y, want) {
				if first < 0 {
					first = x
				}
				last = x
				break
			}
		}
	}
	return first, last
}

func Test0013_1(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	bleedSet(t, root, "", nil, "1\t01-day\tSay it.")
	picture := readsFrame(t, root, "01-day")
	top, _ := rowsOf(picture, bezelBlack, 700)
	left, _ := columnsOf(picture, inkGreen, top)
	first, _ := rowsOf(picture, inkGreen, top)
	// The bleed margin is a twentieth of the short side: 20 pixels.
	within(t, "the headline's first column", left, 16, 32)
	within(t, "the headline's first row", first, 16, top/2)
	within(t, "the bezel's width at its middle", spanOf(picture, (top+700)/2, bezelBlack), 326, 346)
	within(t, "the bezel's width in the bottom row", spanOf(picture, 699, bezelBlack), 326, 400)
}

// within fails the test unless got is from low to high.
func within(t *testing.T, what string, got, low, high int) {
	t.Helper()
	if got < low || got > high {
		t.Errorf("%s is %d, want %d to %d", what, got, low, high)
	}
}

func Test0013_2(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	bleedSet(t, root, `, "name": "APP", "rhythm": [{"background": {"token": "tile"}, "ink": "#FF0000"}, {}]`, nil,
		"1\t01-day\tSay it.", "2\t02-editor\tKeep it.", "3\t03-draft\tDraft it.")
	tile, paper := color.RGBA{R: 0x0F, G: 0x8D, B: 0xB0}, color.RGBA{R: 0xFD, G: 0xFC, B: 0xF9}
	for name, want := range map[string]color.RGBA{"01-day": tile, "02-editor": paper, "03-draft": tile} {
		isNear(t, readsFrame(t, root, name), 2, 2, want)
	}
	// The brand has no quiet color, so the first frame's name takes that turn's red ink, not the brand's green.
	first := readsFrame(t, root, "01-day")
	top, _ := rowsOf(first, bezelBlack, 700)
	if row, _ := rowsOf(first, inkGreen, top); row >= 0 {
		t.Errorf("the first frame shows the brand's green ink at row %d, want its turn's ink only", row)
	}
}

func Test0013_3(t *testing.T) {
	t.Parallel()
	brand := func(keyword string) string {
		return `, "keyword": "#0000FF", "keywords": {` + keyword + `}`
	}
	t.Run("0013.3.1 a keyword the headline holds shows in its color", func(t *testing.T) {
		root := tokenApp(t)
		bleedSet(t, root, brand(`"01-day": "it."`), nil, "1\t01-day\tSay it.")
		picture := readsFrame(t, root, "01-day")
		top, _ := rowsOf(picture, bezelBlack, 700)
		inkFrom, inkTo := columnsOf(picture, inkGreen, top)
		keyFrom, _ := columnsOf(picture, keyBlue, top)
		if inkFrom < 0 || keyFrom <= inkTo {
			t.Errorf("the ink spans columns %d to %d and the keyword starts at %d, want the keyword after the ink", inkFrom, inkTo, keyFrom)
		}
	})
	t.Run("0013.3.2 a keyword the headline lacks fails by name", func(t *testing.T) {
		out, code := composesFrames(t, tokenApp(t), bleedConfig(brand(`"01-day": "heard"`), 400, 700), nil, "1\t01-day\tSay it.")
		sees(t, out, code, 1, `the keyword "heard" of 01-day is not in its headline`)
	})
	t.Run("0013.3.3 a keyword for no frame fails by name", func(t *testing.T) {
		out, code := composesFrames(t, tokenApp(t), bleedConfig(brand(`"09-gone": "it"`), 400, 700), nil, "1\t01-day\tSay it.")
		sees(t, out, code, 1, "brand.keywords names 09-gone, which is no frame")
	})
}

func Test0013_4(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	bleedSet(t, root, `, "caret": "#FF0000"`, nil, "1\t01-day\tSay it.")
	picture := readsFrame(t, root, "01-day")
	top, _ := rowsOf(picture, bezelBlack, 700)
	_, inkTo := columnsOf(picture, inkGreen, top)
	caretFrom, _ := columnsOf(picture, caretRed, top)
	inkTop, inkEnd := rowsOf(picture, inkGreen, top)
	caretTop, caretEnd := rowsOf(picture, caretRed, top)
	if caretFrom <= inkTo || caretTop > inkEnd || caretEnd < inkTop {
		t.Errorf("the caret starts at column %d, rows %d to %d, after ink ending at column %d, rows %d to %d; want it after the last word",
			caretFrom, caretTop, caretEnd, inkTo, inkTop, inkEnd)
	}
}

func Test0013_5(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	notes := []string{"SCREENSHOTS_DRAWN=" + filepath.Join(root, "drawn.tsv")}
	bleedSet(t, root, `, "name": "APP", "quiet": "#FF0000", "slugline": "INT. A ROOM. DAY"`, notes,
		"1\t01-day\tSay it.", "2\t02-editor\tKeep it.")
	first, second := readsFrame(t, root, "01-day"), readsFrame(t, root, "02-editor")
	top, _ := rowsOf(first, bezelBlack, 700)
	_, sluglineEnd := rowsOf(first, caretRed, top)
	headlineTop, _ := rowsOf(first, inkGreen, top)
	if sluglineEnd < 0 || sluglineEnd >= headlineTop {
		t.Errorf("the slugline ends at row %d and the headline starts at %d, want the slugline above", sluglineEnd, headlineTop)
	}
	if shown, _ := rowsOf(second, caretRed, 700); shown >= 0 {
		t.Errorf("the second frame shows the slugline's color at row %d, want only its headline", shown)
	}
	words, err := os.ReadFile(filepath.Join(root, "drawn.tsv"))
	mustDo(t, err)
	// The frames draw at once, so the lines come in any order.
	drawn := strings.Split(strings.TrimSpace(string(words)), "\n")
	slices.Sort(drawn)
	want := []string{"01-day\tINT. A ROOM. DAY", "01-day\tSay it.", "02-editor\tKeep it."}
	if !slices.Equal(drawn, want) {
		t.Errorf("want only the slugline and the headlines, as written:\n%q\nthe frames drew:\n%q", want, drawn)
	}
}

// thumbnail is the picture shrunk to 120 pixels wide, each pixel the average of the block it covers.
func thumbnail(picture image.Image) *image.RGBA {
	bounds := picture.Bounds()
	scale := bounds.Dx() / 120
	small := image.NewRGBA(image.Rect(0, 0, 120, bounds.Dy()/scale))
	for y := range small.Bounds().Dy() {
		for x := range 120 {
			small.Set(x, y, average(picture, image.Rect(x*scale, y*scale, (x+1)*scale, (y+1)*scale)))
		}
	}
	return small
}

// average is the mean color of the block.
func average(picture image.Image, block image.Rectangle) color.RGBA {
	var sum [3]int
	for y := block.Min.Y; y < block.Max.Y; y++ {
		for x := block.Min.X; x < block.Max.X; x++ {
			red, green, blue, _ := picture.At(x, y).RGBA()
			sum[0], sum[1], sum[2] = sum[0]+int(red>>8), sum[1]+int(green>>8), sum[2]+int(blue>>8)
		}
	}
	count := block.Dx() * block.Dy()
	return color.RGBA{R: uint8(sum[0] / count), G: uint8(sum[1] / count), B: uint8(sum[2] / count), A: 255}
}

// inkedRow reports whether a row of the picture holds a pixel at least half way to the green ink.
func inkedRow(picture *image.RGBA, y int) bool {
	return slices.ContainsFunc(rowPixels(picture, y), func(pixel color.RGBA) bool {
		return int(pixel.G)-(int(pixel.R)+int(pixel.B))/2 > 127
	})
}

// rowPixels is one row of the picture's pixels.
func rowPixels(picture *image.RGBA, y int) []color.RGBA {
	row := make([]color.RGBA, picture.Bounds().Dx())
	for x := range row {
		row[x] = picture.RGBAAt(x, y)
	}
	return row
}

// capitalRows is how many rows the first run of ink takes, in a picture shrunk to 120 pixels wide.
func capitalRows(picture image.Image) int {
	small := thumbnail(picture)
	run := 0
	for y := range small.Bounds().Dy() {
		if inkedRow(small, y) {
			run++
		} else if run > 0 {
			break
		}
	}
	return run
}

func Test0013_6(t *testing.T) {
	t.Parallel()
	t.Run("0013.6.1 capitals stay at least 2.5 percent of the height at 120 px wide", func(t *testing.T) {
		root := tokenApp(t)
		out, code := composesFrames(t, root, bleedConfig("", 1320, 2868), nil, "1\t01-day\tHELD STILL")
		sees(t, out, code, 0)
		// A thumbnail 120 pixels wide is 261 tall, so its capitals take at least 6.5 rows.
		if rows := capitalRows(readsFrame(t, root, "01-day")); rows < 7 {
			t.Errorf("the capitals take %d rows at 120 px wide, want at least 6.5", rows)
		}
	})
	t.Run("0013.6.2 a headline that needs smaller type fails by name", func(t *testing.T) {
		long := strings.Repeat("Long", 30) + "."
		out, code := composesFrames(t, tokenApp(t), bleedConfig("", 400, 700), nil, "1\t01-day\t"+long)
		sees(t, out, code, 1, `the headline "`+long+`" needs type too small to read at 120 px wide on phone`)
	})
}

func Test0013_7(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	notes := []string{"SCREENSHOTS_DRAWN=" + filepath.Join(root, "drawn.tsv")}
	keywords := `, "keyword": "#0000FF", "keywords": {"01-day": "bright story", "02-editor": "first draft"}`
	bleedSet(t, root, keywords, notes,
		"1\t01-day\tEach photo tells a bright story.", "2\t02-editor\tA first draft when you want one, said once.")
	lines := drawnLines(t, root)
	if got := len(lines["01-day"]); got != 2 {
		t.Errorf("the short headline takes %d lines %q, want the 2 that fit", got, lines["01-day"])
	}
	if got := len(lines["02-editor"]); got != 3 {
		t.Errorf("the long headline takes %d lines %q, want 3", got, lines["02-editor"])
	}
	for frame, keyword := range map[string]string{"01-day": "bright story", "02-editor": "first draft"} {
		if !slices.ContainsFunc(lines[frame], func(line string) bool { return strings.Contains(line, keyword) }) {
			t.Errorf("no line of %s holds %q whole: %q", frame, keyword, lines[frame])
		}
	}
}

// drawnLines is each frame's drawn lines, in order, from the file SCREENSHOTS_DRAWN named.
func drawnLines(t *testing.T, root string) map[string][]string {
	t.Helper()
	words, err := os.ReadFile(filepath.Join(root, "drawn.tsv"))
	mustDo(t, err)
	lines := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(words)), "\n") {
		frame, text, _ := strings.Cut(line, "\t")
		lines[frame] = append(lines[frame], text)
	}
	return lines
}
