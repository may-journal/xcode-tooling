package app

import (
	"cmp"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// yamlName is the app's name in an XcodeGen project, and plistName in an Info.plist.
	yamlName  = regexp.MustCompile(`(?m)^\s*(?:INFOPLIST_KEY_)?CFBundleDisplayName:\s*["']?([^"'\n#]+)`)
	plistName = regexp.MustCompile(`<key>CFBundleDisplayName</key>\s*<string>([^<]*)</string>`)
	// targetSettings are the build settings of one target in one configuration of an Xcode project.
	targetSettings = regexp.MustCompile(`(?s)buildSettings = \{(.*?)\n\s*\};`)
)

// name is what stands under the app's icon, as its project has it, or else the scheme the captures use.
func (a *App) name() string {
	// An app without XcodeGen has no such file.
	body, _ := os.ReadFile(projectFile)
	found := cmp.Or(typed(firstIn(yamlName, string(body))), a.store.nameInXcode(), a.store.Scheme)
	if found == "" {
		a.faults.add("no CFBundleDisplayName in %s or the Xcode project, and no scheme in %s, which name the app", projectFile, storeFile)
	}
	return found
}

// nameInXcode is the name that the target with the config's bundle ID has in its settings, or in the Info.plist they name.
func (s *store) nameInXcode() string {
	body, err := os.ReadFile(filepath.Join(s.Project, "project.pbxproj"))
	if err != nil || s.Bundle == "" {
		return ""
	}
	for _, found := range targetSettings.FindAllStringSubmatch(string(body), -1) {
		if setting(found[1], "PRODUCT_BUNDLE_IDENTIFIER") == s.Bundle {
			return cmp.Or(typed(setting(found[1], "INFOPLIST_KEY_CFBundleDisplayName")), s.nameInPlist(setting(found[1], "INFOPLIST_FILE")))
		}
	}
	return ""
}

// nameInPlist is the name in an Info.plist, whose path starts beside the project.
func (s *store) nameInPlist(path string) string {
	// A target can have all of its Info.plist in the settings, and then it names no file.
	body, _ := os.ReadFile(filepath.Join(filepath.Dir(s.Project), strings.TrimPrefix(path, "$(SRCROOT)/")))
	return typed(html.UnescapeString(firstIn(plistName, string(body))))
}

// setting is the value of one build setting, without the quotes a value with a space has.
func setting(settings, key string) string {
	return strings.Trim(firstIn(regexp.MustCompile(`(?m)^\s*`+key+` = (.*);$`), settings), `"`)
}

// typed is a name as someone typed it, and nothing for one that Xcode fills in, such as $(PRODUCT_NAME) or ${PRODUCT_NAME}.
func typed(name string) string {
	if strings.Contains(name, "$(") || strings.Contains(name, "${") {
		return ""
	}
	return name
}

// firstIn is what the pattern's group first matches, without the spaces around it.
func firstIn(pattern *regexp.Regexp, text string) string {
	if found := pattern.FindStringSubmatch(text); found != nil {
		return strings.TrimSpace(found[1])
	}
	return ""
}
