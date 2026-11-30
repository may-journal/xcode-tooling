package requirements

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// gherkinDoc names the two frames of screenshotDoc in numbered Gherkin steps. A removed requirement,
// a frame with two quoted results and a frame whose own steps quote nothing follow.
const gherkinDoc = `# 0001 Shots

## Requirements

1. Day view is shown
   1. GIVEN Guest has photos
      1. WHEN I look at the Day view
         1. THEN the store shows it under "Say what you saw."
2. Editor is shown
   1. GIVEN Guest has photos
      1. WHEN I look at the Editor
         1. THEN the store shows it under "Your words stay."
3. Removed in 2026.11.30.1500: Search starts off
4. Mosaic is shown
   1. GIVEN Guest has photos
      1. WHEN I look at the Mosaic
         1. THEN the store shows it under "Share a day."
         2. THEN each slider is named "once"
5. Share sheet is shown
   1. GIVEN Guest has photos
      1. WHEN I look at the Share sheet
         1. THEN the sheet opens
      2. WHEN I tap "Copy" and then see the word
         1. THEN it reads "Copied"
`

// twoFrames is what screenshots-frames.sh prints for the first two frames of either doc.
const twoFrames = "1\t01-day-view\tSay what you saw.\n2\t02-editor\tYour words stay."

// readsFrames runs screenshots-frames.sh over the app's doc.md, and returns its output and exit code.
func readsFrames(t *testing.T, app string) (string, int) {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "ci_scripts", "screenshots-frames.sh"))
	mustDo(t, err)
	cmd := exec.Command("sh", script, "doc.md")
	cmd.Dir = app
	out, runErr := cmd.CombinedOutput()
	if _, isExit := runErr.(*exec.ExitError); runErr != nil && !isExit {
		t.Fatalf("starting screenshots-frames.sh: %v", runErr)
	}
	return strings.TrimSpace(string(out)), cmd.ProcessState.ExitCode()
}

// composeTool is the compose tool built once for these tests, since each run of the script
// would compile it again.
var composeTool = sync.OnceValues(func() (string, error) {
	sources, err := filepath.Glob(filepath.Join("..", "ci_scripts", "screenshots-compose", "*.swift"))
	if err != nil {
		return "", err
	}
	folder, err := os.MkdirTemp("", "compose")
	if err != nil {
		return "", err
	}
	built := filepath.Join(folder, "compose")
	build := exec.Command("xcrun", append([]string{"swiftc", "-o", built}, sources...)...)
	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building the compose tool: %w\n%s", err, out)
	}
	return built, nil
})

// composesWith runs the built compose tool from root over a config and one frame, with env added.
func composesWith(t *testing.T, root, config string, env ...string) (string, int) {
	t.Helper()
	return composesFrames(t, root, config, env, "1\t01-day\tSay what you saw.")
}

