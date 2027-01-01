package requirements

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test0042_1(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	// Apple allows one open version for each platform, so this one becomes 1.3.
	s.store.version("MAC_OS", "1.2.5", ready)
	// What is checked out must not matter, since the lane ships what main holds.
	writesText(t, s.app, "fastlane/metadata/en-US/keywords.txt", "never merged")
	t.Run("0042.1.1 a release goes to review", func(t *testing.T) {
		out, code := s.runs(t)
		sees(t, out, code, 0, "Done: iOS 1.3 open", "Done: macOS 1.3 words", "Done: iOS 1.3 pictures", "Done: macOS 1.3 build 7",
			"Done: iOS 1.3 submitted for review", "No tag yet: iOS 1.3 is "+inReview)
		hasCount(t, s.store.sent(), map[string]int{"POST /v1/appStoreVersions$": 1, "POST /v1/appScreenshots$": 2,
			"relationships/build$": 2, "POST /v1/reviewSubmissionItems$": 2, "PATCH /v1/reviewSubmissions/": 2})
		for _, version := range s.store.kept(func(one *record) bool { return one.says("versionString") == "1.3" && one.Type == "appStoreVersions" }) {
			s.store.holds(t, "appStoreVersions", version.ID, "releaseType", "AFTER_APPROVAL")
			s.store.holds(t, "appStoreVersions", version.ID, "appVersionState", inReview)
			s.store.holds(t, "appStoreVersionLocalizations", version.ID+"-EN", "keywords", "example")
			s.store.holds(t, "appStoreVersionLocalizations", version.ID+"-EN", "whatsNew", "It shows more things.")
			is(t, "the build of "+version.ID, version.linked("build"), version.says("platform")+"-build-7")
		}
		is(t, "the tags", s.tags(t), "")
	})
	t.Run("0042.1.2 a second run has nothing to do", func(t *testing.T) {
		out, code := s.runs(t)
		sees(t, out, code, 0, "Already done: iOS 1.3 open", "Already done: iOS 1.3 words", "Already done: macOS 1.3 pictures",
			"Already done: iOS 1.3 build", "Already done: macOS 1.3 submitted for review")
		hasOnly(t, s.store.sent())
		is(t, "what GitHub was asked", s.asked(t), "")
	})
}

func Test0042_2(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	out, code := s.runs(t, "dry_run:true")
	sees(t, out, code, 0, "Would do: iOS 1.3 open", "Would do: iOS 1.3 words", "Would do: macOS 1.3 pictures",
		"Would do: macOS 1.3 build", "Would do: macOS 1.3 submitted for review")
	hasOnly(t, s.store.sent())
	is(t, "the tags", s.tags(t), "")
	is(t, "what GitHub was asked", s.asked(t), "")
}

func Test0042_3(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	for shade, name := range []string{"2-map.png", "10-list.png"} {
		picture := image.NewGray(image.Rect(0, 0, 1320, 2868))
		picture.Pix[0] = uint8(shade + 1)
		writesPNG(t, filepath.Join(s.app, "marketing/releases/1.3/iphone", name), picture)
	}
	s.changes(t)
	run := s.store.find("ciBuildRuns", "RUN").Attributes
	run["sourceCommit"] = map[string]any{"commitSha": s.head(t)}
	t.Run("0042.3.1 a build that is not there yet", func(t *testing.T) {
		s.store.turns("RUN", "RUNNING", nil)
		out, code := s.runs(t)
		sees(t, out, code, 1, "Xcode Cloud run 7 of "+s.head(t)[:7]+" is RUNNING", "run ship again")
		hasCount(t, s.store.sent(), map[string]int{"POST /v1/appScreenshots$": 4, "reviewSubmission": 0})
	})
	t.Run("0042.3.2 a build that failed", func(t *testing.T) {
		s.store.turns("RUN", "COMPLETE", "FAILED")
		out, code := s.runs(t)
		sees(t, out, code, 1, "Xcode Cloud run 7", "ended FAILED")
		hasOnly(t, s.store.sent())
	})
	t.Run("0042.3.3 a build that arrived", func(t *testing.T) {
		s.store.turns("RUN", "COMPLETE", "SUCCEEDED")
		// fastlane asks five times by itself. The first look comes before any write, and the second one waits.
		s.store.away["buildRuns"] = 10
		out, code := s.runs(t, "wait:1")
		sees(t, out, code, 0, "App Store Connect is not answering", "Already done: macOS 1.3 pictures", "Done: iOS 1.3 build 7")
		hasCount(t, s.store.sent(), map[string]int{"appScreenshots": 0, "PATCH /v1/reviewSubmissions/": 2})
	})
}

