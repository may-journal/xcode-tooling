#!/bin/sh
# Usage: icon.sh <bundle>; an app runs it as ci_scripts/xcode-tooling.sh icon.sh <bundle> from the app's root.

# Inputs:  <bundle>, an Icon Composer .icon folder whose Assets/ holds numbered SVG or PNG layers,
#          back to front; each SVG may carry an icon-composer comment, as build_icon.py describes.

# Outputs: <bundle>/icon.json, rewritten in place from those layers by build_icon.py --sync, then
#          compiled with actool when Xcode is installed. A bad layer fails the run naming its file.
set -eu

bundle=${1:?usage: icon.sh <bundle.icon>}
command -v python3 >/dev/null 2>&1 || {
	echo "icon: python3 is not installed" >&2
	exit 69
}
exec python3 "$(dirname "$0")/build_icon.py" --sync "$bundle"
