package site

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// styles are the parts of the page's style, in the order they win.
var styles = []string{
	"layers", "tokens", "base", "lead", "look", "frame", "phone", "fold", "tablet", "window", "blank",
	"bar", "switch", "hero", "map", "part", "node", "lines", "sheet", "screen", "crumbs", "ways",
}

// made is the style that only this app's devices and screens decide.
var made = template.Must(template.ParseFS(sources, "page/styles/made.css.tmpl"))

// number is a class of the page that stands for a number.
type number struct{ Class, Name, Value string }

// newStyle is the whole style of the page, one component after another.
func newStyle(c *config.Config, devices []*device) (string, error) {
	var whole strings.Builder
	for _, name := range styles {
		body, err := sources.ReadFile("page/styles/" + name + ".css")
		if err != nil {
			return "", err
		}
		whole.Write(body)
		whole.WriteString("\n")
	}
	err := made.Execute(&whole, map[string]any{
		"Ink": c.Map.Ink, "Devices": devices, "Sizes": sizesOf(devices), "Numbers": numbersOf(devices),
	})
	if err != nil {
		return "", fmt.Errorf("writing the style: %w", err)
	}
	return whole.String(), nil
}

// sizesOf is every size of picture in the page, once.
func sizesOf(devices []*device) []frame {
	var all []frame
	for _, one := range devices {
		for _, screen := range one.Screens {
			all = append(all, screen.Small())
		}
	}
	slices.SortFunc(all, func(a, b frame) int { return cmp.Compare(a.Size(), b.Size()) })
	return slices.CompactFunc(all, func(a, b frame) bool { return a.Size() == b.Size() })
}

// numbersOf is every column, depth and span in the page, once.
func numbersOf(devices []*device) []number {
	var all []string
	for _, one := range devices {
		for _, part := range one.Parts {
			all = append(all, part.Span())
		}
		for _, screen := range one.Screens {
			all = append(all, strings.Fields(screen.Place())...)
		}
	}
	slices.Sort(all)
	numbers := []number{}
	for _, class := range slices.Compact(all) {
		name, value, _ := strings.Cut(class, "-")
		numbers = append(numbers, number{class, name, strings.ReplaceAll(value, "_", ".")})
	}
	return numbers
}
