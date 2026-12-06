package requirements

import (
	"path/filepath"
	"strings"
	"testing"
)

// framesConfig is screenshotConfig with its two frames in a "frames" list and no requirement doc.
var framesConfig = strings.Replace(screenshotConfig, `"requirement": "docs/requirements/0001-shots.md",`,
	`"frames": [{"number": 1, "name": "day-view", "headline": "Say what you saw."},
{"number": 2, "name": "editor", "headline": "Your words stay."}],`, 1)

// readsConfigFrames runs screenshots-frames.sh over the app's fastlane/screenshots.json.
func readsConfigFrames(t *testing.T, app string) (string, int) {
	t.Helper()
	script, _ := filepath.Abs("../ci_scripts/screenshots-frames.sh")
	out, code := runTool(t, app, nil, "sh", script, "fastlane/screenshots.json")
	return strings.TrimSpace(out), code
}

// wantsTwoFrames checks that out is the two frames the config or the doc names.
func wantsTwoFrames(t *testing.T, out string, code int) {
	t.Helper()
	sees(t, out, code, 0)
	if out != twoFrames {
		t.Errorf("frames are\n%s\nwant\n%s", out, twoFrames)
	}
}

func Test0014_1(t *testing.T) {
	t.Parallel()
	out, code := readsConfigFrames(t, appCheckout(t, map[string]string{"fastlane/screenshots.json": framesConfig}))
	wantsTwoFrames(t, out, code)
}

func Test0014_2(t *testing.T) {
	t.Parallel()
	both := strings.Replace(framesConfig, `"frames"`, `"requirement": "docs/requirements/0001-shots.md", "frames"`, 1)
	out, code := readsConfigFrames(t, appCheckout(t, map[string]string{
		"fastlane/screenshots.json":       both,
		"docs/requirements/0001-shots.md": strings.ReplaceAll(screenshotDoc, "Say what you saw.", "Old words."),
	}))
	wantsTwoFrames(t, out, code)
}

func Test0014_3(t *testing.T) {
	t.Parallel()
	out, code := readsConfigFrames(t, appCheckout(t, map[string]string{
		"fastlane/screenshots.json":       screenshotConfig,
		"docs/requirements/0001-shots.md": screenshotDoc,
	}))
	wantsTwoFrames(t, out, code)
}

func Test0014_4(t *testing.T) {
	t.Parallel()
	bad := map[string]string{
		"an empty list":  `"frames": [],`,
		"a zero number":  `"frames": [{"number": 0, "name": "day-view", "headline": "Hi."}],`,
		"a spaced name":  `"frames": [{"number": 1, "name": "Day view", "headline": "Hi."}],`,
		"no headline":    `"frames": [{"number": 1, "name": "day-view"}],`,
		"a repeat":       `"frames": [{"number": 1, "name": "a", "headline": "Hi."}, {"number": 1, "name": "b", "headline": "Yo."}],`,
		"a tab headline": `"frames": [{"number": 1, "name": "a", "headline": "Hi.\tYo."}],`,
		"a comma":        `"frames": [{"number": 1, "name": "a", "headline": "Hi, you."}],`,
	}
	for why, frames := range bad {
		t.Run("0014.4 "+why+" fails naming the config", func(t *testing.T) {
			config := strings.Replace(screenshotConfig, `"requirement": "docs/requirements/0001-shots.md",`, frames, 1)
			out, code := readsConfigFrames(t, appCheckout(t, map[string]string{"fastlane/screenshots.json": config}))
			sees(t, out, code, 78, "fastlane/screenshots.json frames")
		})
	}
}

func Test0014_5(t *testing.T) {
	t.Parallel()
	app := appCheckout(t, map[string]string{"fastlane/screenshots.json": framesConfig})
	out, code, _ := runCapture(t, app, "SHOTS_BOOTED=", "SHOTS_TEST_EXIT=0")
	sees(t, out, code, 0, "01-day-view", "02-editor", "Say what you saw.", "Your words stay.")
}
