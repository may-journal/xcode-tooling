package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// coverageStandIn is a fake xcrun that logs each call, exports the attachments
// COVERAGE_MANIFEST lists, and prints a report naming its arguments.
const coverageStandIn = `#!/bin/sh
echo "$*" >>"$COVERAGE_LOG"
case "$*" in
"xcresulttool export attachments"*)
	out=$(printf '%s' "$*" | sed 's/.*--output-path //')
	printf '%s' "$COVERAGE_MANIFEST" >"$out/manifest.json"
	;;
"llvm-cov report"*) echo "TOTAL 100 25 75.00%" ;;
esac
`

// scopeManifest lists a launch and a test profile from the scope, and a screenshot it did not attach.
const scopeManifest = `[{"attachments": [
	{"exportedFileName": "A1", "suggestedHumanReadableName": "storybook-coverage-launch-7-0_0_ID.profraw"},
	{"exportedFileName": "B2", "suggestedHumanReadableName": "storybook-coverage-test-7-1-0--test0001_1--_0_ID.profraw"},
	{"exportedFileName": "C3", "suggestedHumanReadableName": "Screenshot_0_ID.png"}
]}]`

// coverageRun runs line-coverage.sh over a bundle that attached manifest, then args.
// It returns the output, the exit code and the xcrun calls.
func coverageRun(t *testing.T, manifest string, args ...string) (string, int, string) {
	t.Helper()
	bin := t.TempDir()
	mustDo(t, os.WriteFile(filepath.Join(bin, "xcrun"), []byte(coverageStandIn), 0o755))
	logged := filepath.Join(bin, "calls")
	mustDo(t, os.WriteFile(logged, nil, 0o644))
	app := appCheckout(t, map[string]string{"run.xcresult/Info.plist": ""})
	script, err := filepath.Abs(filepath.Join("..", "ci_scripts", "line-coverage.sh"))
	mustDo(t, err)
	env := []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "COVERAGE_LOG=" + logged, "COVERAGE_MANIFEST=" + manifest}
	out, code := runTool(t, app, env, "sh", append([]string{script, "run.xcresult"}, args...)...)
	calls, err := os.ReadFile(logged)
	mustDo(t, err)
	return out, code, string(calls)
}

// callTo is the logged call that starts with prefix, or "".
func callTo(calls, prefix string) string {
	for _, line := range strings.Split(calls, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func Test0015_1(t *testing.T) {
	t.Parallel()
	out, code, calls := coverageRun(t, scopeManifest, "App.app/App.debug.dylib", "src")
	sees(t, out, code, 0, "TOTAL 100 25 75.00%", "merged 2 profiles from run.xcresult")
	merge := callTo(calls, "llvm-profdata merge")
	if !strings.Contains(merge, "/A1") || !strings.Contains(merge, "/B2") || strings.Contains(merge, "/C3") {
		t.Errorf("merge took other than the scope's two profiles: %s", merge)
	}
	report := callTo(calls, "llvm-cov report")
	if !strings.HasSuffix(report, "App.app/App.debug.dylib src") {
		t.Errorf("report is not of the binary over the sources: %s", report)
	}
}

func Test0015_2(t *testing.T) {
	t.Parallel()
	_, code, calls := coverageRun(t, scopeManifest, "App", "src", "/src/Storybook/")
	report := callTo(calls, "llvm-cov report")
	if code != 0 || !strings.Contains(report, "-ignore-filename-regex=/src/Storybook/") {
		t.Errorf("exit %d; report does not leave out the pattern: %s", code, report)
	}
}

func Test0015_3(t *testing.T) {
	t.Parallel()
	none := `[{"attachments": [{"exportedFileName": "C3", "suggestedHumanReadableName": "Screenshot_0_ID.png"}]}]`
	out, code, calls := coverageRun(t, none, "App", "src")
	sees(t, out, code, 65, "run.xcresult holds no coverage scope profiles")
	if merge := callTo(calls, "llvm-profdata"); merge != "" {
		t.Errorf("the run merged with no profiles: %s", merge)
	}
}

func Test0015_4(t *testing.T) {
	t.Parallel()
	out, code, calls := coverageRun(t, `[{"attachments": [`, "App", "src")
	sees(t, out, code, 70, "the export of run.xcresult has no readable manifest")
	if merge := callTo(calls, "llvm-profdata"); merge != "" {
		t.Errorf("the run merged from an unreadable manifest: %s", merge)
	}
}
