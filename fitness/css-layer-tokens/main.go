// css-layer-tokens fails a z-index that is a number of its own.
//
// A number says nothing of what it must be above. The next person picks a larger one, until a menu
// hides a dialog. The values -1, 0 and 1 only order neighbors.
package main

import (
	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.CheckDecls("css-layer-tokens", func(file *css.File, decl css.Decl) []kit.Finding {
	if decl.Name != "z-index" || isNamed(decl.Value) {
		return nil
	}
	return []kit.Finding{file.Find(decl.Line, "z-index is "+css.Text(decl.Value)+", which says nothing of what it is above",
		"name the level in a custom property, as in z-index: var(--layer-menu)")}
})

func main() { kit.Main(rule) }

// isNamed reports whether a value reads a token, or only orders neighbors.
func isNamed(value []css.Token) bool {
	if css.IsWide(value) || len(css.Vars(value)) > 0 {
		return true
	}
	return len(value) == 1 && isLocal(value[0])
}

func isLocal(token css.Token) bool {
	if token.Kind == css.Number {
		return token.Amount() >= -1 && token.Amount() <= 1
	}
	return token.Is("auto") || token.Written()
}
