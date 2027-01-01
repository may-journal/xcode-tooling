package requirements

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func Test0043_1(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	for state, says := range map[string]string{
		inReview:                    "iOS 1.3 is WAITING_FOR_REVIEW",
		"REJECTED":                  "macOS 1.3 is REJECTED",
		"PENDING_DEVELOPER_RELEASE": "only the owner can press Release",
	} {
		s.puts(state)
		out, code := s.runs(t, "only_tag:true")
		sees(t, out, code, 0, "No tag yet", says)
		is(t, "the tags", s.tags(t), "")
	}
}

func Test0043_2(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	shipped := s.head(t)
	s.puts(released)
	// A merge after the release must not move the tag.
	writesText(t, s.app, "later.txt", "later")
	s.merges(t, "later")
	s.store.cloudRun("RUN-8", 8, s.head(t))
	t.Run("0043.2.1 a dry run tags nothing", func(t *testing.T) {
		out, code := s.runs(t, "only_tag:true", "dry_run:true")
		sees(t, out, code, 0, "Would do: tag v1.3 at "+shipped[:7], "Would do: pull request for version 1.3.1")
		is(t, "the tags", s.tags(t), "")
		is(t, "what GitHub was asked", s.asked(t), "")
	})
	t.Run("0043.2.2 the shared workflow tags the released commit", func(t *testing.T) {
		out, code := s.runsWorkflow(t, "SINCE="+shipped)
		sees(t, out, code, 0, "Done: tag v1.3 at "+shipped[:7], "Done: pull request for version 1.3.1")
		is(t, "the tags", s.tags(t), shipped+" commit\trefs/tags/v1.3")
		s.raised(t)
	})
	t.Run("0043.2.3 a second run has nothing to do", func(t *testing.T) {
		before := s.asked(t)
		out, code := s.runs(t, "only_tag:true")
		sees(t, out, code, 0, "Already done: tag v1.3", "Already done: pull request for version 1.3.1")
		is(t, "what GitHub was asked", s.asked(t), before)
	})
	hasOnly(t, s.store.sent())
}

func Test0043_3(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	shipped := s.head(t)
	s.puts(released)
	writesText(t, s.app, "marketing/releases/1.4.json", `{"release": "1.4", "features": []}`)
	s.merges(t, "the next release")
	s.store.version("IOS", "1.4", inReview)
	s.store.version("MAC_OS", "1.4", inReview)
	writesText(t, s.state, "refusal", "GraphQL: Resource not accessible by integration")
	t.Run("0043.3.1 the released version gets its tag", func(t *testing.T) {
		out, _ := s.runs(t, "only_tag:true")
		sees(t, out, 0, 0, "Done: tag v1.3 at "+shipped[:7], "No tag yet: iOS 1.4 is "+inReview)
		is(t, "the tags", s.tags(t), shipped+" commit\trefs/tags/v1.3")
	})
	t.Run("0043.3.2 GitHub refuses its pull request", func(t *testing.T) {
		out, code := s.runs(t, "only_tag:true")
		sees(t, out, code, 1, "Resource not accessible by integration", "No tag yet: iOS 1.4 is "+inReview)
	})
}

func Test0043_4(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	s.puts(released)
	// Apple reads 1.3.0 as 1.3, so this app still needs the next version.
	writesText(t, s.app, "project.yml", "settings:\n  MARKETING_VERSION: 1.3.0\n")
	s.merges(t, "the long form of the version")
	writesText(t, s.state, "refusal", "GraphQL: Resource not accessible by integration")
	t.Run("0043.4.1 GitHub refuses the pull request", func(t *testing.T) {
		out, code := s.runs(t, "only_tag:true")
		sees(t, out, code, 1, "Resource not accessible by integration")
	})
	t.Run("0043.4.2 a later run keeps the one issue", func(t *testing.T) {
		mustDo(t, os.Remove(filepath.Join(s.state, "refusal")))
		out, code := s.runs(t, "only_tag:true")
		sees(t, out, code, 0, "Done: pull request for version 1.3.1")
		if made := strings.Count(s.asked(t), "issue create"); made != 1 {
			t.Errorf("the two runs opened %d issues:\n%s", made, s.asked(t))
		}
	})
}

func Test0043_5(t *testing.T) {
	t.Parallel()
	s := submitted(t)
	s.puts(released)
	gitIn(t, s.app, "push", "--quiet", "origin", "HEAD:refs/tags/v1.3.0")
	before := s.tags(t)
	out, code := s.runs(t, "only_tag:true")
	sees(t, out, code, 0, "Already done: tag v1.3")
	is(t, "the tags", s.tags(t), before)
}

func Test0043_6(t *testing.T) {
	t.Parallel()
	s := newShipping(t)
	mustDo(t, os.RemoveAll(filepath.Join(s.app, "marketing")))
	s.merges(t, "no release file")
	// Nobody has set up Xcode Cloud for this app either.
	s.store.records = s.store.kept(func(one *record) bool { return one.Type != "ciProducts" })
	out, code := s.runsWorkflow(t)
	sees(t, out, code, 0, "Nothing to ship: main has no release file yet")
	out, code = s.runs(t)
	sees(t, out, code, 1)
	hasOnly(t, s.store.sent())
}

// submitted has 1.3 in review, as the first run leaves it.
func submitted(t *testing.T) shipping {
	t.Helper()
	s := newShipping(t)
	out, code := s.runs(t)
	sees(t, out, code, 0)
	s.store.sent()
	return s
}

// runsWorkflow runs the shared workflow's own command and looks for a build only once. Without more of an environment, it
// is the run that follows an Apple release.
func (s shipping) runsWorkflow(t *testing.T, more ...string) (string, int) {
	t.Helper()
	file, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "ship.yml"))
	mustDo(t, err)
	command := regexp.MustCompile(`(?m)^ +run: (fastlane .*)$`).FindSubmatch(file)
	if command == nil {
		t.Fatal("ship.yml runs no lane")
	}
	script := filepath.Join(s.state, "fastlane-step")
	mustDo(t, os.WriteFile(script, append(command[1], " wait:0 every:0"...), 0o644))
	env := []string{"RELEASE=", "COMMIT=", "SINCE=", "DRY_RUN=false", "PART=only_tag"}
	return s.calls(t, append(env, more...), "sh", script)
}

// raised fails the test unless the pull request's commit changes the version alone, with an entry for it.
func (s shipping) raised(t *testing.T) {
	t.Helper()
	sees(t, s.asked(t), 0, 0, "ref=refs/heads/fix/version-1.3.1", "issue create", "--base main --head fix/version-1.3.1")
	body, err := os.ReadFile(filepath.Join(s.state, "commit"))
	mustDo(t, err)
	var sent struct {
		Variables struct {
			Input struct {
				FileChanges struct {
					Additions []struct{ Path, Contents string }
				}
			}
		}
	}
	mustDo(t, json.Unmarshal(body, &sent))
	changed := ""
	for _, one := range sent.Variables.Input.FileChanges.Additions {
		text, err := base64.StdEncoding.DecodeString(one.Contents)
		mustDo(t, err)
		changed += strings.Split(one.Path, "/")[0] + ":\n" + string(text)
	}
	sees(t, changed, 0, 0, "project.yml:\nsettings:\n  MARKETING_VERSION: \"1.3.1\"\n", "changelog:\n### ", "the app is version 1.3.1")
}
