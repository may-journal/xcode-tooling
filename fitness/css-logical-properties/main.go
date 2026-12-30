// css-logical-properties fails a property or a value that names a side of the screen.
//
// Arabic and Hebrew run from right to left. A left margin is then on the wrong side, but an inline
// start margin moves with the text.
package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.CheckDecls("css-logical-properties", judge)

func main() { kit.Main(rule) }

const wrong = " a side of the screen, which is wrong where text runs the other way"

func judge(file *css.File, decl css.Decl) []kit.Finding {
	if isPhysical(decl) {
		return nil
	}
	if logical := logicalName(decl.Name); logical != "" {
		return []kit.Finding{file.Find(decl.Line, decl.Name+" names"+wrong, "use "+logical)}
	}
	if side, logical := logicalValue(decl); logical != "" {
		return []kit.Finding{file.Find(decl.Line, decl.Name+" is "+side+","+wrong, "use "+decl.Name+": "+logical)}
	}
	return lopsided(file, decl)
}

// lopsided finds a shorthand that gives left and right values of their own.
func lopsided(file *css.File, decl css.Decl) []kit.Finding {
	forms := shorthands[decl.Name]
	if forms == "" || !isLopsided(decl) {
		return nil
	}
	return []kit.Finding{file.Find(decl.Line, "the values of "+decl.Name+" set its left and right apart", "use "+forms)}
}

// isPhysical reports whether a side is right as it is. A sheet of paper has sides and takes no others.
func isPhysical(decl css.Decl) bool { return decl.In.Inside("page") || isSafeArea(decl.Value) }

// isSafeArea reports whether a value makes room for the screen's own cutouts. Those stay on their
// side of the screen whichever way text runs.
func isSafeArea(value []css.Token) bool {
	return slices.ContainsFunc(value, func(t css.Token) bool { return strings.HasPrefix(t.Text, "safe-area-inset-") })
}

// isLopsided reports whether a shorthand gives left and right values of their own.
func isLopsided(decl css.Decl) bool {
	if decl.Name != "border-radius" {
		words := css.Words(decl.Value)
		return len(words) == 4 && !same(words[1], words[3])
	}
	across, down, _ := css.Cut(decl.Value, "/")
	return hasLopsidedCorners(across) || hasLopsidedCorners(down)
}

// hasLopsidedCorners reads up to four corners, clockwise from the top left. One left out is the
// same as the corner across from it.
func hasLopsidedCorners(value []css.Token) bool {
	words := css.Words(value)
	for len(words) > 0 && len(words) < 4 {
		words = append(words, words[max(0, len(words)-2)])
	}
	return len(words) == 4 && !(same(words[0], words[1]) && same(words[2], words[3]))
}

func same(one, other []css.Token) bool { return css.Text(one) == css.Text(other) }
