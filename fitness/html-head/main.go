// html-head keeps a page's head complete.
//
// Without a doctype a browser lays the page out by its old rules. The charset
// must come before any text, and the language picks the voice that reads it. The
// title and the description are all that a search result or a shared link shows.
package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
	"github.com/may-journal/xcode-tooling/fitness/internal/page"
)

// rule judges the head of each whole page.
var rule = page.Rule("html-head", func(doc *page.Doc) []kit.Finding {
	if !doc.IsPage() {
		return nil
	}
	var found []kit.Finding
	for _, judge := range []func(*page.Doc) []kit.Finding{doctype, language, charset, viewport, title, description} {
		found = append(found, judge(doc)...)
	}
	return found
})

// doctype fails a page that does not start with <!doctype html>.
func doctype(doc *page.Doc) []kit.Finding {
	const fix = "start the file with <!doctype html>"
	first := doc.Live()[0]
	if first.Name != page.Doctype {
		return []kit.Finding{doc.Finding("the page does not start with a doctype", fix)}
	}
	if !strings.EqualFold(first.Text, "html") {
		return []kit.Finding{first.Finding("the doctype is an old one", fix)}
	}
	return nil
}

// languageTag is a language, and then any script or region, as in en-US.
var languageTag = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// language fails an <html> whose lang names no language.
func language(doc *page.Doc) []kit.Finding {
	tags := doc.Live("html")
	if len(tags) == 0 {
		return []kit.Finding{doc.Finding("the page has no <html lang>", "add <html lang=\"en\">, or the language it is in")}
	}
	n := tags[0]
	if value := n.Value("lang"); !n.Has("lang") || !(page.IsDynamic(value) || languageTag.MatchString(value)) {
		return []kit.Finding{n.Finding("<html> names no language", "add lang=\"en\", or the language the page is in")}
	}
	return nil
}

// charset fails a head whose first element is anything but the charset.
func charset(doc *page.Doc) []kit.Finding {
	inHead := page.Where(doc.Live(), func(n *page.Node) bool {
		return !slices.Contains([]string{page.Doctype, "html", "head"}, n.Name)
	})
	if len(inHead) > 0 && inHead[0].Name == "meta" && strings.EqualFold(inHead[0].Value("charset"), "utf-8") {
		return nil
	}
	return []kit.Finding{doc.Finding("the charset is not first in the head", "put <meta charset=\"utf-8\"> right after <head>")}
}

// named are the <meta> elements of one name.
func named(doc *page.Doc, name string) []*page.Node {
	return page.Where(doc.Live("meta"), func(n *page.Node) bool { return strings.EqualFold(n.Value("name"), name) })
}

// viewport fails a page that a phone would shrink, or that no one can enlarge.
func viewport(doc *page.Doc) []kit.Finding {
	all := named(doc, "viewport")
	if len(all) == 0 {
		return []kit.Finding{doc.Finding("the page has no viewport", "add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">")}
	}
	var found []kit.Finding
	for _, n := range all {
		found = append(found, scales(n)...)
	}
	return found
}

// scales judges what one viewport sets.
func scales(n *page.Node) []kit.Finding {
	content := n.Value("content")
	if page.IsDynamic(content) {
		return nil
	}
	if !strings.Contains(strings.ReplaceAll(strings.ToLower(content), " ", ""), "width=device-width") {
		return []kit.Finding{n.Finding("the viewport is not as wide as the device", "set content=\"width=device-width, initial-scale=1\"")}
	}
	if setting := stopsZoom(content); setting != "" {
		return []kit.Finding{n.Finding("the viewport stops zoom with "+setting, "remove "+setting+", so a person can enlarge the page")}
	}
	return nil
}

// stopsZoom is the viewport setting that keeps a person from enlarging the page
// five times, or empty.
func stopsZoom(content string) string {
	for _, setting := range strings.FieldsFunc(strings.ToLower(content), func(r rune) bool { return r == ',' || r == ';' }) {
		name, value, _ := strings.Cut(strings.TrimSpace(setting), "=")
		if limitsZoom(strings.TrimSpace(name), strings.TrimSpace(value)) {
			return strings.TrimSpace(setting)
		}
	}
	return ""
}

// limitsZoom reports whether one viewport setting stops zoom.
func limitsZoom(name, value string) bool {
	switch name {
	case "user-scalable":
		return value == "no" || value == "0"
	case "maximum-scale":
		most, err := strconv.ParseFloat(value, 64)
		return err == nil && most < 5
	}
	return false
}

// title fails a page without exactly one <title> that says something. The title
// of a drawing is another thing.
func title(doc *page.Doc) []kit.Finding {
	all := page.Where(doc.Live("title"), func(n *page.Node) bool { return n.Within("svg") == nil })
	if !slices.ContainsFunc(all, func(n *page.Node) bool { return page.Text(n) != "" }) {
		return []kit.Finding{doc.Finding("the page has no title", "add a <title> that says what the page is")}
	}
	var found []kit.Finding
	for _, n := range page.Repeated(all) {
		found = append(found, n.Finding("the page has more than one <title>", "keep one"))
	}
	return found
}

// description fails a page that does not sum itself up.
func description(doc *page.Doc) []kit.Finding {
	if slices.ContainsFunc(named(doc, "description"), func(n *page.Node) bool { return n.Value("content") != "" }) {
		return nil
	}
	return []kit.Finding{doc.Finding("the page has no description", "add <meta name=\"description\" content=\"...\"> with one sentence about it")}
}

func main() { kit.Main(rule) }
