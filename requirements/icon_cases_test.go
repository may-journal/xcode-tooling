package requirements

import "strings"

// iconCase is one run of the icon tool: the files in the app's root, and the arguments it gets.
type iconCase struct {
	files map[string]string
	args  []string
	// actool plays Apple's compiler: "passes", "fails" or "missing". An empty one skips that compile.
	actool string
}

const (
	iconSVG    = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024"><circle r="300"/></svg>`
	iconBundle = "AppIcon.icon"
	iconAssets = iconBundle + "/Assets/"
	iconFile   = iconBundle + "/icon.json"
)

// noted is an SVG whose icon-composer comment holds these lines.
func noted(lines ...string) string {
	return "<!-- icon-composer\n" + strings.Join(lines, "\n") + "\n-->\n" + iconSVG
}

// synced is a sync of a bundle holding these files, given as name then body.
func synced(pairs ...string) iconCase {
	files := map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		name := iconAssets + pairs[i]
		if pairs[i] == "icon.json" {
			name = iconFile
		}
		files[name] = pairs[i+1]
	}
	return iconCase{files: files, args: []string{"--sync", iconBundle}}
}

// syncedWith is a sync of one plain layer with more arguments.
func syncedWith(args ...string) iconCase {
	one := synced("1-a.svg", iconSVG)
	one.args = append(one.args, args...)
	return one
}

// built is a run with these arguments beside two plain layers and a stale bundle.
func built(args ...string) iconCase {
	return iconCase{args: args, files: map[string]string{
		"mark.svg":              iconSVG,
		"art/01-Top Ring!.SVG":  noted("group: mark", "opacity: .5"),
		"art/photo.png":         "not really a picture",
		"art/notes.txt":         "notes",
		"Old.icon/icon.json":    `{"fill": {"solid": "old"}}`,
		"Old.icon/Assets/9.svg": iconSVG,
	}}
}

// checked is a sync of one plain layer that Apple's compiler then judges.
func checked(actool string) iconCase {
	one := syncedWith()
	one.actool = actool
	return one
}

// oneNote is a sync of a layer with one directive in front of a plain one.
func oneNote(line string) iconCase {
	return synced("1-back.svg", noted(line), "2-front.svg", iconSVG)
}

// badXML is a sync of a layer with this body.
func badXML(body string) iconCase { return synced("1-bad.svg", body) }

// kept is a sync of one picture, which can't carry a directive, over this manifest.
func kept(manifest string) iconCase { return synced("a.png", "", "icon.json", manifest) }

