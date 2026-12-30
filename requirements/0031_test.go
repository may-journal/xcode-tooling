package requirements

import (
	"path/filepath"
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

func Test0031_2(t *testing.T) {
	t.Parallel()
	night := strings.Replace(momentConfig, `{"folder": "mac"`, `{"folder": "night", "device": "Phone", "look": "dark", "width": 100, "height": 200},
{"folder": "mac"`, 1)
	files := map[string]string{"fastlane/screenshots.json": night, "marketing/releases/1.3.json": releaseFile}
	t.Run("0031.2.1 every moment", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, files)
		run := plays(t, app, momentTable, nil, "all")
		sees(t, run.out, run.code, 0, "wrote 11 pictures")
		looks := map[string]string{}
		for _, one := range readsList(t, app, ".build/captures").Captures {
			looks[one["device"]] = one["look"]
		}
		if looks["night"] != "dark" || looks["phone"] != "light" || strings.Count(run.calls, "appearance dark") != 1 {
			t.Errorf("the looks are %v, want night alone in dark:\n%s", looks, run.calls)
		}
	})
	t.Run("0031.2.2 a release", func(t *testing.T) {
		t.Parallel()
		app := momentApp(t, files)
		run := releases(t, app, releaseTable, framing(t))
		sees(t, run.out, run.code, 0, "wrote 10 pictures", "wrote 3 framed pictures")
		if _, err := pictureSize(filepath.Join(app, "marketing/releases/1.3/night/01-0101.2-open.jpg")); err != nil {
			t.Errorf("the dark device has no framed picture: %v", err)
		}
	})
}

func Test0031_3(t *testing.T) {
	t.Parallel()
	night := strings.Replace(momentConfig, `"device": "Phone"`, `"device": "Phone", "look": "dusk"`, 1)
	run := plays(t, momentApp(t, map[string]string{"fastlane/screenshots.json": night}), momentTable, nil, "all")
	sees(t, run.out, run.code, 78, "phone has the look dusk")
}
