package requirements

import (
	"strings"
	"testing"
)

// foldedConfig is momentConfig with a phone that folds shut, which only a map of the app shows.
var foldedConfig = strings.Replace(momentConfig, `{"folder": "mac"`, `{"folder": "folded", "device": "Phone", "store": false},
{"folder": "mac"`, 1)

func Test0031_1(t *testing.T) {
	t.Parallel()
	t.Run("0031.1.1 every moment", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, map[string]string{"fastlane/screenshots.json": foldedConfig})
		run := plays(t, app, momentTable, nil, "all")
		sees(t, run.out, run.code, 0, "wrote 11 pictures")
		is(t, "the device", readsText(t, app, ".build/captures/folded/0101.1-saved.png"), readsText(t, app, ".build/captures/phone/0101.1-saved.png"))
	})
	t.Run("0031.1.2 a release", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, map[string]string{"fastlane/screenshots.json": foldedConfig, "marketing/releases/1.3.json": releaseFile})
		run := releases(t, app, releaseTable, framing(t))
		sees(t, run.out, run.code, 0, "wrote 8 pictures", "wrote 2 framed pictures")
		is(t, "the release's folder", treeOf(t, app, "marketing/releases/1.3"), "mac/01-0101.2-open.jpg\nphone/01-0101.2-open.jpg")
	})
	t.Run("0031.1.3 numbered frames", func(t *testing.T) {
		t.Parallel()
		config := strings.Replace(screenshotConfig, `"sizes": [`, `"sizes": [{"folder": "folded", "device": "Folded", "store": false}, `, 1)
		app := appCheckout(t, map[string]string{"fastlane/screenshots.json": config, "docs/requirements/0001-shots.md": screenshotDoc})
		out, code, calls := runCapture(t, app, "SHOTS_BOOTED=", "SHOTS_TEST_EXIT=0")
		sees(t, out, code, 0, "Say what you saw.")
		if strings.Contains(calls, "Folded") {
			t.Errorf("a run with frames shot the device the store lacks:\n%s", calls)
		}
	})
}