// iconCases are runs whose every byte iconSums records.
var iconCases = map[string]iconCase{
	// These prove how layers stack and take their names.
	"order by number":       synced("10-c.svg", iconSVG, "2-b.svg", iconSVG, "Z.svg", iconSVG, "a.png", "", "01-a.PNG", "", "notes.txt", ""),
	"order past 64 bits":    synced("99999999999999999999999-b.svg", iconSVG, "100000000000000000000000-c.svg", iconSVG, "5-a.svg", iconSVG),
	"order same number":     synced("1-B.svg", iconSVG, "01-a.svg", iconSVG, "٣-c.svg", iconSVG),
	"names beyond ASCII":    synced("1-café \"x\" \\ 日本 🎨.svg", iconSVG, "2-a.b.c.svg", iconSVG, ".svg", iconSVG),
	"name with a control":   synced("1-a\tb\x7f.svg", iconSVG),
	"groups split and join": synced("1.svg", noted("group: a", "specular: no"), "2.svg", noted("group: a"), "3.svg", iconSVG, "4.svg", noted("group: a", "specular: on")),

	// These hold directives that work.
	"every directive":       synced("1-a.svg", noted("  background: linear:#ff0000, #00FF0080", "layer-fill: white", "glass: false", "specular: off", "translucency: yes", "platforms: ios, macOS,tvos,watchos,ipados", "group: Mark One: two", "opacity: 0.25", "unknown: x", "no colon here")),
	"several comments":      synced("1-a.svg", noted("glass: no", "fill: black")+"<!--ICON-composer glass: yes-->"),
	"a comment on one line": synced("1-a.svg", "<!-- icon-composer opacity: 1 -->"+iconSVG),
	"no word break":         synced("1-a.svg", "<!-- icon-composers\nopacity: 7 -->"+iconSVG),
	"odd line ends":         synced("1-a.svg", "<!-- icon-composer\r\nglass: no\ropacity: 0.5\u2028group: g\u0085fill: #abc123\r\n-->"+iconSVG),
	"comment not UTF-8":     synced("1-a.svg", "<?xml version=\"1.0\" encoding=\"iso-8859-1\"?><!-- icon-composer\ngroup: a\xe9b\xe2\x82c\xf0\x9f\x98\xffd\xed\xa0\x80e\xc0\xaf -->"+iconSVG),
	"empty values":          synced("1-a.svg", noted("glass:", "opacity: ", "background:", "group:", "layer-fill:")),
	"fill none":             oneNote("layer-fill: None"),
	"fill eight digits":     oneNote("layer-fill: ##0a84ff80"),
	"solid background":      oneNote("background: SOLID : #123456"),
	"platforms commas":      oneNote("platforms: , ,"),
	"platforms watch":       oneNote("platforms: watchos"),
	"opacity whole":         oneNote("opacity: 1"),
	"opacity tiny":          oneNote("opacity: 1e-7"),
	"opacity edge":          oneNote("opacity: 0.0001"),
	"opacity spelled":       oneNote("opacity: +0_0.1_2E0"),
	"opacity minus zero":    oneNote("opacity: -0"),
	"opacity long":          oneNote("opacity: 0.1000000000000000055511151231257827"),

	// These hold directives that fail the run.
	"bad color":           oneNote("layer-fill: #12345"),
	"bad color quotes":    oneNote(`layer-fill: it's`),
	"bad color both":      oneNote(`layer-fill: it's "red" \ é`),
	"bad color hidden":    oneNote("layer-fill: a\tb\x7f\u00a0\u200b\ufeff日🎨\U000e0001"),
	"bad fill":            oneNote("fill: red"),
	"bad background":      oneNote("background: auto: #12"),
	"bad background kind": oneNote("background: Radial:#fff"),
	"no background kind":  oneNote("background: #0A84FF"),
	"bad linear":          oneNote("background: linear:#000000"),
	"bad linear three":    oneNote("background: linear:#000000,#000000,,#000000"),
	"bad platform":        oneNote("platforms: ios, Android"),
	"bad opacity":         oneNote("opacity: 2"),
	"bad opacity nan":     oneNote("opacity: nan"),
	"bad opacity inf":     oneNote("opacity: -Infinity"),
	"bad opacity word":    oneNote("opacity: half"),
	"bad opacity hex":     oneNote("opacity: 0x1"),
	"bad opacity line":    oneNote("opacity: 1__0"),
	"bad glass":           oneNote("glass: maybe"),
	"bad specular":        oneNote("specular: 2"),
	"bad translucency":    oneNote("translucency: t"),
	"bad front":           synced("1.svg", iconSVG, "2.svg", noted("glass: 3")),

	// Layers that are no valid XML.
	"xml empty":            badXML(""),
	"xml cut":              badXML(`<svg xmlns="http://www.w3.org/2000/svg"><circle`),
	"xml open tag":         badXML("<svg>\n  <g>\n"),
	"xml mismatch":         badXML("<svg>\n  <g></svg>"),
	"xml two roots":        badXML("<svg/><svg/>"),
	"xml text after":       badXML("<svg/>\nwords"),
	"xml words":            badXML("words"),
	"xml same attribute":   badXML(`<svg a="1" a="2"/>`),
	"xml bare attribute":   badXML(`<svg a=1/>`),
	"xml ampersand":        badXML("<svg>a & b</svg>"),
	"xml entity":           badXML("<svg>\n&nope;</svg>"),
	"xml entity in DTD":    badXML("<!DOCTYPE svg SYSTEM \"x.dtd\">\n<svg>\n  é&nope;</svg>"),
	"xml entity then bad":  badXML("<!DOCTYPE svg SYSTEM \"x.dtd\"><svg>&nope;<"),
	"xml bad then entity":  badXML("<!DOCTYPE svg SYSTEM \"x.dtd\"><svg><1>&nope;"),
	"xml entity attribute": badXML(`<!DOCTYPE svg SYSTEM "x.dtd"><svg a="&nope;"/>`),
	"xml own entity":       badXML(`<!DOCTYPE svg [<!ENTITY a "b"><!ENTITY r "&r;">]><svg>&a;</svg>`),
	"xml endless entity":   badXML(`<!DOCTYPE svg [<!ENTITY r "&r;">]><svg>&r;</svg>`),
	"xml prefix":           badXML(`<svg><x:g/></svg>`),
	"xml late declaration": badXML("\n<?xml version=\"1.0\"?><svg/>"),
	"xml bad declaration":  badXML(`<?xml version="1.0" encoding=utf-8?><svg/>`),
	"xml bad comment":      badXML(`<svg><!-- a -- b --></svg>`),
	"xml open comment":     badXML(`<svg><!-- a `),
	"xml open data":        badXML(`<svg><![CDATA[ a `),
	"xml control":          badXML("<svg>\x01</svg>"),
	"xml zero byte":        badXML("<svg>\x00</svg>"),
	"xml bad UTF-8":        badXML("<svg>\n caf\xe9</svg>"),
	"xml character zero":   badXML("<svg>&#0;</svg>"),
	"xml Latin 1":          badXML("<?xml version=\"1.0\" encoding=\"iso-8859-1\"?><svg>caf\xe9</svg>"),
	"xml Windows 1252":     badXML("<?xml version=\"1.0\" encoding=\"windows-1252\"?><svg>caf\xe9 \x93</svg>"),
	"xml Windows 1251":     badXML("<?xml version=\"1.0\" encoding=\"windows-1251\"?><svg>\xe9<x></svg>"),
	"xml shift JIS":        badXML("<?xml version=\"1.0\" encoding=\"shift_jis\"?><svg/>"),
	"xml UTF-16":           badXML("\xff\xfe<\x00a\x00/\x00>\x00"),
	"xml wrong UTF-16":     badXML("<?xml version=\"1.0\" encoding=\"utf-16\"?><svg/>"),
	"xml byte order mark":  badXML("\ufeff" + iconSVG),
	"xml past one read":    badXML("<svg>" + strings.Repeat("<g/>\n", 20000) + "</sv>"),

	// These prove the note about a small canvas.
	"canvas small":      badXML(`<svg viewBox="0 0 24 24.50"/>`),
	"canvas near":       badXML(`<svg viewBox = "0 0 1024.4 1023.6"/>`),
	"canvas offset":     badXML(`<svg viewBox="-1.5 -2 100 1024"/>`),
	"canvas commas":     badXML(`<svg viewBox="0,0,24,24"/>`),
	"canvas second":     badXML(`<svg data-viewBox="0 0 a b"><g viewBox="0 0 5 6"/></svg>`),
	"canvas far":        badXML("<svg><!--" + strings.Repeat("é", 4000) + `--><g viewBox="0 0 5 6"/></svg>`),
	"canvas not number": badXML(`<svg viewBox="0 0 1.2.3 1"/>`),
	"canvas dots":       badXML(`<svg viewBox="0 0 1024 ..."/>`),

	// What an existing manifest keeps.
	"keeps a picture's settings": kept(`{"fill": {"solid": "x", "n": [1, -0, 1.50, 1e400, 1E5, 123456789012345678901234567890, 1e16, 1e22, 12345678901234567.0, 5e-324, true, null, [], {}]}, "supported-platforms": {"squares": ["iOS"]}, "groups": [{"specular": false, "translucency": {"enabled": true, "value": 0.2}, "shadow": 1, "layers": [{"image-name": "a.png", "glass": false, "opacity": 1, "fill": {"solid": "Ã©\u00e9\uD83C\udfa8\ud800\/\n\u0001\"\\\u007f"}}]}]}`),
	"keeps by later group":       kept(`{"groups": [{"layers": []}, {}, {"layers": [{"image-name": "a.png", "opacity": 0.3}, {"image-name": "a.png", "opacity": "0.4"}]}]}`),
	"keeps nothing empty":        kept(`{"fill": {}, "groups": [], "supported-platforms": ""}`),
	"keeps nothing null":         kept(`{"fill": null, "groups": null}`),
	"keeps truths":               kept(`{"groups": [{"specular": 0, "translucency": {"enabled": "yes"}, "layers": [{"image-name": "a.png", "glass": "", "opacity": true}]}]}`),
	"keeps last of a key":        kept(`{"fill": {"b": 1, "a": 2, "b": 3}}`),
	"keeps not a number":         kept(`{"fill": {"a": NaN, "b": -Infinity, "c": Infinity}}`),
	"bad kept opacity":           kept(`{"groups": [{"layers": [{"image-name": "a.png", "opacity": "half"}]}]}`),
	"directive over kept": synced("1-a.svg", noted("specular: yes", "translucency: no", "glass: yes", "opacity: 0.75", "fill: #010203", "platforms: macos", "background: auto:#040506"),
		"icon.json", `{"fill": {"solid": "x"}, "groups": [{"specular": false, "translucency": {"enabled": true}, "layers": [{"image-name": "1-a.svg", "glass": false, "opacity": 0.1, "fill": {"solid": "y"}}]}]}`),
	"composed letters stay apart": synced("café.png", "", "icon.json", "{\"groups\": [{\"layers\": [{\"image-name\": \"cafe\u0301.png\", \"opacity\": 0.5}]}]}"),
	"manifest a list":             kept(`[1]`),
	"manifest broken":             kept(`{"fill": {"solid": "x"},}`),
	"manifest trailing":           kept(`{"fill": {"solid": "x"}} x`),
	"manifest bad number":         kept(`{"fill": {"solid": 01}}`),
	"manifest bad escape":         kept(`{"fill": {"solid": "\x"}}`),
	"manifest raw control":        kept("{\"fill\": {\"solid\": \"a\tb\"}}"),
	"manifest byte order mark":    kept("\ufeff{\"fill\": {\"solid\": \"x\"}}"),
	"manifest bad UTF-8":          kept("{\"fill\": {\"solid\": \"\xe9\"}}"),
	"manifest blank":              kept(" \n"),

	// These prove how the command line reads.
	"flags on a sync":      syncedWith("--background", "solid:#000", "--no-glass"),
	"all flags":            syncedWith("--background=solid:#000000", "--layer-fill", "black", "--no-glass", "--no-specular", "--translucency", "--platforms", "watchos,ios"),
	"flags shortened":      syncedWith("--tr", "--no-g", "--pl=macos", "--layer-f=none"),
	"flag bad platform":    syncedWith("--platforms", "palm"),
	"flag bad fill":        syncedWith("--layer-fill", "red"),
	"flag empty fill":      syncedWith("--layer-fill="),
	"flag no specular":     synced("1.svg", noted("specular: yes"), "icon.json", "{}"),
	"no arguments":         {},
	"output alone":         built("New.icon"),
	"layer alone":          built("--layer", "mark.svg"),
	"sync empty":           built("--sync", ""),
	"sync no value":        built("--sync"),
	"sync takes a flag":    built("--sync", "--no-glass"),
	"sync unknown dash":    built("--sync", "-x.icon"),
	"sync negative":        built("--sync", "-1.5"),
	"sync dash space":      built("--sync", "-a b.icon"),
	"sync no bundle":       built("--sync", "Missing.icon"),
	"sync not an icon":     built("--sync", "mark.svg"),
	"sync trailing slash":  built("--sync", "Old.icon/"),
	"sync no layers":       {files: map[string]string{iconAssets + "notes.txt": ""}, args: []string{"--sync", iconBundle}},
	"sync folder as layer": {files: map[string]string{iconAssets + "it's.svg/a": ""}, args: []string{"--sync", iconBundle}},
	"ambiguous flag":       built("--no", "New.icon"),
	"ambiguous with value": built("--lay=mark.svg"),
	"unknown flag":         built("New.icon", "--shiny", "--layer", "mark.svg", "extra"),
	"unknown short flag":   built("-x", "New.icon", "--layer", "mark.svg"),
	"value for a switch":   built("--no-glass=it's", "New.icon"),
	"help twice and more":  built("-hhx"),
	"value for help":       built("-hx"),
	"double dash":          built("--layer", "mark.svg", "--", "New.icon"),
	"double dash as layer": built("New.icon", "--layer", "--"),
	"double dash later":    built("New.icon", "--layer", "mark.svg", "--", "--no-glass"),
	"two outputs":          built("New.icon", "Other.icon", "--layer", "mark.svg"),
	"build one":            built("New.icon", "--layer", "mark.svg"),
	"build three":          built("New.icon", "--layer", "art/01-Top Ring!.SVG", "--layer=art/photo.png", "--layer", "mark.svg", "--background", "auto:#ffffff"),
	"build over":           built("Old.icon", "--layer", "Old.icon/Assets/9.svg"),
	"build in a folder":    built("a/b/New.icon", "--layer", "mark.svg"),
	"build not an icon":    built("New", "--layer", "mark.svg"),
	"build missing layer":  built("New.icon", "--layer", "nope.svg"),
	"build text layer":     built("New.icon", "--layer", "art/notes.txt"),
	"build bad background": built("New.icon", "--layer", "mark.svg", "--background", "red"),

	// These let Apple's compiler judge the bundle.
	"compiles":      checked("passes"),
	"won't compile": checked("fails"),
	"no compiler":   checked("missing"),
}
