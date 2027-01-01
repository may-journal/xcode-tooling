package requirements

import (
	"encoding/json"
	"strings"
	"testing"
)

func Test0046_1(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	writesText(t, s.app, "fastlane/metadata/en-US/keywords.txt", "newer")
	s.merges(t, "newer store words")
	s.builds(t, 8)
	shipped := s.head(t)[:7]
	// Apple stops the first run halfway, which leaves the version open with its build.
	s.store.refuses["POST /v1/reviewSubmissionItems"] = "The app data usages are missing."
	out, code := s.runs(t)
	sees(t, out, code, 1, "Done: macOS 1.3 words")
	clear(s.store.refuses)
	s.store.sent()
	t.Run("0046.1.1 a merge of website words", func(t *testing.T) {
		for state, says := range map[string]string{
			ready:      "Left as it is: iOS 1.3 is " + ready,
			inReview:   "macOS 1.3 is " + inReview,
			"REJECTED": "iOS 1.3 is REJECTED",
			released:   "Nothing to send",
		} {
			s.puts(state)
			s.rewords(t, newestFile, "Merged while "+state)
			out, code := s.pushes(t)
			sees(t, out, code, 0, "Release 1.3 from "+shipped, "Nothing to send", says)
			hasOnly(t, s.store.sent())
		}
	})
	t.Run("0046.1.2 a hand start goes on", func(t *testing.T) {
		s.puts(ready)
		out, code := s.runs(t, "only_submit:true")
		sees(t, out, code, 0, "Release 1.3 from "+shipped, "Done: iOS 1.3 submitted for review", "Done: macOS 1.3 submitted for review")
		for _, version := range s.store.kept(func(one *record) bool { return one.says("versionString") == "1.3" && one.Type == "appStoreVersions" }) {
			s.store.holds(t, "appStoreVersionLocalizations", version.ID+"-EN", "keywords", "newer")
			is(t, "the build of "+version.ID, version.linked("build"), version.says("platform")+"-build-8")
		}
		s.store.sent()
		out, code = s.runs(t, "only_submit:true")
		sees(t, out, code, 0, "Already done: iOS 1.3 submitted for review")
		// A commit that the owner names ships, whatever the push changed.
		out, code = s.runs(t, "only_submit:true", "commit:"+shipped, "since:"+s.head(t))
		sees(t, out, code, 0, "Already done: iOS 1.3 submitted for review")
		hasOnly(t, s.store.sent())
	})
}

func Test0046_2(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*testing.T, shipping){
		"0046.2.1 a feature": func(t *testing.T, s shipping) {
			file := readsText(t, s.app, newestFile)
			writesText(t, s.app, newestFile, strings.Replace(file, `"saved", "show": [`, `"saved", "show": ["store", `, 1))
		},
		"0046.2.1 a headline": func(t *testing.T, s shipping) {
			writesText(t, s.app, newestFile, strings.Replace(readsText(t, s.app, newestFile), "Open, and read.", "Open it.", 1))
		},
		"0046.2.1 a picture": func(t *testing.T, s shipping) { draws(t, s, "iphone", 1) },
	} {
		t.Run(name, func(t *testing.T) {
			s := submitted(t)
			old := s.head(t)[:7]
			change(t, s)
			s.rewords(t, newestFile, "With the change")
			out, code := s.pushes(t)
			says := "iOS 1.3 is in review with the build of " + old + ", and the release is now " + s.head(t)[:7]
			sees(t, out, code, 1, says)
			// More website words leave the run with the commit that made the change.
			s.rewords(t, newestFile, "After the change")
			s.merges(t, "website words")
			out, code = s.runs(t, "only_submit:true")
			sees(t, out, code, 1, says)
			hasOnly(t, s.store.sent())
		})
	}
}

func Test0046_3(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	writesText(t, s.app, "marketing/releases/1.2.json", `{"release": "1.2", "features": [{"headline": "Older.", "show": ["store"]}]}`)
	out, code := s.pushes(t)
	sees(t, out, code, 0, "Nothing to send", "iOS 1.3 is not on App Store Connect")
	hasOnly(t, s.store.sent())
}

// rewords gives a release file new words for the website alone. It also writes the file's keys in another order.
func (s shipping) rewords(t *testing.T, file, words string) {
	t.Helper()
	var held map[string]any
	mustDo(t, json.Unmarshal([]byte(readsText(t, s.app, file)), &held))
	held["website"] = map[string]any{"title": words}
	text, err := json.Marshal(held)
	mustDo(t, err)
	writesText(t, s.app, file, string(text))
}

// pushes merges what the app holds, and runs the shared workflow as that push does.
func (s shipping) pushes(t *testing.T) (string, int) {
	t.Helper()
	before := s.head(t)
	s.merges(t, "a push")
	return s.runsWorkflow(t, "PART=only_submit", "SINCE="+before)
}
