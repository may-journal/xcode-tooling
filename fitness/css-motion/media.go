package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/xcode-tooling/fitness/internal/css"
)

// The two answers to the prefers-reduced-motion question.
const (
	welcome = "no-preference"
	reduce  = "reduce"
)

var (
	feature = regexp.MustCompile(`\( ?prefers-reduced-motion ?(?:: ?(reduce|no-preference) ?)?\)`)
	filler  = regexp.MustCompile(`\b(?:screen|all|only|and|not)\b|[() ]`)
)

// isUnder reports whether a rule applies under one answer. Every query of a list must welcome motion,
// but one that asks for nothing except reduce is enough.
func isUnder(rule *css.Rule, answer string) bool {
	return rule.Above(func(r *css.Rule) bool {
		if r.At != "media" {
			return false
		}
		queries := css.Split(r.Prelude)
		if answer == reduce {
			return slices.ContainsFunc(queries, isReduce)
		}
		return !slices.ContainsFunc(queries, func(q []css.Token) bool { return answerOf(css.Text(q)) != welcome })
	}) != nil
}

func isReduce(query []css.Token) bool {
	text := strings.ToLower(css.Text(query))
	return answerOf(text) == reduce && filler.ReplaceAllString(feature.ReplaceAllString(text, ""), "") == ""
}

// answerOf is the answer one query waits for, or "" when it applies under both.
func answerOf(query string) string {
	query = strings.ToLower(query)
	match := feature.FindStringSubmatch(query)
	if match == nil || strings.Contains(query, " or ") {
		return ""
	}
	isWelcome := match[1] == welcome
	if strings.HasPrefix(query, "not ") {
		isWelcome = !isWelcome
	}
	if isWelcome {
		return welcome
	}
	return reduce
}
