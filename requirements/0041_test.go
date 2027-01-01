package requirements

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ready = "PREPARE_FOR_SUBMISSION"

func Test0041_1(t *testing.T) {
	t.Parallel()
	store := example(t, ready)
	for _, product := range []string{"1", "2", "3"} {
		store.add("inAppPurchasesV2", product, map[string]any{"productId": product}).link("app", "apps", "APP")
	}
	// An app in the store has a second App Info, and Apple may list it first.
	store.add("appInfos", "LIVE", map[string]any{"state": "READY_FOR_DISTRIBUTION"}).link("app", "apps", "APP")
	app := laneApp(t, map[string]string{"fastlane/Fastfile": "# Café\nplatform :ios do\n  lane :store_name do\n    UI.message(\"the app's own\")\n  end\n  lane :ship do\n  end\nend\n"})
	t.Run("0041.1.1 the app's lane stays", func(t *testing.T) {
		// A launchd job has no locale.
		out, code := runKeyed(t, app, store, []string{"LC_ALL=C"}, "fastlane", "store_name")
		sees(t, out, code, 0, "the app's own")
	})
	t.Run("0041.1.2 the status only reads", func(t *testing.T) {
		out, code := runLane(t, app, store, "store_status")
		sees(t, out, code, 0, "In-app purchase 1", "Name (en-US): Old", "iOS 1.3: "+ready, "macOS 1.3", "Build 7: export compliance unanswered")
		hasOnly(t, store.sent())
	})
}

func Test0041_2(t *testing.T) {
	t.Parallel()
	store, app := example(t, ready), laneApp(t, map[string]string{"fastlane/metadata/fr-FR/name.txt": "Example FR\n"})
	store.add("appInfoLocalizations", "INFO-FR", map[string]any{"locale": "fr-FR", "name": "Old"}).link("appInfo", "appInfos", "INFO")
	lanes := map[string][]string{
		"store_name":         {"PATCH /v1/appInfoLocalizations/INFO-EN", "PATCH /v1/appInfoLocalizations/INFO-FR"},
		"store_age_rating":   {"PATCH /v1/ageRatingDeclarations/AGE"},
		"store_review_notes": {"POST /v1/appStoreReviewDetails", "POST /v1/appStoreReviewDetails"},
		"store_attach_build": {"PATCH /v1/appStoreVersions/IOS-1.3/relationships/build"},
	}
	t.Run("0041.2.1 each lane sends its part", func(t *testing.T) {
		for lane, writes := range lanes {
			out, code := runLane(t, app, store, lane)
			sees(t, out, code, 0)
			hasOnly(t, store.sent(), writes...)
		}
	})
	t.Run("0041.2.2 each lane is already done", func(t *testing.T) {
		for lane := range lanes {
			out, code := runLane(t, app, store, lane)
			sees(t, out, code, 0, "Already done")
			hasOnly(t, store.sent())
		}
	})
}

func Test0041_3(t *testing.T) {
	t.Parallel()
	store := example(t, ready)
	store.build("MAC_OS", 9)
	// Newer builds of a later version fill the first page of the list.
	store.add("preReleaseVersions", "LATER", map[string]any{"platform": "MAC_OS", "version": "1.4"})
	for number := range pageSize {
		store.build("MAC_OS", 10+number).link("preReleaseVersion", "preReleaseVersions", "LATER")
	}
	store.find("preReleaseVersions", "IOS-train").Attributes["version"] = "1.2"
	app := laneApp(t, nil)
	out, code := runLane(t, app, store, "store_attach_build", "platform:MAC_OS")
	sees(t, out, code, 0, "Done: macOS 1.3 build 9")
	out, code = runLane(t, app, store, "store_attach_build")
	sees(t, out, code, 1, "no valid build of iOS 1.3")
	hasOnly(t, store.sent(), "PATCH /v1/appStoreVersions/MAC_OS-1.3/relationships/build")
}

func Test0041_4(t *testing.T) {
	t.Parallel()
	store := example(t, ready)
	store.add("appStoreReviewDetails", "IOS-review", map[string]any{}).link("appStoreVersion", "appStoreVersions", "IOS-1.3")
	store.add("appStoreReviewDetails", "MAC-review", map[string]any{}).link("appStoreVersion", "appStoreVersions", "MAC_OS-1.3")
	app := laneApp(t, map[string]string{"fastlane/screenshots.json": storeSizes})
	storePictures(t, filepath.Join(app, "marketing/screenshots"))
	store.find("appStoreVersions", "IOS-1.3").Attributes["releaseType"] = "MANUAL"
	for _, lane := range []string{"upload_metadata", "screenshots_upload"} {
		out, code := runLane(t, app, store, lane)
		sees(t, out, code, 0)
	}
	store.holds(t, "appStoreVersionLocalizations", "IOS-1.3-EN", "keywords", "example")
	store.holds(t, "appStoreVersionLocalizations", "MAC_OS-1.3-EN", "keywords", "example")
	store.holds(t, "appInfoLocalizations", "INFO-EN", "name", "Old")
	store.holds(t, "appStoreVersions", "IOS-1.3", "releaseType", "MANUAL")
	hasCount(t, store.sent(), map[string]int{"POST /v1/appScreenshots$": 2, "(?i)build": 0, "reviewSubmission": 0})
	store.find("appStoreVersions", "MAC_OS-1.3").Attributes["appVersionState"] = "WAITING_FOR_REVIEW"
	out, code := runLane(t, app, store, "screenshots_upload")
	sees(t, out, code, 1, "No macOS version is open to edit")
	hasOnly(t, store.sent())
}

