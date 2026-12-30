#!/bin/sh
# Usage: journey-check.sh; an app runs it as ci_scripts/xcode-tooling.sh journey-check.sh from the app's root.

# Inputs:  JOURNEY_CONFIG, as journey.sh reads it. JOURNEY_SHOTS, optional, a folder to put pictures of the map in,
#          and JOURNEY_SHOOT, addresses to picture beside each device's map, such as "phone/home phone/settings".

# Outputs: the map in a folder of its own that is gone after the run, and a line for each window size.
#          A fault, such as a picture out of shape or a screen that never opens, fails the run by name.

# It is for a developer's Mac, not Xcode Cloud: it needs Node and Playwright's Chromium, and exits 69 without them.
set -eu

# Node takes the types out of the check itself, which it does from 22.18 on.
node -e 'process.exit(process.features.typescript ? 0 : 1)' >/dev/null 2>&1 || {
	echo "journey-check: needs Node 22.18 or later" >&2
	exit 69
}
here=$(cd "$(dirname "$0")" && pwd)
site=$(mktemp -d)
trap 'rm -rf "$site"' EXIT
JOURNEY_SITE="$site/map" JOURNEY_PAGE='' sh "$here/journey.sh" map
node "$here/../internal/site/check/main.ts" "$site/map"
