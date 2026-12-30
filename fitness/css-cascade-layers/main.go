// css-cascade-layers fails a rule outside every layer, and layers without one clear order.
//
// Layers decide which rule wins by a list a person can read. A rule outside them beats them all,
// whatever its selector. An order covers its folder and those below, so two pages can have their own.
package main

import (
	"fmt"
	"slices"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

var rule = css.Check("css-cascade-layers", judge)

func main() { kit.Main(rule) }

func judge(file *css.File) []kit.Finding {
	return slices.Concat(loose(file), unordered(file), misplaced(file), unlisted(file))
}

// loose finds the rules that have no layer around them, all in one finding.
func loose(file *css.File) []kit.Finding {
	outside := outsiders(file)
	if len(outside) == 0 {
		return nil
	}
	message := css.Text(outside[0].Prelude) + " sits in no @layer, so it beats every rule in one"
	if len(outside) > 1 {
		message = fmt.Sprintf("%d rules sit in no @layer, so they beat every rule in one", len(outside))
	}
	return []kit.Finding{file.Find(outside[0].Line, message,
		"wrap each rule in the @layer it belongs to")}
}

// outsiders lists the outermost rules that have a selector and no layer.
func outsiders(file *css.File) []*css.Rule {
	return slices.DeleteFunc(file.Rules(), func(rule *css.Rule) bool {
		_, isIn := rule.Layer()
		return isIn || !rule.IsStyle() || rule.Parent.Style() != nil
	})
}

// firstLayer is the first rule inside a layer, or nil.
func firstLayer(file *css.File) *css.Rule {
	for _, rule := range file.Rules() {
		if _, isIn := rule.Layer(); isIn {
			return rule
		}
	}
	return nil
}

// unordered finds the layers of a file that no order covers.
func unordered(file *css.File) []kit.Finding {
	first := firstLayer(file)
	if first == nil || len(file.OrderedBy()) > 0 {
		return nil
	}
	return []kit.Finding{file.Find(first.Line, "no file declares the order of the layers",
		"start the first stylesheet with one, as in @layer reset, base, components;")}
}

// misplaced finds an order that another file declares too, or that comes too late.
func misplaced(file *css.File) []kit.Finding {
	own := file.Orders()
	if len(own) == 0 {
		return nil
	}
	if other := file.OrderedBy()[0]; other != file {
		return []kit.Finding{file.Find(own[0].Line, "the layer order is declared here and in "+other.Path,
			"keep it in one file")}
	}
	if first := firstLayer(file); first != nil && own[0].Line > first.Line {
		return []kit.Finding{file.Find(own[0].Line, "the layer order comes after a layer, too late to place it",
			"move the order to the top of the file")}
	}
	return nil
}

// unlisted finds each layer that the order leaves out, which so lands last.
func unlisted(file *css.File) []kit.Finding {
	by := file.OrderedBy()
	if len(by) == 0 {
		return nil
	}
	var found []kit.Finding
	names := by[0].LayerNames()
	for _, rule := range file.Rules() {
		name := opens(rule)
		if name == "" || slices.Contains(names, name) {
			continue
		}
		names = append(names, name)
		found = append(found, file.Find(rule.Line, "the layer "+name+" is missing from the order, so it lands above the rest",
			"add it to the order in "+by[0].Path))
	}
	return found
}

// opens is the outermost layer that starts at a rule, or "".
func opens(rule *css.Rule) string {
	if rule.At != "layer" || !rule.HasBlock || rule.Parent.Inside("layer") {
		return ""
	}
	name, _ := rule.Layer()
	return name
}
