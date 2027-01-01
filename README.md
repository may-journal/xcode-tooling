# xcode-tooling

Shared Xcode Cloud scripts and fastlane lanes for the may-journal Swift apps, released by tag.

## Example

```sh
# Builds a map of the app's screens from the pictures its tests took, and opens it in the browser. Run it in the app's root.
go run github.com/may-journal/xcode-tooling/cmd/journey@v1 open
```

```make
# An app copies these targets into its Makefile, for the release it pins.
XCODE_TOOLING_VERSION = $(shell cat ci_scripts/xcode-tooling.version)
JOURNEY = go run github.com/may-journal/xcode-tooling/cmd/journey@$(XCODE_TOOLING_VERSION)
CAPTURE = go run github.com/may-journal/xcode-tooling/cmd/capture@$(XCODE_TOOLING_VERSION)

.PHONY: captures release-captures tag-captures journey journey-check

# Runs every requirement test that names a moment, and saves each picture in .build/captures.
captures:
	$(CAPTURE) all

# Takes and frames what one release shows, as in make release-captures RELEASE=1.3.
release-captures:
	$(CAPTURE) release marketing/releases/$(RELEASE).json

# Takes a past release's pictures again from its tag, as in make tag-captures RELEASE=1.0.0, and saves them in .build/tags.
tag-captures:
	$(CAPTURE) tag $(RELEASE)

# Writes one map of every screen in .build/journey, from the requirement docs, the journey diagram, the sizes in
# fastlane/screenshots.json and what the tests captured, and opens it. Nobody keeps a config for it. It needs Go and
# Node on a Mac. In CI, build takes the place of open, and build -site FOLDER writes what a public website can show.
journey:
	$(JOURNEY) open

# Opens every screen of that map in Playwright's Chromium, and names each fault.
journey-check:
	$(JOURNEY) check
```

```jsonc
// An app whose pictures come from two test targets names the second in fastlane/screenshots.json. Each simulator size
// runs both, and every test runs only in the target whose folder holds it.
{
  "scheme": "Notes",
  "test": "NotesTests",
  "secondTarget": { "target": "NotesUITests", "scheme": "NotesUITests" }
}
```

```sh
# Prints each step that takes the newest marketing/releases/<version>.json on main to the App Store, and sends nothing.
# Without dry_run it submits the release for review. Run it again at any time: it skips what is done.
fastlane ship dry_run:true
```

```yaml
# An app's .github/workflows/ship.yml ships a release once its file, words or pictures reach main. A push that changes
# only the file's website words, or an older release, sends nothing and passes. A hand start sends what is left, and is a
# dry run unless you clear the box. Give it a commit to ship another one, such as a fix after a build that failed.
on:
  push:
    branches: [main]
    paths: [marketing/releases/**, fastlane/metadata/**, fastlane/screenshots.json]
  workflow_dispatch:
    inputs:
      commit: { type: string, description: The commit to ship if not the last change of the release }
      dry-run: { type: boolean, default: true, description: Print each step and send nothing }
jobs:
  ship:
    uses: may-journal/xcode-tooling/.github/workflows/ship.yml@v1
    with:
      commit: ${{ inputs.commit }}
      dry-run: ${{ inputs.dry-run || false }}
    secrets: inherit
```

```yaml
# An app's .github/workflows/release-tag.yml tags each release once Apple has released it. Apple's mail is the cue to
# start it by hand; otherwise the next push to main does.
on:
  push:
    branches: [main]
  workflow_dispatch:
jobs:
  tag:
    uses: may-journal/xcode-tooling/.github/workflows/ship.yml@v1
    with:
      only-tag: true
    secrets: inherit
```
