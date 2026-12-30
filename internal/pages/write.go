package pages

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Screens is how many screens have a page.
func (s *Set) Screens() int { return len(s.tree.Nodes) }

func (s *Set) path(name string) string { return filepath.Join(s.config.Paths.Pages, name+".md") }

// Clash stops on a page in the app's folder that this did not write, and would replace.
func (s *Set) Clash() error {
	for name := range s.ready {
		ours, err := s.wrote(s.path(name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !ours {
			return fmt.Errorf("%s is not a page this wrote; move it", s.path(name))
		}
	}
	return nil
}

// wrote says whether an earlier run wrote the page.
func (s *Set) wrote(path string) (bool, error) {
	body, err := os.ReadFile(path)
	return bytes.HasPrefix(body, []byte(s.made)), err
}

// Write puts the pages in the app, and takes away the ones an earlier run wrote for a screen that has gone.
func (s *Set) Write() error {
	if err := os.MkdirAll(s.config.Paths.Pages, 0o755); err != nil {
		return err
	}
	for name, body := range s.ready {
		if err := os.WriteFile(s.path(name), body, 0o644); err != nil {
			return err
		}
	}
	return s.clear()
}

// clear takes away each page of a screen that has gone, once every other page is there.
func (s *Set) clear() error {
	old, err := filepath.Glob(filepath.Join(s.config.Paths.Pages, "*.md"))
	if err != nil {
		return err
	}
	for _, path := range old {
		if _, stays := s.ready[strings.TrimSuffix(filepath.Base(path), ".md")]; stays {
			continue
		}
		if err := s.clearOne(path); err != nil {
			return err
		}
	}
	return nil
}

func (s *Set) clearOne(path string) error {
	ours, err := s.wrote(path)
	if err != nil || !ours {
		return err
	}
	return os.Remove(path)
}
