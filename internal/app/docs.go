package app

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// step is one WHEN of a requirement with its THENs, numbered by its GIVEN and itself, such as 1.2.
type step struct {
	number, when string
	then         []string
}

// requirement is one requirement of a doc, by its number, such as 0101.2.
type requirement struct {
	number, name string
	steps        []*step
}

func (r *requirement) step(number string) *step {
	return one(r.steps, func(step *step) bool { return step.number == number })
}

// doc is one requirement doc. The ones it removed are not in it.
type doc struct {
	number, title, why string
	requirements       []*requirement
}

var (
	docName  = regexp.MustCompile(`^(\d{4})-.+\.md$`)
	docTitle = regexp.MustCompile(`^# (?:\d{4}\s+)?`)
	listed   = regexp.MustCompile(`^(\s*)(\d+)\. (.+)$`)
	clause   = regexp.MustCompile(`^(GIVEN|WHEN|THEN) (.+)$`)
)

// readDocs reads every requirement doc in the folder, in the order of their numbers.
func readDocs(folder string) ([]*doc, error) {
	// A folder that can't be read has no docs either.
	files, _ := os.ReadDir(folder)
	files = some(files, func(file os.DirEntry) bool { return docName.MatchString(file.Name()) })
	if len(files) == 0 {
		return nil, fmt.Errorf("%w: no requirement docs in %s", ErrNoFile, folder)
	}
	docs := make([]*doc, len(files))
	for at, file := range files {
		body, err := os.ReadFile(filepath.Join(folder, file.Name()))
		if err != nil {
			return nil, err
		}
		docs[at] = parseDoc(docName.FindStringSubmatch(file.Name())[1], string(body))
	}
	return docs, nil
}

// docReader walks the lines of one doc.
type docReader struct {
	*doc
	section string
	given   string
	// open is the text that a line with no number of its own goes on with.
	open *string
	// gone says that the requirement being read was removed.
	gone bool
}

func parseDoc(number, body string) *doc {
	r := &docReader{doc: &doc{number: number}}
	for _, line := range strings.Split(body, "\n") {
		r.line(strings.TrimRight(line, " \r"))
	}
	return r.doc
}

func (r *docReader) line(line string) {
	if name, ok := strings.CutPrefix(line, "## "); ok {
		r.section, r.open = name, nil
		return
	}
	switch r.section {
	case "":
		r.title = docTitle.ReplaceAllString(cmp.Or(r.title, line), "")
	case "Why":
		r.why = strings.TrimSpace(r.why + " " + line)
	case "Requirements":
		r.item(line)
	}
}

// item reads one line of the list: a requirement, a clause of it, or more words of either.
func (r *docReader) item(line string) {
	found := listed.FindStringSubmatch(line)
	switch {
	case found == nil:
		r.more(strings.TrimSpace(line))
	case found[1] == "":
		r.requirement(found[2], found[3])
	case !r.gone:
		r.clause(found[2], found[3])
	}
}

func (r *docReader) more(words string) {
	if words != "" && r.open != nil {
		*r.open += " " + words
	}
}

func (r *docReader) requirement(number, name string) {
	r.open, r.given = nil, ""
	if r.gone = strings.HasPrefix(name, "Removed"); r.gone {
		return
	}
	made := &requirement{number: r.number + "." + number, name: name}
	r.requirements, r.open = append(r.requirements, made), &made.name
}

func (r *docReader) clause(number, words string) {
	found := clause.FindStringSubmatch(words)
	if found == nil || len(r.requirements) == 0 {
		return
	}
	last := r.requirements[len(r.requirements)-1]
	switch found[1] {
	case "GIVEN":
		// What the guest already has is no step, so its words are not kept.
		r.given, r.open = number, nil
	case "WHEN":
		made := &step{number: r.given + "." + number, when: found[2]}
		last.steps, r.open = append(last.steps, made), &made.when
	default:
		r.shows(last, found[2])
	}
}

// shows adds a THEN to the last WHEN.
func (r *docReader) shows(last *requirement, words string) {
	if len(last.steps) == 0 {
		return
	}
	step := last.steps[len(last.steps)-1]
	step.then = append(step.then, words)
	r.open = &step.then[len(step.then)-1]
}
