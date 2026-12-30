// css-no-important fails a declaration marked !important.
//
// An !important value wins over every normal one, so the next change needs another. Soon the order of
// the rules means nothing. A later @layer wins on its own.
package main

import (
	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.CheckDecls("css-no-important", func(file *css.File, decl css.Decl) []kit.Finding {
	if !decl.Important {
		return nil
	}
	return []kit.Finding{file.Find(decl.Line, decl.Name+" is !important",
		"drop it and put the rule in a later @layer, which wins without it")}
})

func main() { kit.Main(rule) }
