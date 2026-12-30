package site

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// Look is how the check opens a map.
type Look struct {
	// Sizes are the windows, such as "390x844 320x640".
	Sizes string
	// Shots is a folder for pictures of each device's map and of each address in Shoot, or nothing.
	Shots, Shoot string
	Limit        time.Duration
}

// CheckError is a check that found a fault or had no browser, and has said so. Code is what it exited with.
type CheckError struct{ Code int }

func (e *CheckError) Error() string { return fmt.Sprintf("the check exited %d", e.Code) }

// Check opens every screen of the map in the folder built, in a browser that is gone after the run.
func Check(ctx context.Context, built string, look Look) error {
	folder, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	if err := unpack(folder, "check", "page/scripts"); err != nil {
		return err
	}
	run := node(ctx, folder, "check/main.ts", "--sizes", look.Sizes, "--limit", strconv.FormatInt(look.Limit.Milliseconds(), 10),
		"--shots", look.Shots, "--shoot", look.Shoot, built)
	run.Stdout, run.Stderr = os.Stdout, os.Stderr
	// Asked to stop, the check ends its browser first.
	run.Cancel = func() error { return run.Process.Signal(syscall.SIGTERM) }
	run.WaitDelay = 20 * time.Second
	err = run.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.Exited() {
		return &CheckError{exit.ExitCode()}
	}
	return err
}