func Test0041_6(t *testing.T) {
	t.Parallel()
	store := example(t, ready)
	store.add("appStoreReviewDetails", "IOS-review", map[string]any{}).link("appStoreVersion", "appStoreVersions", "IOS-1.3")
	store.add("appStoreReviewAttachments", "VIDEO", map[string]any{"fileName": "demo.mov"}).
		link("appStoreReviewDetail", "appStoreReviewDetails", "IOS-review")
	app := laneApp(t, map[string]string{"fastlane/metadata/default/name.txt": "Example FR\n", "fastlane/metadata/fr-FR/subtitle.txt": "More\n"})
	// The English words are there, so only French is new.
	store.find("appInfoLocalizations", "INFO-EN").Attributes["subtitle"] = "Shows things"
	// The App Info of the open versions comes a moment after them.
	store.add("appInfos", "LIVE", map[string]any{"state": released}).link("app", "apps", "APP")
	store.late = "INFO"
	t.Run("0041.6.1 a new language", func(t *testing.T) {
		out, code := runLane(t, app, store, "upload_metadata")
		sees(t, out, code, 0, "Done: iOS 1.3 words", "Done: macOS 1.3 words")
		if strings.Contains(out, "the categories stay") {
			t.Error("the lane took a late App Info for a locked one")
		}
		made := store.kept(func(one *record) bool { return one.Type == "appInfoLocalizations" && one.says("locale") == "fr-FR" })
		if len(made) != 1 {
			t.Fatalf("the App Info has %d French listings, want 1", len(made))
		}
		store.holds(t, "appInfoLocalizations", made[0].ID, "name", "Example FR")
		store.holds(t, "appInfoLocalizations", made[0].ID, "subtitle", "More")
		hasCount(t, store.sent(), map[string]int{"DELETE": 0})
		out, code = runLane(t, app, store, "store_name")
		sees(t, out, code, 0, "Done: name Example (en-US)", "Already done: name Example FR (fr-FR)")
		store.sent()
	})
	t.Run("0041.6.2 locked shared words", func(t *testing.T) {
		store.find("appInfos", "INFO").Attributes["state"] = inReview
		store.find("appStoreVersions", "MAC_OS-1.3").Attributes["appVersionState"] = inReview
		writesText(t, app, "fastlane/metadata/en-US/subtitle.txt", "Newer")
		writesText(t, app, "fastlane/metadata/en-US/keywords.txt", "newer")
		out, code := runLane(t, app, store, "upload_metadata")
		sees(t, out, code, 0, "the categories stay")
		hasOnly(t, store.sent(), "PATCH /v1/appStoreVersionLocalizations/IOS-1.3-EN")
	})
	t.Run("0041.6.3 no words", func(t *testing.T) {
		mustDo(t, os.RemoveAll(filepath.Join(app, "fastlane", "metadata")))
		out, code := runLane(t, app, store, "upload_metadata")
		sees(t, out, code, 1, "[!] No fastlane/metadata folder")
	})
}

func Test0041_5(t *testing.T) {
	t.Parallel()
	for words, says := range map[string]string{
		"The name you entered is already being used.":         "Only the owner can pick a new name",
		"A required agreement is missing or has expired.":     "Only the owner can sign the agreement",
		"The attribute 'name' has a character Apple forbids.": "Name: Apple refused (The attribute 'name' has a character Apple forbids.)",
	} {
		store := example(t, ready)
		store.refuses["PATCH /v1/appInfoLocalizations/INFO-EN"] = words
		out, code := runLane(t, laneApp(t, nil), store, "store_name")
		sees(t, out, code, 1, words, says)
	}
}

// storeSizes is a screenshots config with two sizes for the App Store and one that it never shows.
const storeSizes = `{"output": "marketing/screenshots", "sizes": [
	{"folder": "iphone"}, {"folder": "folded", "store": false}, {"folder": "mac", "platform": "mac"}]}`

// storePictures saves a picture for each of the store's sizes, as large as the App Store takes.
func storePictures(t *testing.T, folder string) {
	t.Helper()
	for size, corner := range map[string]image.Point{"iphone": {X: 1320, Y: 2868}, "mac": {X: 2880, Y: 1800}} {
		mustDo(t, os.MkdirAll(filepath.Join(folder, size), 0o755))
		writesPNG(t, filepath.Join(folder, size, "01-open.png"), image.NewGray(image.Rectangle{Max: corner}))
	}
}

// holds fails the test unless a record has this value.
func (s *appStore) holds(t *testing.T, kind, id, attribute, want string) {
	t.Helper()
	if got := s.find(kind, id).says(attribute); got != want {
		t.Errorf("%s has the %s %q, want %q", id, attribute, got, want)
	}
}
