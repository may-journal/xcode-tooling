// Package requirements proves docs/requirements the way Xcode Cloud meets them.
// Each test runs this repo's scripts with sh, or its compiled command, from a temporary app checkout's root.
package requirements

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// appCheckout is an app's root holding files, each path relative to it.
func appCheckout(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		mustDo(t, os.MkdirAll(filepath.Dir(path), 0o755))
		mustDo(t, os.WriteFile(path, []byte(body), 0o644))
	}
	return root
}

// runScript runs this repo's ci_scripts/name from app, with env added to the test's own,
// and returns its trimmed output and exit code.
func runScript(t *testing.T, app, name string, env ...string) (string, int) {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "ci_scripts", name))
	mustDo(t, err)
	out, code := runTool(t, app, env, "sh", script)
	return strings.TrimSpace(out), code
}

// runTool runs command with args from dir, with env added to the test's own, and returns its
// output and exit code.
func runTool(t *testing.T, dir string, env []string, command string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("starting %s: %v", command, err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// gitIn runs git in dir, a test fixture repo, as a throwaway author.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// sees fails the test unless out holds every want and the exit code is code.
func sees(t *testing.T, out string, gotCode, code int, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output is missing %q:\n%s", w, out)
		}
	}
	if gotCode != code {
		t.Errorf("exit code = %d, want %d:\n%s", gotCode, code, out)
	}
}

func mustDo(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
