package main

import (
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kittest"
)

func Test0022_4(t *testing.T) {
	kittest.Table(t, rule, []kittest.Case{
		{Name: "native controls", Files: map[string]string{"a.html": `<button role="tab" tabindex="-1">x</button><div role="alert"></div><section tabindex="0"></section><!-- <div role=button> -->`}},
		{Name: "a box as a button", Files: map[string]string{"a.html": "<div\n role='Button' tabindex=0>x</div>"}, Want: []string{
			"a.html:2: <div> has the role button; use a <button>",
		}},
		{Name: "a box as a link", Files: map[string]string{"a.html": `<span {{if .URL}}role="link"{{end}}>x</span>`}, Want: []string{
			"a.html:1: <span> has the role link; use an <a> with an href",
		}},
		{Name: "a box that takes focus", Files: map[string]string{"a.html": `<span tabindex="-1">x</span>`}, Want: []string{
			"a.html:1: <span> has a tabindex; use a <button> or an <a>, or a <section> for a part that scrolls or takes focus",
		}},
	})
}
