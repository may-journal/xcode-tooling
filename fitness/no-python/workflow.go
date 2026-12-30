package main

import (
	"regexp"
	"strings"
)

var (
	// entry is a key of a workflow with its value, after any dashes of a list.
	entry = regexp.MustCompile(`^([ \t]*(?:-[ \t]+)*)["']?([\w.-]+)["']?:(?:[ \t]+(.*))?$`)
	// scalar is the mark that starts a block of text on the next line.
	scalar = regexp.MustCompile(`^[|>][-+0-9]*[ \t]*(?:#.*)?$`)
	// aside is what may stand before a value: an anchor, and then a comment in place of any value.
	aside      = regexp.MustCompile(`^(?:&\S+(?:[ \t]+|$))?(?:#.*)?`)
	expression = regexp.MustCompile(`\$\{\{.*?\}\}`)
)

// inWorkflow notes each step that runs Python.
func inWorkflow(text string) []note {
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	var found []note
	for i := 0; i < len(lines); i++ {
		parts := entry.FindStringSubmatch(lines[i])
		if parts == nil {
			continue
		}
		end := blockEnd(lines, i, len(parts[1]))
		value := aside.ReplaceAllString(parts[3], "")
		found = append(found, inEntry(parts[2], value, lines[i+1:end], i+1)...)
		if value != "" {
			i = end - 1
		}
	}
	return found
}

// blockEnd is the line after the ones that belong to the key at this indent.
func blockEnd(lines []string, at, indent int) int {
	end := at + 1
	for end < len(lines) {
		line := lines[end]
		if strings.TrimSpace(line) != "" && len(line)-len(strings.TrimLeft(line, " ")) <= indent {
			break
		}
		end++
	}
	return end
}

// inEntry judges one key, whose value is on its line or in the block under it.
func inEntry(key, value string, block []string, line int) []note {
	switch key {
	case "run":
		return inShell(command(value, block), line)
	case "shell":
		return when(isPythonPath(bare(value)), line, "Python reads this step")
	case "uses":
		return when(strings.HasPrefix(bare(value), "actions/setup-python@"), line, "this step installs Python")
	}
	return nil
}

func when(isWrong bool, line int, text string) []note {
	if !isWrong {
		return nil
	}
	return []note{{line, text}}
}

// command is the text of a run key, with its first line where the key is.
func command(value string, block []string) string {
	if scalar.MatchString(value) {
		value = ""
	}
	text := strings.Join(append([]string{bare(value)}, block...), "\n")
	return expression.ReplaceAllString(text, "expression")
}

// bare is a value without the quotes around it.
func bare(value string) string {
	value = strings.TrimSpace(value)
	for _, quote := range []string{`"`, `'`} {
		if len(value) > 1 && strings.HasPrefix(value, quote) && strings.HasSuffix(value, quote) {
			return value[1 : len(value)-1]
		}
	}
	return value
}
