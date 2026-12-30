// css-motion fails motion that goes on for a person who asked for less of it.
//
// Movement on a screen makes some people dizzy or sick. Their system setting asks each page to stop,
// and only the stylesheet can answer. A fade of color or opacity moves nothing, so it may stay.
package main

import (
	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.Check("css-motion", judge)

func main() { kit.Main(rule) }

func judge(file *css.File) []kit.Finding {
	var found []kit.Finding
	s := gather(file)
	for _, decl := range file.Decls() {
		if !s.moves(decl) || isUnder(decl.In, welcome) || s.isStopped(placed{decl, file}) {
			continue
		}
		found = append(found, file.Find(decl.Line, decl.Name+" also moves for a person who asked for less motion",
			"move it into @media (prefers-reduced-motion: no-preference), or turn it off for this selector under reduce"))
	}
	return found
}