// composesFrames is composesWith over these frames, each with a capture of its own.
func composesFrames(t *testing.T, root, config string, env []string, frames ...string) (string, int) {
	t.Helper()
	if _, err := exec.LookPath("xcrun"); err != nil {
		t.Skip("the compose tool draws with CoreGraphics, which only a Mac has")
	}
	tool, err := composeTool()
	mustDo(t, err)
	for number := range frames {
		writesCapture(t, root, number+1)
	}
	mustDo(t, os.WriteFile(filepath.Join(root, "config.json"), []byte(config), 0o644))
	mustDo(t, os.WriteFile(filepath.Join(root, "frames.tsv"), []byte(strings.Join(frames, "\n")+"\n"), 0o644))
	cmd := exec.Command(tool, "config.json", "frames.tsv", "raw", "out")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	out, runErr := cmd.CombinedOutput()
	if _, isExit := runErr.(*exec.ExitError); runErr != nil && !isExit {
		t.Fatalf("starting the compose tool: %v", runErr)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// readsFrame decodes one composed frame of the phone size.
func readsFrame(t *testing.T, root, name string) image.Image {
	t.Helper()
	file, err := os.ReadFile(filepath.Join(root, "out", "phone", name+".png"))
	mustDo(t, err)
	picture, err := png.Decode(bytes.NewReader(file))
	mustDo(t, err)
	return picture
}

// brandConfig is a compose config with one 100 by 200 size named phone, and this brand.
func brandConfig(background, brand string) string {
	return fmt.Sprintf(`{"background": %s, "brand": %s, "sizes": [{"folder": "phone", "width": 100, "height": 200}]}`, background, brand)
}

// composesDay composes frame one over a config from root, and returns the image.
func composesDay(t *testing.T, root, config string, env ...string) image.Image {
	t.Helper()
	out, code := composesWith(t, root, config, env...)
	sees(t, out, code, 0)
	return readsFrame(t, root, "01-day")
}

// isNear fails the test unless the pixel at x, y is within a few shades of want.
func isNear(t *testing.T, picture image.Image, x, y int, want color.RGBA) {
	t.Helper()
	got := color.RGBAModel.Convert(picture.At(x, y)).(color.RGBA)
	far := func(a, b uint8) bool { return int(a) > int(b)+6 || int(b) > int(a)+6 }
	if far(got.R, want.R) || far(got.G, want.G) || far(got.B, want.B) {
		t.Errorf("pixel %d,%d is %v, want about %v", x, y, got, want)
	}
}

// writesRedIcon saves a plain red square PNG at path.
func writesRedIcon(t *testing.T, path string) {
	t.Helper()
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(icon, icon.Bounds(), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	writesPNG(t, path, icon)
}

// writesDotIcon saves icon.png in root: a red dot in the middle of a clear square.
func writesDotIcon(t *testing.T, root string) {
	t.Helper()
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(icon, image.Rect(12, 12, 20, 20), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	writesPNG(t, filepath.Join(root, "icon.png"), icon)
}

func writesPNG(t *testing.T, path string, picture image.Image) {
	t.Helper()
	var file bytes.Buffer
	mustDo(t, png.Encode(&file, picture))
	mustDo(t, os.WriteFile(path, file.Bytes(), 0o644))
}

func Test0010_1(t *testing.T) {
	t.Parallel()
	app := appCheckout(t, map[string]string{"doc.md": gherkinDoc})
	out, code := readsFrames(t, app)
	sees(t, out, code, 0)
	if want := twoFrames + "\n4\t04-mosaic\tShare a day."; out != want {
		t.Errorf("frames are\n%s\nwant\n%s", out, want)
	}
}

func Test0010_2(t *testing.T) {
	t.Parallel()
	app := appCheckout(t, map[string]string{"doc.md": screenshotDoc})
	out, code := readsFrames(t, app)
	sees(t, out, code, 0)
	if out != twoFrames {
		t.Errorf("frames are\n%s\nwant\n%s", out, twoFrames)
	}
}

func Test0010_3(t *testing.T) {
	t.Parallel()
	t.Run("0010.3.1 a doc with no frame fails by name", func(t *testing.T) {
		app := appCheckout(t, map[string]string{"doc.md": "# 0001 Shots\n\n1. Saves\n   1. GIVEN Guest has photos\n"})
		out, code := readsFrames(t, app)
		sees(t, out, code, 1, "doc.md names no frames")
	})
	t.Run("0010.3.2 a requirement with two frames fails by number", func(t *testing.T) {
		second := "      2. WHEN I look at the Editor at night\n         1. THEN the store shows it under \"Night.\"\n"
		app := appCheckout(t, map[string]string{"doc.md": gherkinDoc + second})
		out, code := readsFrames(t, app)
		sees(t, out, code, 1, "requirement 5 names two frames")
	})
}

func Test0010_4(t *testing.T) {
	t.Parallel()
	picture := composesDay(t, t.TempDir(), brandConfig(`"#102030"`, `{"glow": [0.8, 0.6, 0.4]}`))
	isNear(t, picture, 2, 0, color.RGBA{R: 0x10, G: 0x20, B: 0x30})
	isNear(t, picture, 2, 199, color.RGBA{R: 204, G: 153, B: 102})
}

func Test0010_5(t *testing.T) {
	t.Parallel()
	set := `{"colors": [
{"color": {"components": {"red": "0x0A", "green": "0x9C", "blue": "0xC4", "alpha": "1.000"}}, "idiom": "universal"},
{"appearances": [{"appearance": "luminosity", "value": "dark"}],
 "color": {"components": {"red": "55", "green": "198", "blue": "239", "alpha": "1.000"}}, "idiom": "universal"}]}`
	root := appCheckout(t, map[string]string{"Assets.xcassets/Accent.colorset/Contents.json": set})
	named := `{"colorset": "Assets.xcassets/Accent.colorset"}`
	dark := `{"colorset": "Assets.xcassets/Accent.colorset", "appearance": "dark"}`
	picture := composesDay(t, root, brandConfig(named, fmt.Sprintf(`{"glow": %s}`, dark)))
	isNear(t, picture, 2, 0, color.RGBA{R: 0x0A, G: 0x9C, B: 0xC4})
	isNear(t, picture, 2, 199, color.RGBA{R: 55, G: 198, B: 239})
}

func Test0010_6(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writesRedIcon(t, filepath.Join(root, "icon.png"))
	picture := composesDay(t, root, brandConfig(`"#102030"`, `{"icon": "icon.png", "name": "Shots"}`))
	isNear(t, picture, 10, 10, color.RGBA{R: 255})
}

func Test0010_7(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writesRedIcon(t, filepath.Join(root, "drawn.png"))
	// The stand-in plays Icon Composer's tool: it writes the drawn icon where it is told.
	tool := filepath.Join(root, "ictool")
	mustDo(t, os.WriteFile(tool, []byte("#!/bin/sh\necho \"$1\" >\"$(dirname \"$0\")/asked\"\ncp \"$(dirname \"$0\")/drawn.png\" \"$4\"\n"), 0o755))
	mustDo(t, os.Mkdir(filepath.Join(root, "App.icon"), 0o755))
	picture := composesDay(t, root, brandConfig(`"#102030"`, `{"icon": "App.icon"}`), "SCREENSHOTS_ICTOOL="+tool)
	isNear(t, picture, 10, 10, color.RGBA{R: 255})
	asked, err := os.ReadFile(filepath.Join(root, "asked"))
	mustDo(t, err)
	if string(asked) != "App.icon\n" {
		t.Errorf("the icon tool was asked to draw %q, want App.icon", asked)
	}
}

// sameWords reports whether two frames match pixel for pixel above the device.
func sameWords(first, second image.Image) bool {
	for y := 0; y < 40; y++ {
		for x := 0; x < 100; x++ {
			if first.At(x, y) != second.At(x, y) {
				return false
			}
		}
	}
	return true
}

// typeTokens is a tokens stylesheet with one type step, as the brand's headline names it.
const typeTokens = "/* Generated. */\n.type-display { font-size: 64px; font-weight: 700; letter-spacing: -.02em; }\n"

func Test0010_8(t *testing.T) {
	t.Parallel()
	config := func(brand string) string {
		return strings.Replace(brandConfig(`"#102030"`, brand), `"brand"`, `"tokens": "tokens.css", "brand"`, 1)
	}
	t.Run("0010.8.1 a step the tokens hold sets the headline in its font file", func(t *testing.T) {
		font := `{"700": {"path": "/System/Library/Fonts/Supplemental/Courier New Bold.ttf"}}`
		plain := composesDay(t, appCheckout(t, map[string]string{"tokens.css": typeTokens}), config(`{"headline": "display"}`))
		styled := composesDay(t, appCheckout(t, map[string]string{"tokens.css": typeTokens}),
			config(fmt.Sprintf(`{"headline": "display", "fonts": %s}`, font)))
		if sameWords(plain, styled) {
			t.Error("the headline looks the same in the font file as in the system font")
		}
	})
	t.Run("0010.8.2 a step they lack fails by name", func(t *testing.T) {
		root := appCheckout(t, map[string]string{"tokens.css": typeTokens})
		out, code := composesWith(t, root, config(`{"headline": "poster"}`))
		sees(t, out, code, 1, "the tokens hold no type step poster")
	})
}
