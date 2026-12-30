package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

// stopFix is what each box that takes the Tab key should be.
const stopFix = "; use a <button> or an <a>, a <section> for a part that scrolls, or tabindex=\"-1\" for a place a script moves focus to"

func Test0022_4(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "native controls", Files: map[string]string{"a.html": `<button role="tab" tabindex="-1">x</button><div role="alert"></div><section tabindex="0"></section><!-- <div role=button> -->`}},
		{Name: "a place a script moves focus to", Files: map[string]string{"a.html": `<div role="dialog" tabindex="-1"></div><span tabindex="{{.Place}}">x</span>`}},
		{Name: "a box as a button", Files: map[string]string{"a.html": "<div\n role='Button' tabindex=0>x</div>"}, Want: []string{
			"a.html:2: <div> has the role button; use a <button>",
		}},
		{Name: "a box as a link", Files: map[string]string{"a.html": `<span {{if .URL}}role="link"{{end}}>x</span>`}, Want: []string{
			"a.html:1: <span> has the role link; use an <a> with an href",
		}},
		{Name: "a button that no one can tab to", Files: map[string]string{"a.html": `<div role="button" tabindex="-1">x</div>`}, Want: []string{
			"a.html:1: <div> has the role button; use a <button>",
		}},
		{Name: "a box that takes clicks", Files: map[string]string{"a.html": `<div onclick="go()" tabindex="-1">x</div>`}, Want: []string{
			"a.html:1: <div> has a click handler; use a <button>, or an <a> with an href",
		}},
		{Name: "boxes that stop the Tab key", Files: map[string]string{"a.html": "<span tabindex=0>x</span>\n<div tabindex=2>x</div>"}, Want: []string{
			"a.html:1: <span> is a stop for the Tab key" + stopFix,
			"a.html:2: <div> is a stop for the Tab key" + stopFix,
		}},
	})
}
