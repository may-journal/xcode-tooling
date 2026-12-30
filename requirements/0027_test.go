package requirements

import "testing"

func Test0027_1(t *testing.T) {
	t.Parallel()
	for name, test := range nameCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := pebbles(t)
			changesConfig(t, app, test.swaps...)
			writesText(t, app, "docs/journey/list.md", "made by hand")
			out, code := runScript(t, app, "journey.sh")
			sees(t, out, code, 78, test.want)
			holds(t, "the page", readsText(t, app, "docs/journey/list.md"), "made by hand")
		})
	}
}

func Test0027_2(t *testing.T) {
	t.Parallel()
	for name, branches := range branchCases {
		t.Run(name, func(t *testing.T) { drawsNoBranch(t, branches) })
	}
}
