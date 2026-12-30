package site

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ErrNoNode is a machine without the Node that takes the types out of TypeScript, which it does from 22.18 on.
var ErrNoNode = errors.New("needs Node 22.18 or later")

// FindNode stops unless a Node that is new enough is there.
func FindNode(ctx context.Context) error {
	old, err := exec.CommandContext(ctx, "node", "--print", "process.features.typescript ? '' : process.version").Output()
	has := strings.TrimSpace(string(old))
	if err != nil {
		has = "not there"
	}
	if has != "" {
		return fmt.Errorf("%w, and this is %s; run brew install node", ErrNoNode, has)
	}
	return nil
}

// node is a run of one of the TypeScript files this holds, once unpack has put it in the folder.
func node(ctx context.Context, folder, file string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "node", append([]string{"--disable-warning=ExperimentalWarning", filepath.Join(folder, file)}, args...)...)
}

// unpack puts parts of what this holds in the folder, for Node to read.
func unpack(folder string, parts ...string) error {
	for _, part := range parts {
		held, err := fs.Sub(sources, part)
		if err != nil {
			return err
		}
		if err := os.CopyFS(filepath.Join(folder, part), held); err != nil {
			return fmt.Errorf("unpacking %s: %w", part, err)
		}
	}
	return nil
}
