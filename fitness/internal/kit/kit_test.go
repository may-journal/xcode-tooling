package kit

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// limits are the settings of the stand-in check.
type limits struct {
	MaxLines int      `json:"maxLines" says:"The most lines."`
	Names    []string `json:"names" says:"The names."`
}

// short fails each .css file with more lines than its setting allows.
func short() Check {
	settings := &limits{MaxLines: 1}
	return Check{Name: "short-files", Files: `\.css$`, Settings: settings, Run: func(repo *Repo) ([]Finding, error) {
		files, err := repo.Files(".css")
		var found []Finding
		for _, file := range files {
			if strings.Count(file.Text, "\n") > settings.MaxLines {
				found = append(found, Finding{File: file.Path, Line: 2, Message: "is long", Fix: "split it"})
			}
		}
		return found, err
	}}
}

// gitRepo writes files into a new repo, and adds each of them to git.
func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return root
}

// prints runs the check as its program would, and compares all it prints.
func prints(t *testing.T, c Check, wantCode int, want string, args ...string) {
	t.Helper()
	var out bytes.Buffer
	if code := run(c, args, &out); code != wantCode {
		t.Errorf("exit %d, want %d", code, wantCode)
	}
	if got := strings.TrimSpace(out.String()); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

func Test0019_2(t *testing.T) {
	prints(t, short(), 0, `{"name":"short-files","stage":"fast","files":"\\.css$","config":[{"key":"shortFiles","type":"object","description":"Holds this check's settings.","keys":[{"key":"shortFiles.maxLines","type":"integer","description":"The most lines.","default":1},{"key":"shortFiles.names","type":"array","items":"string","description":"The names.","default":null}]}]}`, "--describe")
}

func Test0019_1(t *testing.T) {
	root := gitRepo(t, map[string]string{"web/é.css": "a\nb\n", "gone.css": "a\nb\n", "linked.css": "a\nb\n", "a.txt": "a\nb\n"})
	at := func(name string) string { return filepath.Join(root, name) }
	untracked := os.WriteFile(at("new.css"), []byte("a\nb\n"), 0o644)
	linked := errors.Join(os.Remove(at("linked.css")), os.Symlink("web", at("linked.css")))
	if err := errors.Join(untracked, linked, os.Remove(at("gone.css"))); err != nil {
		t.Fatal(err)
	}
	prints(t, short(), 1, `{"ok":false,"errors":["web/é.css:2: is long; split it"],"filesChecked":1,"findings":[{"file":"web/é.css","line":2,"rule":"short-files","message":"is long","fix":"split it"}]}`, "--root", root)

	clean := gitRepo(t, map[string]string{"a.css": "a\n"})
	prints(t, short(), 0, `{"ok":true,"errors":[],"filesChecked":1}`, "--root="+clean)
}

func Test0019_3(t *testing.T) {
	for name, c := range map[string]struct{ config, want string }{
		"over the default": {`{"shortFiles": {"maxLines": 5}}`, ""},
		"for other checks": {`{"other": {}}`, "a.css:2: is long; split it"},
		"misspelled":       {`{"shortFiles": {"maxLine": 5}}`, `.fitnessrc.json: shortFiles: json: unknown field "maxLine"`},
		"no JSON":          {`{`, ".fitnessrc.json: unexpected end of JSON input"},
	} {
		t.Run(name, func(t *testing.T) {
			got := Answer(short(), &Repo{Texts: map[string]string{"a.css": "a\nb\n", configFile: c.config}})
			if line := strings.Join(got.Errors, "\n"); line != c.want {
				t.Errorf("got %q, want %q", line, c.want)
			}
		})
	}
}

func Test0019_4(t *testing.T) {
	failing := errors.New("no luck")
	for name, rule := range map[string]func(*Repo) ([]Finding, error){
		"panics": func(*Repo) ([]Finding, error) { panic(failing) },
		"errors": func(*Repo) ([]Finding, error) { return nil, failing },
		"no repo": func(*Repo) ([]Finding, error) {
			_, err := (&Repo{Root: filepath.Join(t.TempDir(), "none")}).Files(".css")
			return nil, errors.Join(err, failing)
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := Answer(Check{Name: "broken", Run: rule}, &Repo{Texts: map[string]string{}})
			if got.Ok || !strings.Contains(strings.Join(got.Errors, ""), "no luck") {
				t.Errorf("got %+v", got)
			}
		})
	}
}
