package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// ErrNoTag is a release whose commit no tag names.
var ErrNoTag = errors.New("has no tag")

// CheckOut puts a release in a new folder, as its tag has it, and changes nothing in the app. The caller removes it.
func CheckOut(ctx context.Context, version string) (string, error) {
	tag, err := tagOf(ctx, version)
	if err != nil {
		return "", err
	}
	folder, err := os.MkdirTemp("", "capture-tag-")
	if err != nil {
		return "", err
	}
	if err := checkOut(ctx, tag, folder); err != nil {
		return "", errors.Join(fmt.Errorf("checking out %s: %w", tag, err), os.RemoveAll(folder))
	}
	return folder, nil
}

// checkOut clones the app. A worktree would leave its mark in the app's git, and run the app's hooks.
func checkOut(ctx context.Context, tag, folder string) error {
	if err := gitDoes(ctx, "clone", "--quiet", "--shared", "--no-checkout", ".", folder); err != nil {
		return err
	}
	return gitDoes(ctx, "-C", folder, "checkout", "--quiet", "--detach", tag)
}

// tagOf is the tag of a version, which can start with a v.
func tagOf(ctx context.Context, version string) (string, error) {
	names := []string{"refs/tags/" + version, "refs/tags/v" + version}
	there, err := gitSays(ctx, append([]string{"for-each-ref", "--format=%(refname)"}, names...)...)
	if err != nil {
		return "", fmt.Errorf("reading the app's tags: %w", err)
	}
	at := slices.IndexFunc(names, func(name string) bool { return slices.Contains(strings.Fields(there), name) })
	if at < 0 {
		return "", fmt.Errorf("%s %w here; run git fetch --tags, or tag the commit that shipped", version, ErrNoTag)
	}
	return names[at], nil
}

// gitDoes runs git, and fails with what it said.
func gitDoes(ctx context.Context, args ...string) error {
	out, err := exec.CommandContext(ctx, "git", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
