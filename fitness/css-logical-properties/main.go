// css-logical-properties fails a margin, padding, border or inset on a side of the screen.
//
// Arabic and Hebrew run from right to left. A left margin is then on the wrong side, but an inline
// start margin moves with the text.
package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.CheckDecls("css-logical-properties", judge)

func main() { kit.Main(rule) }

func judge(file *css.File, decl css.Decl) []kit.Finding {
	if isPhysical(decl) {
		return nil
	}
	logical, shorthand := logicalName(decl.Name), shorthands[decl.Name]
	if logical != "" {
		return []kit.Finding{file.Find(decl.Line, decl.Name+" names a side of the screen, which is wrong where text runs the other way",
			"use "+logical)}
	}
	if shorthand != "" && isLopsided(decl.Value) {
		return []kit.Finding{file.Find(decl.Line, "the four values of "+decl.Name+" set its left and right apart",
			"use "+strings.Replace(shorthand, "*", "block", 1)+" and "+strings.Replace(shorthand, "*", "inline", 1))}
	}
	return nil
}

// isPhysical reports whether a side is right as it is. A sheet of paper has sides and takes no others.
func isPhysical(decl css.Decl) bool { return decl.In.Inside("page") || isSafeArea(decl.Value) }

// sides gives each side of the screen its name along the text.
var sides = map[string]string{
	"top": "block-start", "bottom": "block-end", "left": "inline-start", "right": "inline-end",
}

// shorthands lists each property that takes four sides, with its form for one direction.
var shorthands = map[string]string{
	"margin": "margin-*", "padding": "padding-*", "inset": "inset-*",
	"border-width": "border-*-width", "border-style": "border-*-style", "border-color": "border-*-color",
}

// sided splits a property that names a side of its box.
var sided = regexp.MustCompile(`^(margin-|padding-|border-)(top|bottom|left|right)(-color|-style|-width|)$`)

// corner splits a property that names a corner.
var corner = regexp.MustCompile(`^border-(top|bottom)-(left|right)-radius$`)

// logicalName is what to write in place of a property that names a side, or "".
func logicalName(property string) string {
	if side := sides[property]; side != "" {
		return "inset-" + side
	}
	if part := sided.FindStringSubmatch(property); part != nil {
		return part[1] + sides[part[2]] + part[3]
	}
	if part := corner.FindStringSubmatch(property); part != nil {
		_, block, _ := strings.Cut(sides[part[1]], "-")
		_, inline, _ := strings.Cut(sides[part[2]], "-")
		return "border-" + block + "-" + inline + "-radius"
	}
	return ""
}

// isSafeArea reports whether a value makes room for the screen's own cutouts. Those stay on their
// side of the screen whichever way text runs.
func isSafeArea(value []css.Token) bool {
	for _, token := range value {
		if strings.HasPrefix(token.Text, "safe-area-inset-") {
			return true
		}
	}
	return false
}

func isLopsided(value []css.Token) bool {
	words := css.Words(value)
	return len(words) == 4 && css.Text(words[1]) != css.Text(words[3])
}
