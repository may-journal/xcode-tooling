// css-color-tokens fails a color spelled out anywhere but in a custom property.
//
// A color typed in place stays behind when the theme or the dark mode changes. A name also says what
// the color is for.
package main

import (
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.CheckDecls("css-color-tokens", func(file *css.File, decl css.Decl) []kit.Finding {
	if isExempt(decl) {
		return nil
	}
	var found []kit.Finding
	for _, color := range literals(decl) {
		found = append(found, file.Find(color.Line, decl.Name+" spells out the color "+color.Text,
			"put it in a custom property named for its use, and read that with var()"))
	}
	return found
})

func main() { kit.Main(rule) }

// isExempt reports whether a declaration may hold a color. That is a custom property, a descriptor where
// CSS takes no var(), or a mask, whose color never shows.
func isExempt(decl css.Decl) bool {
	return decl.IsCustom() || decl.In.Inside("property", "font-palette-values") ||
		strings.HasPrefix(strings.TrimPrefix(decl.Name, "-webkit-"), "mask")
}

// literals lists the colors a declaration spells out.
func literals(decl css.Decl) []css.Token {
	var found []css.Token
	takesColor := isColored(decl.Name)
	for i, token := range decl.Value {
		if isLiteral(token, decl.Value[i+1:], takesColor) {
			token.Text = strings.TrimSuffix(token.Text, "(") + strings.Repeat("()", strings.Count(token.Text, "("))
			found = append(found, token)
		}
	}
	return found
}

func isLiteral(token css.Token, after []css.Token, takesColor bool) bool {
	if token.Kind == css.Function {
		return token.IsAny(functions...) && !isDerived(css.Trim(after))
	}
	return token.Kind == css.Hash || takesColor && slices.Contains(names, strings.ToLower(token.Text))
}

// isDerived reports whether a color function starts from a token, as rgb(from var(--ink) r g b / 50%).
func isDerived(inside []css.Token) bool {
	return len(inside) > 0 && (inside[0].IsAny("from", "var(") || inside[0].Written())
}

// isColored reports whether a property takes a color. Elsewhere the word red may be the name of an
// animation, a font or a grid area.
func isColored(property string) bool {
	property = strings.TrimPrefix(property, "-webkit-")
	return strings.Contains(property, "color") || slices.ContainsFunc(colored, func(start string) bool {
		return strings.HasPrefix(property, start)
	})
}

var colored = []string{
	"background", "border", "outline", "box-shadow", "text-shadow", "text-decoration", "text-emphasis",
	"text-stroke", "column-rule", "fill", "stroke", "caret", "filter", "backdrop-filter", "list-style-image",
}

var functions = []string{
	"rgb(", "rgba(", "hsl(", "hsla(", "hwb(", "lab(", "lch(", "oklab(", "oklch(", "color(", "device-cmyk(",
}
