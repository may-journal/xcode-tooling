package requirements

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	inReview = "WAITING_FOR_REVIEW"
	released = "READY_FOR_DISTRIBUTION"

	// newestFile is the release file of the version that the lane ships.
	newestFile = "marketing/releases/1.3.json"
)

// fakeGitHub answers the gh calls that the lane makes, and logs each one. Its branches are the origin's own.
const fakeGitHub = `#!/bin/sh
echo "$*" >> "$GH_STATE/calls"
case "$1 $2" in
"repo view") echo example/app ;;
"issue create") printf '[{"title":"%s","url":"https://github.com/example/app/issues/5"}]' "$4" > "$GH_STATE/issues"; echo https://github.com/example/app/issues/5 ;;
"issue list") cat "$GH_STATE/issues" 2>/dev/null || echo "[]" ;;
"pr list") cat "$GH_STATE/pull" 2>/dev/null || true ;;
"pr create")
  if cat "$GH_STATE/refusal" >&2 2>/dev/null; then exit 1; fi
  echo https://github.com/example/app/pull/6 > "$GH_STATE/pull" ;;
"api graphql") cat > "$GH_STATE/commit" ;;
esac
`

// shipping is an app with a release file on main, its repo's origin, and the stand-ins for Apple and GitHub.
type shipping struct {
	app, origin, state string
	store              *appStore
}

// newShipping has 1.2 in the App Store, and a build of the commit that brought the file of 1.3 to main.
func newShipping(t *testing.T) shipping {
	t.Helper()
	store := example(t, released)
	for _, id := range []string{"IOS-1.3", "MAC_OS-1.3"} {
		store.find("appStoreVersions", id).Attributes["versionString"] = "1.2"
	}
	store.after = store.reacts
	app := laneApp(t, map[string]string{
		"fastlane/screenshots.json":                 storeSizes,
		"fastlane/metadata/en-US/release_notes.txt": "It shows more things.\n",
		"marketing/releases/1.2.json":               `{"release": "1.2", "features": []}`,
		"marketing/releases/1.3.json":               releaseFile,
		"project.yml":                               "settings:\n  MARKETING_VERSION: \"1.3\"\n",
		"changelog/first.md":                        "### 2026.01.01.0900\n",
	})
	storePictures(t, filepath.Join(app, "marketing/releases/1.3"))
	s := shipping{app, t.TempDir(), t.TempDir(), store}
	gitIn(t, s.origin, "init", "--quiet", "--bare", "--initial-branch=main")
	gitIn(t, app, "init", "--quiet", "--initial-branch=main")
	gitIn(t, app, "remote", "add", "origin", s.origin)
	s.merges(t, "release")
	store.add("ciProducts", "PRODUCT", map[string]any{}).link("app", "apps", "APP")
	store.add("ciWorkflows", "WORKFLOW", map[string]any{"name": "Build and TestFlight (main)", "actions": archives("APP_STORE_ELIGIBLE")}).
		link("ciProduct", "ciProducts", "PRODUCT")
	// An app in the store has a second App Info, which nobody can edit.
	store.add("appInfos", "LIVE", map[string]any{"state": released}).link("app", "apps", "APP")
	store.cloudRun("RUN", 7, s.head(t))
	for _, build := range []string{"IOS-build-7", "MAC_OS-build-7"} {
		store.find("builds", build).link("buildRun", "ciBuildRuns", "RUN")
	}
	mustDo(t, os.WriteFile(filepath.Join(s.state, "gh"), []byte(fakeGitHub), 0o755))
	return s
}

// merges puts everything in the app on the origin's main.
func (s shipping) merges(t *testing.T, subject string) {
	t.Helper()
	gitIn(t, s.app, "add", ".")
	gitIn(t, s.app, "commit", "--quiet", "--message="+subject)
	gitIn(t, s.app, "push", "--quiet", "origin", "main")
}

func (s shipping) head(t *testing.T) string {
	t.Helper()
	return strings.TrimSpace(gitOut(t, s.app, "rev-parse", "HEAD"))
}

// runs starts the lane, looking for the build only once.
func (s shipping) runs(t *testing.T, words ...string) (string, int) {
	t.Helper()
	t.Logf("fastlane ship %s", strings.Join(words, " "))
	return s.calls(t, nil, "fastlane", append([]string{"ship", "wait:0", "every:0"}, words...)...)
}

// calls runs a command that finds the stand-in for gh before any real one.
func (s shipping) calls(t *testing.T, env []string, command string, words ...string) (string, int) {
	t.Helper()
	env = append(env, "GH_STATE="+s.state, "PATH="+s.state+":"+os.Getenv("PATH"))
	return runKeyed(t, s.app, s.store, env, command, words...)
}

