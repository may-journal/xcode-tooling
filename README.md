# xcode-tooling

Shared Xcode Cloud scripts and fastlane lanes for the may-journal Swift apps, released by tag.

## Example

```make
# An app copies these targets into its Makefile, for the release it pins.
XCODE_TOOLING_VERSION = $(shell cat ci_scripts/xcode-tooling.version)
JOURNEY = go run github.com/may-journal/xcode-tooling/cmd/journey@$(XCODE_TOOLING_VERSION)
CAPTURE = go run github.com/may-journal/xcode-tooling/cmd/capture@$(XCODE_TOOLING_VERSION)

.PHONY: captures release-captures journey journey-check

# Runs every requirement test that names a moment, and saves each picture in .build/captures.
captures:
	$(CAPTURE) all

# Takes and frames what one release shows, as in make release-captures RELEASE=1.3.
release-captures:
	$(CAPTURE) release marketing/releases/$(RELEASE).json

# Writes one map of every screen in .build/journey, from the requirement docs, the journey diagram, the sizes in
# fastlane/screenshots.json and what the tests captured. Nobody keeps a config for it. It needs Go and Node, on a
# Mac or in CI.
journey:
	$(JOURNEY) build

# Opens every screen of that map in Playwright's Chromium, and names each fault.
journey-check:
	$(JOURNEY) check
```
