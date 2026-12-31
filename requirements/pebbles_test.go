package requirements

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"text/template"
)

// drawnPebbles is the sample app after a capture run and a build, made once. PEBBLES names a folder to keep it in.
var drawnPebbles = sync.OnceValues(func() (string, error) {
	app := os.Getenv("PEBBLES")
	if app == "" {
		app = filepath.Join(workshop, "pebbles")
	}
	for _, step := range []func() error{
		func() error { return os.CopyFS(app, os.DirFS(filepath.Join("testdata", "pebbles"))) },
		func() error { return os.Mkdir(filepath.Join(app, ".build"), 0o755) },
		func() error {
			return os.Rename(filepath.Join(app, "captures"), filepath.Join(app, ".build", "captures"))
		},
		func() error { return drawsPebbles(app) },
		func() error { return buildsPebbles(app) },
	} {
		if err := step(); err != nil {
			return "", err
		}
	}
	return app, nil
})

// buildsPebbles puts the sample's pictures in the app, and its map in a folder no test reads.
func buildsPebbles(app string) error {
	built, err := commands()
	if err != nil {
		return err
	}
	first := exec.Command(filepath.Join(built, "journey"), "build", "-site", filepath.Join(workshop, "first"))
	first.Dir = app
	if out, err := first.CombinedOutput(); err != nil {
		return fmt.Errorf("building the sample's map: %w: %s", err, out)
	}
	return nil
}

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

// drawsScreen makes the picture that the capture run would take of one screen on one device.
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
	picture := filepath.Join(app, ".build", "captures", filepath.FromSlash(strings.TrimSuffix(file, ".svg")+".png"))
	return exec.Command("sips", "-s", "format", "png", drawing, "--out", picture).Run()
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

// paints puts a dark square in the middle of a picture, that many pixels wide.
func paints(t *testing.T, path string, wide int) {
	t.Helper()
	file, err := os.Open(path)
	mustDo(t, err)
	read, err := png.Decode(file)
	mustDo(t, err)
	mustDo(t, file.Close())
	changed := image.NewRGBA(read.Bounds())
	draw.Draw(changed, changed.Bounds(), read, read.Bounds().Min, draw.Src)
	corner := image.Pt(changed.Bounds().Dx()/2, changed.Bounds().Dy()/2)
	draw.Draw(changed, image.Rectangle{Min: corner, Max: corner.Add(image.Pt(wide, wide))}, image.Black, image.Point{}, draw.Src)
	var out bytes.Buffer
	mustDo(t, png.Encode(&out, changed))
	mustDo(t, os.WriteFile(path, out.Bytes(), 0o644))
}
