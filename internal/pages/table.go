package pages

import (
	"fmt"
	"html"
	"strings"
)

// cell is some words over a picture.
type cell struct{ words, picture string }

// image is a picture of that width, which opens a link.
func image(link, source string, width int, alt string) string {
	return fmt.Sprintf(`<a href="%s"><img src="%s" width="%d" alt="%s"></a>`, link, source, width, html.EscapeString(alt))
}

// table is one row of cells: the words lead each column, with the picture under them.
func table(cells []cell) string {
	words, marks, pictures := row(cells, func(c cell) string { return c.words }), row(cells, func(cell) string { return ":-:" }), row(cells, func(c cell) string { return c.picture })
	return strings.Join([]string{words, marks, pictures}, "\n")
}

func row(cells []cell, of func(cell) string) string {
	parts := make([]string, len(cells))
	for at, one := range cells {
		// An upright bar in the app's words would start a cell of its own.
		parts[at] = strings.ReplaceAll(of(one), "|", `\|`)
	}
	return "| " + strings.Join(parts, " | ") + " |"
}

// tables are a few cells each, so no page scrolls sideways.
func tables(cells []cell, across int) []string {
	var all []string
	for len(cells) > 0 {
		many := min(across, len(cells))
		all = append(all, table(cells[:many]))
		cells = cells[many:]
	}
	return all
}
