#!/bin/sh
# Usage: build_icon.sh -h shows every way to run it; icon.sh runs it as build_icon.sh --sync <bundle>.
# It joins the icon tool's Swift files into one script and runs it, since Swift runs one file.
set -eu
# An Xcode build can point SDKROOT at a phone, so this names the Mac. Linux has swift and no xcrun.
swift="xcrun --sdk macosx swift"
command -v xcrun >/dev/null || swift=swift
$swift --version >/dev/null 2>&1 || {
	echo "icon: swift is not installed" >&2
	exit 69
}
parts=$(dirname "$0")/build-icon
joined=$(mktemp -d)
trap 'rm -rf "$joined"' EXIT
# main.swift holds the statements that run, so it comes last.
for part in Text Files JSON XML Usage Arguments Values Layers Manifest Compiler main; do
	cat "$parts/$part.swift"
done >"$joined/build_icon.swift"
$swift "$joined/build_icon.swift" "$@"
