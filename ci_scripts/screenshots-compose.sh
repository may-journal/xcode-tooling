#!/bin/sh
# Usage: screenshots-compose.sh <config> <frames> <captures> <output>, as screenshots.sh or an app's own capture runs it.
# It joins the compose tool's Swift files into one script and runs it, since Swift runs one file.
set -eu
parts=$(cd "$(dirname "$0")" && pwd)/screenshots-compose
joined=$(mktemp -d)
trap 'rm -rf "$joined"' EXIT
# main.swift holds the statements that run, so it comes last.
cat "$parts/Config.swift" "$parts/Brand.swift" "$parts/Layout.swift" "$parts/main.swift" >"$joined/compose.swift"
xcrun swift "$joined/compose.swift" "$@"
