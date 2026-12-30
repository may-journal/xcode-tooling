package css

import "github.com/may-journal/xcode-tooling/fitness/internal/kit"

// Check makes a check out of a rule about one stylesheet. The rule reaches the others through Set.
func Check(name string, judge func(*File) []kit.Finding) kit.Check {
	return kit.Check{Name: name, Files: `(?i)\.css(\.(tmpl|gotmpl|tpl))?$`, Run: func(repo *kit.Repo) ([]kit.Finding, error) {
		set, err := read(repo)
		if err != nil {
			return nil, err
		}
		var found []kit.Finding
		for _, file := range set {
			found = append(found, judge(file)...)
		}
		return found, nil
	}}
}

// read parses every stylesheet of the repo, a Go template of one too.
func read(repo *kit.Repo) ([]*File, error) {
	files, err := repo.Files(".css", ".css.tmpl", ".css.gotmpl", ".css.tpl")
	if err != nil {
		return nil, err
	}
	set := make([]*File, len(files))
	for i, file := range files {
		if set[i], err = Parse(file.Path, file.Text); err != nil {
			return nil, err
		}
	}
	for _, file := range set {
		file.Set = set
	}
	return set, nil
}

// CheckDecls makes a check out of a rule about one declaration.
func CheckDecls(name string, judge func(*File, Decl) []kit.Finding) kit.Check {
	return Check(name, func(file *File) []kit.Finding {
		var found []kit.Finding
		for _, decl := range file.Decls() {
			found = append(found, judge(file, decl)...)
		}
		return found
	})
}
