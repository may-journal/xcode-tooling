package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

// head is a whole head, up to its last part.
const head = `<!DOCTYPE html><html lang="en-US"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, maximum-scale=5"><title>Hi</title>`

// summary is that last part.
const summary = `<meta name="description" content="A page.">`

func Test0021_1(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a whole head", Files: map[string]string{"a.html": head + summary + `<body><svg><title>Cat</title></svg>`}},
		{Name: "a partial", Files: map[string]string{"a.html": `<p>{{.Name}}</p>`}},
		{Name: "a layout in two files", Files: map[string]string{"a.html": `{{template "top" .}}<p>`, "b.html": `{{define "top"}}` + head + summary + `{{end}}`}},
		{Name: "a layout that takes its title", Files: map[string]string{
			"a.html": `<!doctype html><html lang="{{.Lang}}"><meta charset=utf-8><meta name=viewport content="width=device-width"><title>{{block "title" .}}{{end}}</title>` + summary,
			"b.html": `{{define "title"}}B{{end}}`, "c.html": `{{define "title"}}{{end}}`,
		}, Want: []string{"c.html:1: the page has no title; add a <title> that says what the page is"}},
		{Name: "nothing", Files: map[string]string{"a.html": "\n<body>"}, Want: []string{
			"a.html:1: the charset is not first in the head; put <meta charset=\"utf-8\"> right after <head>",
			"a.html:1: the page does not start with a doctype; start the file with <!doctype html>",
			"a.html:1: the page has no <html lang>; add <html lang=\"en\">, or the language it is in",
			"a.html:1: the page has no description; add <meta name=\"description\" content=\"...\"> with one sentence about it",
			"a.html:1: the page has no title; add a <title> that says what the page is",
			"a.html:1: the page has no viewport; add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">",
		}},
		{Name: "each part wrong", Files: map[string]string{"a.html": `<!doctype html public "x">
<html lang="english please"><title>A</title><meta charset="utf-8">
<meta name="viewport" content="width=device-width, maximum-scale=1"><meta name="viewport" content="width = device-width, user-scalable = no"><meta name="viewport" content="width=900">
<title>B</title><meta name="description" content=" ">`}, Want: []string{
			"a.html:1: the doctype is an old one; start the file with <!doctype html>",
			"a.html:2: <html> names no language; add lang=\"en\", or the language the page is in",
			"a.html:2: the charset is not first in the head; put <meta charset=\"utf-8\"> right after <head>",
			"a.html:2: the page has no description; add <meta name=\"description\" content=\"...\"> with one sentence about it",
			"a.html:3: the viewport is not as wide as the device; set content=\"width=device-width, initial-scale=1\"",
			"a.html:3: the viewport stops zoom with maximum-scale=1; remove maximum-scale=1, so a person can enlarge the page",
			"a.html:3: the viewport stops zoom with user-scalable = no; remove user-scalable = no, so a person can enlarge the page",
			"a.html:4: the page has more than one <title>; keep one",
		}},
	})
}
