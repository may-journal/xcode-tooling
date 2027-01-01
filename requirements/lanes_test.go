package requirements

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// laneFile is an app's lane file, which imports this repo's lanes at a tag as every app does.
const laneFile = `import_from_git(url: %q, branch: "v1", path: "fastlane/Fastfile")
`

// laneApp is an app whose lanes come from a clone of this repo's own, with a listing in its fastlane folder.
func laneApp(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("fastlane"); err != nil {
		t.Skip("the lanes run with fastlane, which this machine lacks")
	}
	tools := t.TempDir()
	mustDo(t, os.CopyFS(filepath.Join(tools, "fastlane"), os.DirFS(filepath.Join("..", "fastlane"))))
	gitIn(t, tools, "init", "--quiet", "--initial-branch=main")
	gitIn(t, tools, "add", ".")
	gitIn(t, tools, "commit", "--quiet", "--message=tools")
	gitIn(t, tools, "-c", "tag.gpgsign=false", "tag", "v1")
	all := map[string]string{
		"fastlane/Appfile":                                    `app_identifier("com.example.app")` + "\n" + `team_id("TEAM")`,
		"fastlane/metadata/en-US/name.txt":                    "Example\n",
		"fastlane/metadata/en-US/subtitle.txt":                "Shows things\n",
		"fastlane/metadata/en-US/keywords.txt":                "example\n",
		"fastlane/metadata/copyright.txt":                     "2026 Example\n",
		"fastlane/metadata/en-US/support_url.txt":             "https://example.com\n",
		"fastlane/metadata/review_information/notes.txt":      "No sign-in.\n",
		"fastlane/metadata/review_information/first_name.txt": "Ann\n",
		"fastlane/age_rating.json":                            `{"gambling": false}`,
	}
	for name, body := range files {
		all[name] = body
	}
	all["fastlane/Fastfile"] = fmt.Sprintf(laneFile, tools) + all["fastlane/Fastfile"]
	return appCheckout(t, all)
}

// runLane runs a lane against the stand-in, with a key made for the test, so Apple would refuse a call that got away.
func runLane(t *testing.T, app string, store *appStore, words ...string) (string, int) {
	t.Helper()
	return runKeyed(t, app, store, nil, "fastlane", words...)
}

// runKeyed runs a command that starts a lane, with more of an environment.
func runKeyed(t *testing.T, app string, store *appStore, env []string, command string, words ...string) (string, int) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	mustDo(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	mustDo(t, err)
	return runTool(t, app, append([]string{
		"HOME=" + t.TempDir(), "LC_ALL=en_US.UTF-8", "FASTLANE_SKIP_UPDATE_CHECK=1", "FASTLANE_OPT_OUT_USAGE=1",
		"FASTLANE_DISABLE_COLORS=1", "FASTLANE_SKIP_DOCS=1", "FASTLANE_HIDE_GITHUB_ISSUES=1",
		"SPACESHIP_PROXY=" + store.proxy, "SPACESHIP_PROXY_SSL_VERIFY_NONE=1", "HTTPS_PROXY=" + store.proxy,
		"ASC_KEY_ID=KEY", "ASC_ISSUER_ID=ISSUER",
		"ASC_PRIVATE_KEY=" + string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	}, env...), command, words...)
}

// example gives the stand-in an app with a version of each platform in one state, and a valid build of each.
func example(t *testing.T, state string) *appStore {
	t.Helper()
	store := openAppStore(t)
	store.add("apps", "APP", map[string]any{"name": "Example", "bundleId": "com.example.app"})
	store.add("appInfos", "INFO", map[string]any{"state": "PREPARE_FOR_SUBMISSION"}).link("app", "apps", "APP")
	store.add("appInfoLocalizations", "INFO-EN", map[string]any{"locale": "en-US", "name": "Old", "subtitle": "Old"}).link("appInfo", "appInfos", "INFO")
	store.add("ageRatingDeclarations", "AGE", map[string]any{"gambling": nil}).link("appInfo", "appInfos", "INFO")
	for _, platform := range []string{"IOS", "MAC_OS"} {
		store.version(platform, "1.3", state)
		store.add("preReleaseVersions", platform+"-train", map[string]any{"platform": platform, "version": "1.3"})
		store.build(platform, 7)
	}
	return store
}

// version adds a version with its English words.
func (s *appStore) version(platform, number, state string) *record {
	id := platform + "-" + number
	s.add("appStoreVersionLocalizations", id+"-EN", map[string]any{"locale": "en-US"}).link("appStoreVersion", "appStoreVersions", id)
	return s.add("appStoreVersions", id, map[string]any{"platform": platform, "versionString": number, "appVersionState": state}).
		link("app", "apps", "APP")
}

// build adds a valid build of 1.3.
func (s *appStore) build(platform string, number int) *record {
	return s.add("builds", fmt.Sprintf("%s-build-%d", platform, number),
		map[string]any{"version": fmt.Sprint(number), "processingState": "VALID", "expired": false,
			"buildAudienceType": "APP_STORE_ELIGIBLE"}).
		link("app", "apps", "APP").link("preReleaseVersion", "preReleaseVersions", platform+"-train")
}

// hasCount fails the test unless each pattern fits this many writes.
func hasCount(t *testing.T, writes []string, want map[string]int) {
	t.Helper()
	for pattern, count := range want {
		if got := len(regexp.MustCompile("(?m)"+pattern).FindAllString(strings.Join(writes, "\n"), -1)); got != count {
			t.Errorf("App Store Connect got %d of %s, want %d:\n  %s", got, pattern, count, strings.Join(writes, "\n  "))
		}
	}
}

// hasOnly fails the test unless the writes are these.
func hasOnly(t *testing.T, writes []string, want ...string) {
	t.Helper()
	if !slices.Equal(writes, want) {
		t.Errorf("App Store Connect got\n  %s\nwant\n  %s", strings.Join(writes, "\n  "), strings.Join(want, "\n  "))
	}
}
