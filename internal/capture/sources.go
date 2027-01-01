package capture

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/internal/swift"
)

// pictures is how a file says that it knows the library whose shutter takes a picture.
const pictures = "import UITestingLibraryPictures"

// folder is what the Swift files of one folder in the app's root have.
type folder struct {
	swift.File
	// shoots is whether a test is among them, or a file that knows the library. The app's own code has neither, so its
	// functions called moment take no picture.
	shoots bool
}

// adds reads one more file, and notes where each function is.
func (f *folder) adds(path, source string) {
	file := swift.Read(source)
	for at := range file.Funcs {
		file.Funcs[at].File = path
	}
	f.Funcs = append(f.Funcs, file.Funcs...)
	f.Aliases = append(f.Aliases, file.Aliases...)
	isTest := func(one swift.Func) bool { return requirementOf(one.Name) != "" }
	f.shoots = f.shoots || strings.Contains(source, pictures) || slices.ContainsFunc(file.Funcs, isTest)
}

// read reads each folder of the app that a picture can come from.
func read(root string) (swift.File, error) {
	var all swift.File
	folders, err := foldersIn(root)
	for _, name := range slices.Sorted(maps.Keys(folders)) {
		if one := folders[name]; one.shoots {
			all.Funcs = append(all.Funcs, one.Funcs...)
			all.Aliases = append(all.Aliases, one.Aliases...)
		}
	}
	return all, err
}

// foldersIn reads every Swift file of the app, by the folder of the root that it is in.
func foldersIn(root string) (map[string]*folder, error) {
	paths, err := swiftFiles(root)
	if err != nil {
		return nil, err
	}
	folders := map[string]*folder{}
	for _, path := range paths {
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		name := topOf(root, path)
		if folders[name] == nil {
			folders[name] = &folder{}
		}
		folders[name].adds(path, string(body))
	}
	return folders, nil
}

// topOf is the folder of the root that a file is in, or blank for one in the root itself.
func topOf(root, path string) string {
	inside, err := filepath.Rel(root, path)
	if top, _, isIn := strings.Cut(filepath.ToSlash(inside), "/"); err == nil && isIn {
		return top
	}
	return ""
}

// swiftFiles are the app's own, and none in a hidden folder, where builds and packages are.
func swiftFiles(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case isHidden(entry):
			return filepath.SkipDir
		case filepath.Ext(path) == ".swift":
			paths = append(paths, path)
		}
		return nil
	})
	return paths, err
}

// isHidden is whether an entry is a folder such as .build. The app's root can be a lone dot.
func isHidden(entry fs.DirEntry) bool {
	return entry.IsDir() && entry.Name() != "." && strings.HasPrefix(entry.Name(), ".")
}
