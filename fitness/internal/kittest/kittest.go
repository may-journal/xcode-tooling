// Package kittest runs a table of small repos through a check. It sits apart from
// kit so that no check carries Go's testing package.
package kittest

import (
	"slices"
	"testing"

	"github.com/may-journal/xcode-tooling/fitness/internal/kit"
)

// Case is one small repo, and what a check must say about it.
type Case struct {
	// Name says what the case proves.
	Name string
	// Files holds each file's text by its path.
	Files map[string]string
	// Want is each error line in order, and none when the check passes.
	Want []string
}

// Table judges each case.
func Table(t *testing.T, check kit.Check, cases []Case) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got := kit.Answer(check, &kit.Repo{Texts: c.Files})
			if !slices.Equal(got.Errors, c.Want) {
				t.Errorf("\n got %q\nwant %q", got.Errors, c.Want)
			}
			if got.Ok != (len(c.Want) == 0) {
				t.Errorf("ok is %v with %d errors", got.Ok, len(c.Want))
			}
		})
	}
}
