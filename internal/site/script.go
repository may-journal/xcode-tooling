package site

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// newScript is the page's code as a browser runs it, which Node makes from the TypeScript with its types taken out.
func newScript(ctx context.Context) (string, error) {
	folder, err := os.MkdirTemp("", "journey-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(folder)
	const scripts = "page/scripts"
	if err := unpack(folder, scripts); err != nil {
		return "", err
	}
	bundle := node(ctx, folder, scripts+"/bundle.ts", filepath.Join(folder, scripts, "main.ts"))
	bundle.Stderr = os.Stderr
	code, err := bundle.Output()
	if err != nil {
		return "", fmt.Errorf("making the page's code with Node: %w", err)
	}
	return string(code), nil
}
