# xcode-tooling

Shared Xcode Cloud scripts and fastlane lanes for the may-journal Swift apps, released by tag.

## Example

```make
# An app copies these targets into its Makefile, for the release it pins.
XCODE_TOOLING_VERSION = $(shell cat ci_scripts/xcode-tooling.version)
JOURNEY = go run github.com/may-journal/xcode-tooling/cmd/journey@$(XCODE_TOOLING_VERSION)

.PHONY: journey journey-check

# Writes a page for each screen, and one map of them all. It needs Go and Node, on a Mac or in CI.
journey:
	$(JOURNEY) build

# Opens every screen of that map in Playwright's Chromium, and names each fault.
journey-check:
	$(JOURNEY) check
```
