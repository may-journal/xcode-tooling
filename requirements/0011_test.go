package requirements

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// paletteTokens is a tokens stylesheet as a site builds it: one value per appearance, and one held in both.
const paletteTokens = `/* Generated. Do not edit. */

:root {
  --tile: #0F8DB0;
}

:root,
[data-theme='light'] {
  --paper: #FDFCF9;
}

[data-theme='dark'] {
  --paper: #17171B;
}

@media (prefers-color-scheme: dark) {
:root:not([data-theme='light']) {
  --paper: #010101;
}
}
`

var (
	bezelBlack = color.RGBA{}
	inkGreen   = color.RGBA{G: 255}
)

// tokenConfig is a compose config whose colors come from tokens.css, with this brand.
func tokenConfig(brand string) string {
	return fmt.Sprintf(`{"tokens": "tokens.css", "background": {"token": "paper"}, "brand": %s,
"sizes": [{"folder": "phone", "width": 100, "height": 200}]}`, brand)
}

// tokenApp is an app root holding the tokens stylesheet.
func tokenApp(t *testing.T) string {
	t.Helper()
	return appCheckout(t, map[string]string{"tokens.css": paletteTokens})
}

// isColor reports whether the pixel at x, y is within a few shades of want.
func isColor(picture image.Image, x, y int, want color.RGBA) bool {
	red, green, blue, _ := picture.At(x, y).RGBA()
	near := func(got uint32, want uint8) bool {
		gap := int(got>>8) - int(want)
		return gap <= 6 && gap >= -6
	}
	return near(red, want.R) && near(green, want.G) && near(blue, want.B)
}

// firstRow is the first row from the top whose middle pixel is this color, or -1.
func firstRow(picture image.Image, want color.RGBA) int {
	for y := 0; y < 200; y++ {
		if isColor(picture, 50, y, want) {
			return y
		}
	}
	return -1
}

// lastInkRow is the last row above the device that holds a pixel of the ink, or -1.
func lastInkRow(picture image.Image, deviceTop int) int {
	last := -1
	for y := 0; y < deviceTop; y++ {
		for x := 0; x < 100; x++ {
			if isColor(picture, x, y, inkGreen) {
				last = y
			}
		}
	}
	return last
}

func Test0011_1(t *testing.T) {
	t.Parallel()
	picture := composesDay(t, tokenApp(t), tokenConfig(`{"glow": {"token": "paper", "appearance": "dark"}}`))
	// The top row holds the light value and the bottom row the dark one.
	for row, want := range map[int]color.RGBA{0: {R: 0xFD, G: 0xFC, B: 0xF9}, 199: {R: 0x17, G: 0x17, B: 0x1B}} {
		isNear(t, picture, 2, row, want)
	}
}

func Test0011_2(t *testing.T) {
	t.Parallel()
	out, code := composesWith(t, tokenApp(t), tokenConfig(`{"ink": {"token": "plum"}}`))
	sees(t, out, code, 1, "the tokens hold no plum")
}

func Test0011_3(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	writesDotIcon(t, root)
	picture := composesDay(t, root, tokenConfig(`{"icon": "icon.png", "tile": {"token": "tile"}}`))
	if dot := color.RGBAModel.Convert(picture.At(10, 10)).(color.RGBA); dot.R < 200 || dot.G > 60 {
		t.Errorf("the middle of the icon is %v, want the icon's red", dot)
	}
	isNear(t, picture, 7, 10, color.RGBA{R: 0x0F, G: 0x8D, B: 0xB0})
}

func Test0011_4(t *testing.T) {
	t.Parallel()
	picture := composesDay(t, tokenApp(t), tokenConfig(`{"bezel": "#000000"}`))
	if top := firstRow(picture, bezelBlack); top < 20 || top > 60 {
		t.Errorf("the bezel starts at row %d, want it under the headline", top)
	}
	// The margin is 7 of the 100 pixels across, so the device ends 7 rows above the bottom.
	isNear(t, picture, 50, 192, bezelBlack)
	if isColor(picture, 50, 194, bezelBlack) {
		t.Error("the bezel runs into the bottom margin")
	}
}

