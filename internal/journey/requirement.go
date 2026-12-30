package journey

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Requirement is one requirement in the app's docs, by its number, such as 0101.2.
type Requirement struct{ Number, Name, Doc string }

// FindRequirement is the requirement of that number, and whether a doc in the folder has it.
func FindRequirement(folder, number string) (Requirement, bool) {
	doc, item, _ := strings.Cut(number, ".")
	docs, err := filepath.Glob(filepath.Join(folder, doc+"-*.md"))
	if err != nil || len(docs) == 0 {
		return Requirement{}, false
	}
	// A doc that can't be read has no items, so the number is not there.
	body, _ := os.ReadFile(docs[0])
	name, ok := itemOf(string(body), item)
	return Requirement{Number: number, Name: name, Doc: docs[0]}, ok
}

// itemOf is the name of an item in a doc's list, unless it says that it was removed.
func itemOf(body, item string) (string, bool) {
	found := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(item) + `\. (.+)$`).FindStringSubmatch(body)
	if found == nil || strings.HasPrefix(found[1], "Removed") {
		return "", false
	}
	return found[1], true
}
