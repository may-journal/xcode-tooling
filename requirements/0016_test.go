package requirements

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// iconLayer is an SVG layer on the 1024 canvas Icon Composer expects, with directive as its
// icon-composer comment, none when empty.
func iconLayer(directive string) string {
	comment := ""
	if directive != "" {
		comment = "<!-- icon-composer\n     " + directive + "\n-->\n"
	}
	return comment + `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024">` +
		`<circle cx="512" cy="512" r="300" fill="#ffffff"/></svg>` + "\n"
}

// iconManifest is the part of icon.json the tests read: each group's name and its layers' files.
type iconManifest struct {
	Groups []struct {
		Name   string `json:"name"`
		Layers []struct {
			ImageName string `json:"image-name"`
		} `json:"layers"`
	} `json:"groups"`
}

// syncsIcon runs icon.sh as an app's shim does, on AppIcon.icon holding the named back and front layers.
// It returns the run's output, its exit code and the app's root.
func syncsIcon(t *testing.T, backName, back, frontName, front string) (string, int, string) {
	t.Helper()
	app := appCheckout(t, map[string]string{
		"AppIcon.icon/Assets/" + backName:  back,
		"AppIcon.icon/Assets/" + frontName: front,
	})
	script, err := filepath.Abs(filepath.Join("..", "ci_scripts", "icon.sh"))
	mustDo(t, err)
	out, code := runTool(t, app, nil, "sh", script, "AppIcon.icon")
	return out, code, app
}

// readsManifest decodes the icon.json the run wrote into app's AppIcon.icon.
func readsManifest(t *testing.T, app string) iconManifest {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(app, "AppIcon.icon", "icon.json"))
	mustDo(t, err)
	var icon iconManifest
	mustDo(t, json.Unmarshal(body, &icon))
	return icon
}

// layerFiles lists every layer's file in icon.json order, front first.
func layerFiles(icon iconManifest) []string {
	var files []string
	for _, group := range icon.Groups {
		for _, layer := range group.Layers {
			files = append(files, layer.ImageName)
		}
	}
	return files
}

func Test0016_1(t *testing.T) {
	t.Parallel()
	out, code, app := syncsIcon(t, "2-back.svg", iconLayer(""), "10-front.svg", iconLayer(""))
	sees(t, out, code, 0)
	if got, want := layerFiles(readsManifest(t, app)), []string{"10-front.svg", "2-back.svg"}; !slices.Equal(got, want) {
		t.Errorf("icon.json lists layers %v, want the top layer first: %v", got, want)
	}
}

func Test0016_2(t *testing.T) {
	t.Parallel()
	t.Run("0016.2.1 one group", func(t *testing.T) {
		t.Parallel()
		out, code, app := syncsIcon(t, "01-back.svg", iconLayer("group: mark"), "02-front.svg", iconLayer("group: mark"))
		sees(t, out, code, 0)
		icon := readsManifest(t, app)
		if len(icon.Groups) != 1 || icon.Groups[0].Name != "mark" || len(icon.Groups[0].Layers) != 2 {
			t.Errorf("icon.json groups are %+v, want both layers in one group named mark", icon.Groups)
		}
	})
	t.Run("0016.2.2 a broken layer", func(t *testing.T) {
		t.Parallel()
		broken := map[string]string{
			"not valid SVG": `<svg xmlns="http://www.w3.org/2000/svg"><circle`,
			"a bad color":   iconLayer("layer-fill: #12345"),
			"a bad opacity": iconLayer("opacity: 2"),
		}
		for name, back := range broken {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				out, code, _ := syncsIcon(t, "01-back.svg", back, "02-front.svg", iconLayer(""))
				sees(t, out, code, 1, "01-back.svg")
			})
		}
	})
}

func Test0016_3(t *testing.T) {
	t.Parallel()
	tool := iconTool(t)
	if os.Getenv(recordsWith) != "" {
		recordsIcons(t, tool)
		return
	}
	if len(iconSums) != len(iconCases) {
		t.Errorf("the recording holds %d of %d cases", len(iconSums), len(iconCases))
	}
	for name, one := range iconCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run := runsIcon(t, one, tool...)
			if run.sum() != iconSums[name] {
				t.Errorf("the run left other bytes than the recorded run:\n%s", run)
			}
		})
	}
}
