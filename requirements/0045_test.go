package requirements

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"testing"
)

func Test0045_1(t *testing.T) {
	t.Parallel()
	t.Run("0045.1.1 a newer merge cancels the run", func(t *testing.T) {
		s := newShipping(t)
		s.store.turns("RUN", "COMPLETE", "CANCELED")
		s.store.find("ciBuildRuns", "RUN").Attributes["cancelReason"] = "AUTOMATICALLY_BY_NEWER_BUILD"
		out, code := s.runs(t)
		sees(t, out, code, 1, "Xcode Cloud run 7 of "+s.head(t)[:7]+" is CANCELED", "run ship again")
		writesText(t, s.app, "later.txt", "later")
		s.merges(t, "later")
		s.builds(t, 8)
		out, code = s.runs(t)
		sees(t, out, code, 0, "Done: iOS 1.3 build 8", "Done: macOS 1.3 submitted for review")
	})
	t.Run("0045.1.2 the release changes after that", func(t *testing.T) {
		s := newShipping(t)
		s.store.turns("RUN", "COMPLETE", "CANCELED")
		s.store.find("ciBuildRuns", "RUN").Attributes["cancelReason"] = "AUTOMATICALLY_BY_NEWER_BUILD"
		s.changes(t)
		s.builds(t, 8)
		out, code := s.runs(t, "commit:main~1", "wait:5")
		sees(t, out, code, 1, "Xcode Cloud run 7", "ended CANCELED")
		hasOnly(t, s.store.sent())
	})
	t.Run("0045.1.3 a merge of words alone", func(t *testing.T) {
		s := newShipping(t)
		writesText(t, s.app, "fastlane/metadata/en-US/keywords.txt", "newer")
		s.merges(t, "newer words")
		s.builds(t, 8)
		out, code := s.runs(t)
		sees(t, out, code, 0, "Release 1.3 from "+s.head(t)[:7], "Done: iOS 1.3 build 8")
		for _, version := range s.store.kept(func(one *record) bool { return one.says("versionString") == "1.3" && one.Type == "appStoreVersions" }) {
			s.store.holds(t, "appStoreVersionLocalizations", version.ID+"-EN", "keywords", "newer")
		}
	})
	t.Run("0045.1.4 TestFlight still waits", func(t *testing.T) {
		s := newShipping(t)
		for _, id := range []string{"RUN TestFlight External Testing - iOS", "RUN"} {
			for _, one := range s.store.kept(func(one *record) bool { return one.ID == id }) {
				one.Attributes["executionProgress"], one.Attributes["completionStatus"] = "RUNNING", nil
			}
		}
		out, code := s.runs(t)
		sees(t, out, code, 0, "Done: iOS 1.3 build 7", "Done: iOS 1.3 submitted for review")
	})
}

func Test0045_2(t *testing.T) {
	t.Parallel()
	t.Run("0045.2.1 a build for internal testing", func(t *testing.T) {
		s := newShipping(t)
		s.store.find("builds", "IOS-build-7").Attributes["buildAudienceType"] = "INTERNAL_ONLY"
		out, code := s.runs(t)
		sees(t, out, code, 1, "the iOS build is for internal testing only")
		// Nothing has built this commit, so the workflow tells what will.
		s.changes(t)
		s.store.find("ciWorkflows", "WORKFLOW").Attributes["actions"] = archives("INTERNAL_ONLY")
		out, code = s.runs(t)
		sees(t, out, code, 1, "workflow builds IOS for internal testing only")
		hasOnly(t, s.store.sent())
	})
	t.Run("0045.2.2 an earlier version in review", func(t *testing.T) {
		s := newShipping(t)
		s.store.find("appStoreVersions", "MAC_OS-1.3").Attributes["appVersionState"] = "IN_REVIEW"
		out, code := s.runs(t)
		sees(t, out, code, 1, "macOS 1.3 cannot open while macOS 1.2 is IN_REVIEW")
		hasOnly(t, s.store.sent())
	})
}

func Test0045_3(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	writesText(t, s.app, "fastlane/screenshots.json", strings.Replace(storeSizes, `{"folder": "iphone"}`, `{"folder": "iphone"}, {"folder": "air"}`, 1))
	draws(t, s, "air", 1)
	s.merges(t, "a second size")
	s.builds(t, 8)
	t.Run("0045.3.1 pictures that fit", func(t *testing.T) {
		s.store.turns("RUN-8", "RUNNING", nil)
		out, code := s.runs(t)
		sees(t, out, code, 1, "Done: iOS 1.3 pictures")
		var names []string
		for _, one := range s.store.kept(func(one *record) bool { return one.Type == "appScreenshots" }) {
			names = append(names, one.says("fileName"))
		}
		sees(t, strings.Join(names, " "), 0, 0, "10-iphone-01-open.png", "11-air-1.png")
		s.store.sent()
		out, code = s.runs(t)
		sees(t, out, code, 1, "Already done: iOS 1.3 pictures")
		hasOnly(t, s.store.sent())
	})
	t.Run("0045.3.2 too many pictures", func(t *testing.T) {
		draws(t, s, "air", 10)
		s.merges(t, "ten more pictures")
		out, code := s.runs(t)
		sees(t, out, code, 1, "iphone and air put 11 pictures in one set")
		hasOnly(t, s.store.sent())
	})
}

// draws saves this many pictures of a size that Apple keeps with the other iPhone's.
func draws(t *testing.T, s shipping, size string, count int) {
	t.Helper()
	for number := 1; number <= count; number++ {
		picture := image.NewGray(image.Rect(0, 0, 1290, 2796))
		picture.Pix[0] = uint8(number)
		writesText(t, s.app, filepath.Join("marketing/releases/1.3", size, "about.txt"), "pictures")
		writesPNG(t, filepath.Join(s.app, "marketing/releases/1.3", size, fmt.Sprintf("%d.png", number)), picture)
	}
}
