package kit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Repo is the repo a check judges.
type Repo struct {
	// Root is its folder.
	Root string
	// Texts holds each file by path in a test, where git is not asked.
	Texts map[string]string
	// read holds each path a check has read.
	read map[string]bool
}

// File is one tracked file.
type File struct {
	// Path is the path from the root, with forward slashes.
	Path string
	// Text is what the working folder holds.
	Text string
}

// Files returns each tracked file whose name ends in one of the endings, in path
// order. It leaves out a file deleted from the working folder, and a link to a folder.
func (r *Repo) Files(endings ...string) ([]File, error) {
	paths, err := r.Paths()
	if err != nil {
		return nil, err
	}
	paths = slices.DeleteFunc(paths, func(path string) bool { return !endsIn(path, endings) })
	var files []File
	for _, path := range paths {
		file, err := r.open(path)
		if err == nil {
			files = append(files, file)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return files, nil
}

// Paths returns the path of every tracked file, sorted.
func (r *Repo) Paths() ([]string, error) {
	if r.Texts != nil {
		return r.testPaths(), nil
	}
	out, err := exec.Command("git", "-C", r.Root, "ls-files", "-z").Output()
	if err != nil {
		return nil, fmt.Errorf("git cannot list the tracked files: %w", err)
	}
	paths := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

// testPaths lists the files a test wrote.
func (r *Repo) testPaths() []string {
	var paths []string
	for path := range r.Texts {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}

// open reads one file, and counts it as judged.
func (r *Repo) open(path string) (File, error) {
	text, err := r.text(path)
	if err != nil {
		return File{}, err
	}
	if r.read == nil {
		r.read = map[string]bool{}
	}
	r.read[path] = true
	return File{Path: path, Text: text}, nil
}

// text is what the file at path holds.
func (r *Repo) text(path string) (string, error) {
	if r.Texts == nil {
		return onDisk(filepath.Join(r.Root, filepath.FromSlash(path)))
	}
	text, found := r.Texts[path]
	if !found {
		return "", fs.ErrNotExist
	}
	return text, nil
}

// onDisk reads a file. Git tracks a link to a folder as it tracks a file, but no
// file is there to read.
func onDisk(path string) (string, error) {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return "", fs.ErrNotExist
	}
	data, err := os.ReadFile(path)
	return string(data), err
}

// endsIn reports whether path ends in one of the endings, in any case.
func endsIn(path string, endings []string) bool {
	path = strings.ToLower(path)
	return slices.ContainsFunc(endings, func(ending string) bool { return strings.HasSuffix(path, ending) })
}
