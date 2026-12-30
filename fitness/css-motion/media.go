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
	// asked is the question with a not that wraps it alone.
	asked  = regexp.MustCompile(`(?:not ?)?` + feature.String())
	filler = regexp.MustCompile(`\b(?:screen|all|only|and)\b|[() ]`)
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
	return answerOf(text) == reduce && filler.ReplaceAllString(asked.ReplaceAllString(text, ""), "") == ""
}

// answerOf is the answer one query waits for, or "" when it applies under both.
func answerOf(query string) string {
	query, isNegated := strings.CutPrefix(strings.ToLower(query), "not ")
	at := feature.FindStringIndex(query)
	if at == nil || strings.Contains(query, " or ") {
		return ""
	}
	isWelcome := strings.Contains(query[at[0]:at[1]], welcome)
	for _, isFlipped := range []bool{isNegated, strings.HasSuffix(strings.TrimSpace(query[:at[0]]), "not")} {
		isWelcome = isWelcome != isFlipped
	}
	if isWelcome {
		return welcome
	}
	return reduce
}
