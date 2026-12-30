package requirements

import (
	"path/filepath"
	"strings"
	"testing"
)

// builtMap is the sample's map as a folder of files.
func builtMap(t *testing.T) string {
	t.Helper()
	needsBrowser(t)
	app := pebbles(t)
	out, code := runScript(t, app, "journey.sh")
	sees(t, out, code, 0)
	return filepath.Join(app, "out", "map")
}

// harm is one thing taken out of the page, and what the check has to say about it.
type harm struct{ size, file, old, broken, want string }

// catches fails the test unless the check passes the map as it is built, and names the harm once it is done.
func catches(t *testing.T, one harm) {
	t.Helper()
	t.Parallel()
	site := builtMap(t)
	out, code := runTool(t, ".", []string{"JOURNEY_SIZES=" + one.size}, "node", "../internal/site/check/main.ts", site)
	sees(t, out, code, 0, "0 faults")
	body := readsText(t, site, one.file)
	holds(t, one.file, body, one.old)
	writesText(t, site, one.file, strings.ReplaceAll(body, one.old, one.broken))
	out, code = runTool(t, ".", []string{"JOURNEY_SIZES=" + one.size}, "node", "../internal/site/check/main.ts", site)
	sees(t, out, code, 1, one.want)
}

const mapStyle = "journey.css"

func Test0026_1(t *testing.T) {
	t.Parallel()
	t.Run("0026.1.1 a way back under the bar", func(t *testing.T) {
		catches(t, harm{"390x844", mapStyle, "scroll-padding-block-start: var(--bar);", "", "has 0 ways back"})
	})
	t.Run("0026.1.1 the map under a screen", func(t *testing.T) {
		catches(t, harm{"1440x900", mapStyle, ".map {\n    visibility: hidden;", ".map {", "is covered"})
	})
	t.Run("0026.1.2 one page", func(t *testing.T) {
		t.Parallel()
		app := pebbles(t)
		out, code := runScript(t, app, "journey.sh", "JOURNEY_PAGE=out/one/index.html")
		sees(t, out, code, 0)
		page := readsText(t, app, "out/one/index.html")
		if many := strings.Count(page, "data:image/jpeg"); many != 14 {
			t.Errorf("the page holds %d pictures, want each of the 14 once", many)
		}
		if strings.Contains(page, "<img") {
			t.Error("the page has an image with no picture of its own")
		}
		needsBrowser(t)
		out, code = runTool(t, ".", []string{"JOURNEY_SIZES=1440x900"}, "node", "../internal/site/check/main.ts", filepath.Join(app, "out", "one"))
		sees(t, out, code, 0, "54 pictures, 0 faults")
	})
}