// asked is what the lane asked GitHub to change.
func (s shipping) asked(t *testing.T) string {
	t.Helper()
	calls, _ := os.ReadFile(filepath.Join(s.state, "calls"))
	kept := ""
	for line := range strings.Lines(string(calls)) {
		if strings.Contains(line, "create") || strings.HasPrefix(line, "api") {
			kept += line
		}
	}
	return kept
}

func (s shipping) tags(t *testing.T) string {
	t.Helper()
	return strings.TrimSpace(gitOut(t, s.origin, "for-each-ref", "refs/tags"))
}

// puts gives the version of each platform that the lane opened this state, as Apple does in its own time.
func (s shipping) puts(state string) {
	for _, one := range s.store.records {
		if one.Type == "appStoreVersions" && one.says("versionString") == "1.3" {
			one.Attributes["appVersionState"] = state
		}
	}
}

// changes merges a new headline, which makes it a newer release.
func (s shipping) changes(t *testing.T) {
	t.Helper()
	writesText(t, s.app, newestFile, strings.Replace(readsText(t, s.app, newestFile), "Open, and ", "Open, and then ", 1))
	s.merges(t, "the release again")
}

// holdsBack leaves each version in a submission that nobody sent, as a run does that Apple stopped there.
func (s shipping) holdsBack() {
	s.puts("READY_FOR_REVIEW")
	for _, one := range s.store.records {
		if one.Type == "reviewSubmissions" {
			one.Attributes["state"] = "READY_FOR_REVIEW"
		}
	}
}

// cloudRun adds a run of the app's Xcode Cloud workflow, which ended well.
func (s *appStore) cloudRun(id string, number int, commit string) {
	s.add("ciBuildRuns", id, map[string]any{"number": number, "sourceCommit": map[string]any{"commitSha": commit}}).
		link("workflow", "ciWorkflows", "WORKFLOW")
	for _, step := range []string{"Archive - iOS", "Archive - macOS", "TestFlight External Testing - iOS"} {
		s.add("ciBuildActions", id+" "+step, map[string]any{"name": step}).link("buildRun", "ciBuildRuns", id)
	}
	s.turns(id, "COMPLETE", "SUCCEEDED")
}

// turns brings a run and each of its steps to a state. ended is nil for one that has not ended.
func (s *appStore) turns(id, progress string, ended any) {
	for _, one := range append(s.leads(s.find("ciBuildRuns", id), "actions"), s.find("ciBuildRuns", id)) {
		one.Attributes["executionProgress"], one.Attributes["completionStatus"] = progress, ended
	}
}

// builds has Xcode Cloud build what main holds now.
func (s shipping) builds(t *testing.T, number int) {
	t.Helper()
	run := fmt.Sprintf("RUN-%d", number)
	s.store.cloudRun(run, number, s.head(t))
	for _, platform := range []string{"IOS", "MAC_OS"} {
		s.store.build(platform, number).link("buildRun", "ciBuildRuns", run)
	}
}

// archives are the steps of a workflow that builds for these testers.
func archives(audience string) []any {
	return []any{
		map[string]any{"actionType": "ARCHIVE", "platform": "IOS", "buildDistributionAudience": audience},
		map[string]any{"actionType": "ARCHIVE", "platform": "MACOS", "buildDistributionAudience": "APP_STORE_ELIGIBLE"},
	}
}

// reacts changes what Apple changes by itself once a write is in.
func (s *appStore) reacts(write string, kept *record) {
	switch write {
	case "POST /v1/appStoreVersions":
		kept.Attributes["appVersionState"] = ready
		s.late = kept.ID
		s.add("appStoreVersionLocalizations", kept.ID+"-EN", map[string]any{"locale": "en-US"}).link("appStoreVersion", "appStoreVersions", kept.ID)
	case "POST /v1/reviewSubmissions":
		kept.Attributes["state"] = "READY_FOR_REVIEW"
	case "POST /v1/reviewSubmissionItems":
		s.find("appStoreVersions", kept.linked("appStoreVersion")).Attributes["appVersionState"] = "READY_FOR_REVIEW"
	default:
		s.submits(kept)
	}
}

// submits hands the versions in a submission to App Review, and locks the App Info that they share.
func (s *appStore) submits(kept *record) {
	if kept.Type != "reviewSubmissions" {
		return
	}
	kept.Attributes["state"] = inReview
	s.find("appInfos", "INFO").Attributes["state"] = inReview
	for _, item := range s.leads(kept, "items") {
		s.find("appStoreVersions", item.linked("appStoreVersion")).Attributes["appVersionState"] = inReview
	}
}
