package requirements

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"text/template"
)

// drawnPebbles is the sample app with a picture of each screen, drawn once. PEBBLES names a folder to keep it in.
var drawnPebbles = sync.OnceValues(func() (string, error) {
	app := os.Getenv("PEBBLES")
	if app == "" {
		made, err := os.MkdirTemp("", "pebbles-")
		if err != nil {
			return "", err
		}
		app = made
	}
	if err := os.CopyFS(app, os.DirFS(filepath.Join("testdata", "pebbles"))); err != nil {
		return "", err
	}
	return app, drawsPebbles(app)
})

// drawsPebbles makes each screen's picture from its drawing. The drawings share the pieces in shared.svg.tmpl.
func drawsPebbles(app string) error {
	drawings := os.DirFS(filepath.Join(app, "drawings"))
	shared, err := template.ParseFS(drawings, "shared.svg.tmpl")
	if err != nil {
		return err
	}
	files, err := fs.Glob(drawings, "*/*.svg")
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := drawsScreen(shared, app, file); err != nil {
			return err
		}
	}
	return nil
}

// drawsScreen makes one picture. The first device's are beside the config, and the computer's have a folder.
func drawsScreen(shared *template.Template, app, file string) error {
	whole, err := template.Must(shared.Clone()).ParseFiles(filepath.Join(app, "drawings", file))
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := whole.ExecuteTemplate(&out, filepath.Base(file), nil); err != nil {
		return err
	}
	drawing := filepath.Join(app, "drawings", "ready.svg")
	if err := os.WriteFile(drawing, bytes.TrimSpace(out.Bytes()), 0o644); err != nil {
		return err
	}
	place := strings.TrimPrefix(strings.TrimSuffix(file, ".svg"), "phone/") + ".jpg"
	picture := filepath.Join(app, "marketing", "journey", filepath.FromSlash(place))
	return savesJPG(drawing, picture)
}

func savesJPG(drawing, picture string) error {
	if err := os.MkdirAll(filepath.Dir(picture), 0o755); err != nil {
		return err
	}
	return exec.Command("sips", "-s", "format", "jpeg", "-s", "formatOptions", "85", drawing, "--out", picture).Run()
}

// pebbles is a checkout of Pebbles, a made-up notes app with a phone and a computer.
func pebbles(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("sips"); err != nil {
		t.Skip("sips draws and saves the pictures, which only a Mac has")
	}
	drawn, err := drawnPebbles()
	mustDo(t, err)
	app := t.TempDir()
	mustDo(t, os.CopyFS(app, os.DirFS(drawn)))
	return app
}
