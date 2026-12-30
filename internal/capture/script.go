package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	scripts "github.com/may-journal/xcode-tooling/ci_scripts"
)

const (
	// RawFolder is where the capture script leaves what it shot.
	RawFolder = ".build/screenshots"
	// runConfig is the config a run writes for the capture script. The script clears its own folder, so it is not there.
	runConfig = ".build/capture/screenshots.json"
	// stopTime is how long the capture script has to delete its simulators once it is told to stop.
	stopTime = 2 * time.Minute
)

// ScriptError is a script that failed, which has said why.
type ScriptError struct {
	Name string
	Code int
}

func (e *ScriptError) Error() string { return fmt.Sprintf("%s exited %d", e.Name, e.Code) }

// Refused is whether the capture script never started, by the numbers the BSD tools give each reason.
func (e *ScriptError) Refused() bool { return e.Code >= 64 && e.Code <= 78 }

// Script runs one of this module's scripts from the app's root, with env added to this command's own.
func Script(ctx context.Context, name string, env []string, args ...string) error {
	folder, err := os.MkdirTemp("", "capture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	if err := unpack(folder); err != nil {
		return err
	}
	return finish(ctx, command(ctx, filepath.Join(folder, name), env, args))
}

// command is a script that is told to stop, and has time to, when this command is.
func command(ctx context.Context, script string, env, args []string) *exec.Cmd {
	run := exec.CommandContext(ctx, "sh", append([]string{script}, args...)...)
	run.Env = append(os.Environ(), env...)
	run.Stdout, run.Stderr = os.Stderr, os.Stderr
	run.Cancel = func() error { return run.Process.Signal(syscall.SIGTERM) }
	run.WaitDelay = stopTime
	return run
}

// finish runs a script, and says how it failed.
func finish(ctx context.Context, run *exec.Cmd) error {
	err := run.Run()
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return &ScriptError{filepath.Base(run.Args[1]), exit.ExitCode()}
	}
	return err
}

// unpack writes the scripts side by side, as they are in the repo.
func unpack(folder string) error { return os.CopyFS(folder, scripts.Files) }

// shoot runs the tests on every device in each look. The pictures stay in the script's own folder.
func (r *Run) shoot(ctx context.Context) error {
	if err := WriteJSON(runConfig, r.Config.forRun(r.Tests, r.Looks)); err != nil {
		return err
	}
	env := []string{"SCREENSHOTS_CONFIG=" + runConfig}
	if os.Getenv("SCREENSHOTS_TEST_SECONDS") == "" {
		// One minute for each test, on top of the ten that a run of one test has.
		env = append(env, "SCREENSHOTS_TEST_SECONDS="+strconv.Itoa(600+60*len(r.Tests)))
	}
	return Script(ctx, "screenshots.sh", env)
}
