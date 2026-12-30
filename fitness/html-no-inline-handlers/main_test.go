package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0022_2(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "a listener in a file", Files: map[string]string{"a.html": `<button data-onclick="x" title="onclick">Go</button><a href="/javascript:x">x</a>`}},
		{Name: "a handler", Files: map[string]string{"a.html": "<body\n onLoad='go()'>"}, Want: []string{
			"a.html:2: <body> has an onload attribute; listen for the event in a script file",
		}},
		{Name: "a handler in one arm", Files: map[string]string{"a.html": `<p {{if .Live}}onclick="{{.Do}}"{{end}}>`}, Want: []string{
			"a.html:1: <p> has an onclick attribute; listen for the event in a script file",
		}},
		{Name: "a link in disguise", Files: map[string]string{"a.html": "<a href=' Java&Tab;Script\n:go()'>x</a><form action=javascript:x>"}, Want: []string{
			"a.html:1: the href of <a> is a javascript: address; use a real address, or a <button> that a script file listens to",
			"a.html:2: the action of <form> is a javascript: address; use a real address, or a <button> that a script file listens to",
		}},
	})
}
