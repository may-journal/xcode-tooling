package requirements

import (
	"path/filepath"
	"testing"
)

// namedMap is the sample's map, built under another name.
func namedMap(t *testing.T, name string) string {
	t.Helper()
	needsBrowser(t)
	app := pebbles(t)
	changesText(t, app, "project.yml", "DisplayName: Pebbles", "DisplayName: "+name)
	builds(t, app)
	return filepath.Join(app, ".build", "journey")
}

func Test0048_1(t *testing.T) {
	t.Parallel()
	t.Run("0048.1.1 names of any length", func(t *testing.T) {
		t.Parallel()
		for _, name := range []string{"Ink", "Copper Kettle", "Copper Kettle Household Notebook for Two"} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				out, code := opensMap(t, namedMap(t, name), "1440x900 768x1024 320x640")
				sees(t, out, code, 0, "1440x900: 14 screens", "768x1024: 14 screens", "320x640: 14 screens", "0 faults")
			})
		}
	})
	t.Run("0048.1.2 a name on two lines", func(t *testing.T) {
		catches(t, harm{"1440x900", mapPage, `href="#phone">Pebbles<`, `href="#phone">Copper<br>Kettle<`, "the name in the bar takes 2 lines"})
	})
	t.Run("0048.1.3 a line through the title", func(t *testing.T) {
		catches(t, harm{"1440x900", mapScript, "title.bottom + 22", "title.bottom - 22", "phone: a line touches the title"})
	})
	t.Run("0048.1.4 a line left behind", func(t *testing.T) {
		catches(t, harm{"1440x900", mapScript, "draw(root.dataset.shown ?? '')", "reading()", "phone, in a window that grew: a line touches the title"})
	})
}

func Test0048_2(t *testing.T) {
	t.Parallel()
	t.Run("0048.2.1 on a phone", func(t *testing.T) {
		t.Parallel()
		out, code := opensMap(t, builtMap(t), "390x844")
		sees(t, out, code, 0, "0 faults")
	})
	t.Run("0048.2.2 the map alone", func(t *testing.T) {
		catches(t, harm{"1440x900", mapScript, "openScreen(next, before !== undefined)", "before === undefined || openScreen(next, true)", ": the screen is not in sight"})
	})
}