func Test0042_4(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	t.Run("0042.4.1 Apple refuses the submission", func(t *testing.T) {
		words := "The app data usages are missing."
		s.store.refuses["POST /v1/reviewSubmissionItems"] = words
		out, code := s.runs(t)
		sees(t, out, code, 1, "Submit iOS 1.3: Apple refused ("+words, "Only the owner can publish the App Privacy answers")
		s.store.sent()
	})
	t.Run("0042.4.2 the next run goes on from there", func(t *testing.T) {
		clear(s.store.refuses)
		out, code := s.runs(t)
		sees(t, out, code, 0, "Already done: iOS 1.3 words", "Done: macOS 1.3 submitted for review")
		// The first run left a submission for iOS, so only macOS needs one.
		hasCount(t, s.store.sent(), map[string]int{"POST /v1/reviewSubmissions$": 1, "POST /v1/reviewSubmissionItems$": 2, "appScreenshots": 0})
	})
	t.Run("0042.4.3 Apple rejects the version", func(t *testing.T) {
		s.puts("REJECTED")
		out, code := s.runs(t)
		sees(t, out, code, 1, "iOS 1.3 is REJECTED", "Only the owner can read why")
		hasOnly(t, s.store.sent())
	})
}

func Test0042_5(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	writesText(t, s.app, "project.yml", strings.Replace(readsText(t, s.app, "project.yml"), "1.3", "1.2", 1))
	s.merges(t, "an app that still builds as 1.2")
	out, code := s.runs(t, "commit:main")
	sees(t, out, code, 1, "The app is version 1.2", "set MARKETING_VERSION")
	writesText(t, s.app, "project.yml", "settings:\n  MARKETING_VERSION: 1.3.0\n")
	s.merges(t, "the long form of the version")
	out, code = s.runs(t, "commit:main", "dry_run:true")
	sees(t, out, code, 0, "Would do: iOS 1.3 open")
	hasOnly(t, s.store.sent())
}

func Test0042_6(t *testing.T) {
	t.Parallel()
	t.Run("0042.6.1 a new subcategory", func(t *testing.T) {
		s := newShipping(t)
		for _, id := range []string{"GAMES", "GAMES_ACTION", "GAMES_PUZZLE"} {
			s.store.add("appCategories", id, map[string]any{})
		}
		writesText(t, s.app, "fastlane/metadata/primary_category.txt", "GAMES")
		writesText(t, s.app, "fastlane/metadata/primary_first_sub_category.txt", "GAMES_ACTION")
		s.changes(t)
		s.runs(t)
		writesText(t, s.app, "fastlane/metadata/primary_first_sub_category.txt", "GAMES_PUZZLE")
		s.changes(t)
		out, code := s.runs(t)
		// No build of this commit exists, so the lane stops after the words.
		sees(t, out, code, 1, "Done: iOS 1.3 words", "Already done: macOS 1.3 words")
		is(t, "the subcategory", s.store.find("appInfos", "INFO").linked("primarySubcategoryOne"), "GAMES_PUZZLE")
		writesText(t, s.app, "fastlane/metadata/fr-FR/name.txt", "Example FR")
		s.changes(t)
		s.store.sent()
		out, code = s.runs(t, "dry_run:true")
		sees(t, out, code, 0, "Would do: iOS 1.3 words", "Would do: name Example FR (fr-FR)", "Would do: iOS 1.3 submitted for review")
		hasOnly(t, s.store.sent())
	})
	t.Run("0042.6.2 a platform whose shared words are in review", func(t *testing.T) {
		s := newShipping(t)
		ios := s.store.find("appStoreVersions", "IOS-1.3").link("build", "builds", "IOS-build-7")
		ios.Attributes["versionString"], ios.Attributes["appVersionState"] = "1.3", inReview
		s.store.find("appInfos", "INFO").Attributes["state"] = inReview
		writesText(t, s.app, "fastlane/metadata/de-DE/keywords.txt", "example")
		s.changes(t)
		s.store.find("ciBuildRuns", "RUN").Attributes["sourceCommit"] = map[string]any{"commitSha": s.head(t)}
		out, code := s.runs(t)
		sees(t, out, code, 0, "Already done: iOS 1.3 words", "the categories stay", "Done: macOS 1.3 words")
		hasCount(t, s.store.sent(), map[string]int{"appInfo": 0, "PATCH /v1/appStoreVersionLocalizations/": 1,
			"POST /v1/appStoreVersionLocalizations$": 1})
	})
	t.Run("0042.6.3 a release without words", func(t *testing.T) {
		s := newShipping(t)
		mustDo(t, os.RemoveAll(filepath.Join(s.app, "fastlane", "metadata")))
		s.changes(t)
		out, code := s.runs(t)
		sees(t, out, code, 1, "No fastlane/metadata at "+s.head(t)[:7])
		hasOnly(t, s.store.sent())
	})
}
