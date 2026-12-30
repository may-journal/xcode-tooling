#!/bin/sh
# Usage: journey.sh; an app runs it as ci_scripts/xcode-tooling.sh journey.sh from the app's root.

# Inputs:  JOURNEY_CONFIG, the app's journey, marketing/journey/journey.json by default, beside its pictures.
#          journey/shared.py lists its keys. JOURNEY_CAPTURES, optional, a folder of new captures to save first.

# Outputs: a Markdown page for each screen, and the map as a folder of static files, both where the config says.
#          JOURNEY_SITE names another folder for the map, and JOURNEY_PAGE a file to hold all of it as one page.

# It exits 66 without the config, 78 when the config lacks a key, and 1 on a way to nowhere, which it names.
# It needs the python3 that Xcode's command line tools install; macOS alone has only a stub.
set -eu

python3 -c '' >/dev/null 2>&1 || {
	echo "journey: python3 is not installed" >&2
	exit 69
}
tools=$(dirname "$0")/journey
python3 -B "$tools/pages.py"
python3 -B "$tools/map.py"
