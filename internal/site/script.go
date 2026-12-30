package site

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// newScript is the page's code as a browser runs it, which Node makes from the TypeScript with its types taken out.
func newScript() (string, error) {
	folder, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(folder)
	scripts, err := fs.Sub(sources, "page/scripts")
	if err != nil {
		return "", err
	}
	if err := os.CopyFS(folder, scripts); err != nil {
		return "", fmt.Errorf("copying the page's code: %w", err)
	}
	bundle := exec.Command("node", "--disable-warning=ExperimentalWarning", filepath.Join(folder, "bundle.ts"), filepath.Join(folder, "main.ts"))
	bundle.Stderr = os.Stderr
	code, err := bundle.Output()
	if err != nil {
		return "", fmt.Errorf("making the page's code with Node, which has to be 22.18 or later: %w", err)
	}
	return string(code), nil
}
