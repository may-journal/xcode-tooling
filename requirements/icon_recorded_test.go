package requirements

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// recordsWith names the variable that holds a command to record in place of testing.
const recordsWith = "ICON_RECORD"

// iconSumsFile is the Go file that holds the recording.
const iconSumsFile = `package requirements

// iconSums is the checksum of what each case in iconCases leaves. ICON_RECORD writes this file, and the first
// recording came from the Python tool that Swift replaced.
var iconSums = %s
`

// iconRun is what one run left: its exit code, its output and every file in the app's folder.
type iconRun struct {
	code           int
	stdout, stderr string
	files          map[string]string
}

// String spells out every byte the run left.
func (run iconRun) String() string {
	return fmt.Sprintf("exit %d\nstdout %q\nstderr %q\nfiles %q", run.code, run.stdout, run.stderr, run.files)
}

// sum is a checksum of every byte the run left.
func (run iconRun) sum() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(run.String()))) }

// arguments are the case's own, after the one that skips the compile unless the case judges it.
func (one iconCase) arguments() []string {
	if one.actool != "" {
		return one.args
	}
	return append([]string{"--no-validate"}, one.args...)
}

// actoolStandIn is an xcrun that plays Apple's compiler as ICON_ACTOOL says.
const actoolStandIn = `#!/bin/sh
case "$1 $2 $ICON_ACTOOL" in
"--find actool missing") exit 1 ;;
"--find actool "*) exit 0 ;;
"actool "*" passes") echo "/* com.apple.actool.notices */"; for last; do [ "${plist:-}" != next ] || plist=$last; [ "$last" != --output-partial-info-plist ] || plist=next; done; : >"$plist" ;;
"actool "*" fails") printf '/* com.apple.actool.errors */\n  bad layer  \n\nIcon export exited with status 1\n'; shift; echo "$(basename "$1") $2 $4 $5 $6 $7 $8 $9" >&2; exit 1 ;;
esac
`

// runsIcon runs the command on a case in a new app folder, and returns what it left there.
func runsIcon(t *testing.T, one iconCase, command ...string) iconRun {
	t.Helper()
	app := appCheckout(t, one.files)
	bin := t.TempDir()
	mustDo(t, os.WriteFile(filepath.Join(bin, "xcrun"), []byte(actoolStandIn), 0o755))
	cmd := exec.Command(command[0], slices.Concat(command[1:], one.arguments())...)
	cmd.Dir = app
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "ICON_ACTOOL="+one.actool)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); cmd.ProcessState == nil {
		t.Fatalf("starting %s: %v", command[0], err)
	}
	return iconRun{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String(), filesIn(t, app)}
}

// filesIn is the body of each file below root, by its path from there.
func filesIn(t *testing.T, root string) map[string]string {
	t.Helper()
	found := map[string]string{}
	mustDo(t, fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(filepath.Join(root, path))
		found[path] = string(body)
		return err
	}))
	return found
}

// builtIconTool is the icon tool built once, since each run of its script would compile it again.
var builtIconTool = sync.OnceValues(func() (string, error) {
	out, err := os.MkdirTemp("", "icon")
	if err != nil {
		return "", err
	}
	built := filepath.Join(out, "build-icon")
	// Linux has swiftc on its PATH, and a Mac finds it with xcrun.
	compile := exec.Command("sh", "-c", `$(command -v xcrun) swiftc -o "$0" ../ci_scripts/build-icon/*.swift`, built)
	said, err := compile.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("building the icon tool: %w\n%s", err, said)
	}
	return built, err
})

// iconTool is the command that builds an icon, or the one ICON_RECORD names while recording its runs.
func iconTool(t *testing.T) []string {
	t.Helper()
	if command := strings.Fields(os.Getenv(recordsWith)); len(command) > 0 {
		return command
	}
	built, err := builtIconTool()
	mustDo(t, err)
	return []string{built}
}

// recordsIcons saves the checksum of what the tool leaves for each case.
func recordsIcons(t *testing.T, tool []string) {
	t.Helper()
	sums := map[string]string{}
	for name, one := range iconCases {
		sums[name] = runsIcon(t, one, tool...).sum()
	}
	body, err := format.Source(fmt.Appendf(nil, iconSumsFile, strings.ReplaceAll(fmt.Sprintf("%#v", sums), ", ", ",\n")))
	mustDo(t, err)
	mustDo(t, os.WriteFile("icon_sums_test.go", body, 0o644))
}
