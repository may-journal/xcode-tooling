package main

import (
	"regexp"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// sides gives each side of the screen its name along the text.
var sides = map[string]string{
	"top": "block-start", "bottom": "block-end", "left": "inline-start", "right": "inline-end",
}

// sided splits a property that names a side of its box.
var sided = regexp.MustCompile(`^(margin-|padding-|border-|scroll-margin-|scroll-padding-)(top|bottom|left|right)(-color|-style|-width|)$`)

// corner splits a property that names a corner.
var corner = regexp.MustCompile(`^border-(top|bottom)-(left|right)-radius$`)

// shorthands gives each property that sets left and right at once the ones to use when they differ.
var shorthands = map[string]string{
	"margin": "margin-block and margin-inline", "padding": "padding-block and padding-inline",
	"inset": "inset-block and inset-inline", "border-width": "border-block-width and border-inline-width",
	"border-style": "border-block-style and border-inline-style", "border-color": "border-block-color and border-inline-color",
	"scroll-margin":  "scroll-margin-block and scroll-margin-inline",
	"scroll-padding": "scroll-padding-block and scroll-padding-inline",
	"border-radius":  "border-start-start-radius and the like, one for each corner",
}

// aligned gives the prefix of the logical value, for each property that takes left and right as words.
var aligned = map[string]string{
	"text-align": "", "text-align-last": "", "justify-content": "", "justify-items": "", "justify-self": "",
	"float": "inline-", "clear": "inline-",
}

// logicalName is what to write in place of a property that names a side, or "".
func logicalName(property string) string {
	if side := sides[property]; side != "" {
		return "inset-" + side
	}
	if part := sided.FindStringSubmatch(property); part != nil {
		return part[1] + sides[part[2]] + part[3]
	}
	if part := corner.FindStringSubmatch(property); part != nil {
		return "border-" + end(part[1]) + "-" + end(part[2]) + "-radius"
	}
	return ""
}

// end is start or end, whichever a side is.
func end(side string) string {
	_, name, _ := strings.Cut(sides[side], "-")
	return name
}

// logicalValue finds a side among the words of a value, and what to write in its place.
func logicalValue(decl css.Decl) (side, logical string) {
	prefix, takesSide := aligned[decl.Name]
	if !takesSide {
		return "", ""
	}
	for _, token := range css.Top(decl.Value) {
		if token.IsAny("left", "right") {
			side = strings.ToLower(token.Text)
			return side, prefix + end(side)
		}
	}
	return "", ""
}
