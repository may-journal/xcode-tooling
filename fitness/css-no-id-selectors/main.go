// css-no-id-selectors fails a selector that names an element by its ID.
//
// One ID outweighs any number of classes, so only another ID can change the style. It also names one
// element, so nothing else can share the look. An ID stays free for links, labels and scripts.
package main

import (
	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.Check("css-no-id-selectors", func(file *css.File) []kit.Finding {
	var found []kit.Finding
	for _, rule := range file.Rules() {
		for _, id := range ids(rule) {
			found = append(found, file.Find(id.Line, "the selector uses the ID "+id.Text,
				"give the element a class and select that"))
		}
	}
	return found
})

func main() { kit.Main(rule) }

// ids lists the IDs that a rule selects by. An @scope selects too.
func ids(rule *css.Rule) []css.Token {
	if !rule.IsStyle() && rule.At != "scope" {
		return nil
	}
	var found []css.Token
	for _, token := range rule.Prelude {
		if token.Kind == css.Hash {
			found = append(found, token)
		}
	}
	return found
}
