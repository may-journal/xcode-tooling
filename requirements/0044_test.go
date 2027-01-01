package requirements

import "testing"

func Test0044_1(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	t.Run("0044.1.1 the same release", func(t *testing.T) {
		s.holdsBack()
		out, code := s.runs(t)
		sees(t, out, code, 0, "Done: iOS 1.3 submitted for review", "Done: macOS 1.3 submitted for review")
		hasCount(t, s.store.sent(), map[string]int{"PATCH /v1/reviewSubmissions/": 2, "POST": 0})
	})
	t.Run("0044.1.2 a release that changed since", func(t *testing.T) {
		s.holdsBack()
		old := s.head(t)[:7]
		writesText(t, s.app, "fastlane/metadata/en-US/keywords.txt", "newer")
		s.changes(t)
		out, code := s.runs(t)
		sees(t, out, code, 1, "iOS 1.3 waits in a submission with the build of "+old, "the release is now "+s.head(t)[:7])
		hasOnly(t, s.store.sent())
	})
}

func Test0044_2(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	s.puts(released)
	writesText(t, s.app, "project.yml", "settings:\n  MARKETING_VERSION: 1.3.1\n")
	s.changes(t)
	out, code := s.runs(t, "only_submit:true")
	sees(t, out, code, 0, "Already done: iOS 1.3 words", "Already done: macOS 1.3 submitted for review")
	hasOnly(t, s.store.sent())
	is(t, "the tags", s.tags(t), "")
	is(t, "what GitHub was asked", s.asked(t), "")
}

func Test0044_3(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	// A fix of the app's code ships with commit:, and the release file stays as it is.
	writesText(t, s.app, "later.txt", "later")
	s.merges(t, "a fix")
	s.store.find("ciBuildRuns", "RUN").Attributes["sourceCommit"] = map[string]any{"commitSha": s.head(t)}
	out, code := s.runs(t, "commit:main")
	sees(t, out, code, 0, "Done: iOS 1.3 submitted for review")
	s.store.sent()
	t.Run("0044.3.1 a later commit of the same release", func(t *testing.T) {
		out, code := s.runs(t, "only_submit:true")
		sees(t, out, code, 0, "Already done: iOS 1.3 submitted for review")
	})
	t.Run("0044.3.2 a changed release", func(t *testing.T) {
		old := s.head(t)[:7]
		s.changes(t)
		out, code := s.runs(t, "only_submit:true")
		sees(t, out, code, 1, "iOS 1.3 is in review with the build of "+old, "the release is now "+s.head(t)[:7])
	})
	hasOnly(t, s.store.sent())
}