func Test0011_5(t *testing.T) {
	t.Parallel()
	root := tokenApp(t)
	out, code := composesFrames(t, root, tokenConfig(`{"bezel": "#000000", "ink": "#00FF00"}`), nil,
		"1\t01-day\tHi.", "2\t02-editor\tYour words stay with the photo.")
	sees(t, out, code, 0)
	short, long := readsFrame(t, root, "01-day"), readsFrame(t, root, "02-editor")
	top := firstRow(short, bezelBlack)
	if other := firstRow(long, bezelBlack); top < 0 || top != other {
		t.Errorf("the devices start at rows %d and %d, want one row for the set", top, other)
	}
	one, two := lastInkRow(short, top), lastInkRow(long, top)
	if one < 0 || two-one < 5 {
		t.Errorf("the headlines end at rows %d and %d, want the long one a line lower", one, two)
	}
}

func Test0011_6(t *testing.T) {
	t.Parallel()
	out, code := composesFrames(t, tokenApp(t), tokenConfig(`{}`), nil, "1\t01-day\t"+strings.Repeat("Long", 60)+".")
	sees(t, out, code, 1, "is too long to fit on two lines of phone")
}

func Test0011_7(t *testing.T) {
	t.Parallel()
	// The step asks for capitals and the frame's file is named, yet neither may change the words.
	tokens := paletteTokens + ".type-slug { font-size: 40px; font-weight: 400; text-transform: uppercase; }\n"
	root := appCheckout(t, map[string]string{"tokens.css": tokens})
	notes := []string{"SCREENSHOTS_DRAWN=" + filepath.Join(root, "drawn.tsv")}
	brand := tokenConfig(`{"name": "Shots by Day", "heading": "slug"}`)
	if out, code := composesFrames(t, root, brand, notes, "1\t01-editor\tYour words stay with the photo."); code != 0 {
		t.Fatalf("the compose tool exited %d:\n%s", code, out)
	}
	want := "01-editor\tShots by Day\n01-editor\tYour words stay\n01-editor\twith the photo.\n"
	// A run that noted nothing leaves no file, which reads as no words and fails here too.
	if words, _ := os.ReadFile(filepath.Join(root, "drawn.tsv")); string(words) != want {
		t.Errorf("want only the name and the headline, as written:\n%s\nthe frame drew:\n%s", want, words)
	}
}

// typeTokens is a tokens stylesheet with one type step, as the brand's headline names it.
const typeTokens = "/* Generated. */\n.type-display { font-size: 64px; font-weight: 700; letter-spacing: -.02em; }\n"

func Test0011_8(t *testing.T) {
	t.Parallel()
	config := func(brand string) string {
		return strings.Replace(brandConfig(`"#102030"`, brand), `"brand"`, `"tokens": "tokens.css", "brand"`, 1)
	}
	t.Run("0011.8.1 a step the tokens hold sets the headline in its font file", func(t *testing.T) {
		font := `{"700": {"path": "/System/Library/Fonts/Supplemental/Courier New Bold.ttf"}}`
		plain := composesDay(t, appCheckout(t, map[string]string{"tokens.css": typeTokens}), config(`{"headline": "display"}`))
		styled := composesDay(t, appCheckout(t, map[string]string{"tokens.css": typeTokens}),
			config(fmt.Sprintf(`{"headline": "display", "fonts": %s}`, font)))
		if sameWords(plain, styled) {
			t.Error("the headline looks the same in the font file as in the system font")
		}
	})
	t.Run("0011.8.2 a step they lack fails by name", func(t *testing.T) {
		root := appCheckout(t, map[string]string{"tokens.css": typeTokens})
		out, code := composesWith(t, root, config(`{"headline": "poster"}`))
		sees(t, out, code, 1, "the tokens hold no type step poster")
	})
}
