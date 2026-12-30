#!/bin/sh
# Usage: icon.sh <bundle>; an app runs it as ci_scripts/xcode-tooling.sh icon.sh <bundle> from the app's root.

# Inputs:  <bundle>, an Icon Composer .icon folder whose Assets/ holds numbered SVG or PNG layers,
#          back to front; each SVG may carry an icon-composer comment, as build_icon.sh -h describes.

# Outputs: <bundle>/icon.json, rewritten in place from those layers by build_icon.sh --sync, then
#          compiled with actool when Xcode is installed. A bad layer fails the run naming its file.

# It needs the swift that Xcode or its command line tools install; macOS alone has only a stub.
set -eu

bundle=${1:?usage: icon.sh <bundle.icon>}
exec sh "$(dirname "$0")/build_icon.sh" --sync "$bundle"
