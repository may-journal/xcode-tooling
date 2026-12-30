// Package journey tells an app's screens as each device shows them, and as a tree of what leads where.
package journey

import (
	"regexp"
	"slices"

	"github.com/may-journal/xcode-tooling/internal/config"
)

var word = regexp.MustCompile(`\w+`)

// Spoken is the text with each word the device says in place of another, such as click for tap.
func Spoken(text string, device config.Device) string {
	return word.ReplaceAllStringFunc(text, func(one string) string {
		if other, ok := device.Swaps.Find(one); ok {
			return other
		}
		return one
	})
}

// Instead names each screen of the other devices that this one lacks, with the one here for the same requirement.
func Instead(c *config.Config, device config.Device) map[string]string {
	instead := map[string]string{}
	for _, other := range c.Devices {
		for _, screen := range other.Screens {
			if to := standsIn(device.Screens, screen); to != "" {
				instead[screen.Name] = to
			}
		}
	}
	return instead
}

// standsIn is the first screen here for the same requirement, or nothing when the screen itself is here.
func standsIn(here []config.Screen, lost config.Screen) string {
	if slices.ContainsFunc(here, func(screen config.Screen) bool { return screen.Name == lost.Name }) {
		return ""
	}
	at := slices.IndexFunc(here, func(screen config.Screen) bool { return screen.Requirement == lost.Requirement })
	if at < 0 {
		return ""
	}
	return here[at].Name
}
