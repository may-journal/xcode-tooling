#!/bin/sh
# Usage: line-coverage.sh <result bundle> <binary> <sources> [ignore regex]; it prints llvm-cov's per-file table and total.

# The bundle's run sets TEST_RUNNER_STORYBOOK_COVERAGE=1, so common-swift's coverage scope attaches each test's raw profile.
# A sandboxed app's own merged profile is never read.
set -eu
bundle=${1:?usage: line-coverage.sh <result bundle> <binary> <sources> [ignore regex]}
binary=${2:?usage: line-coverage.sh <result bundle> <binary> <sources> [ignore regex]}
sources=${3:?usage: line-coverage.sh <result bundle> <binary> <sources> [ignore regex]}
ignore=${4:-}
command -v jq >/dev/null 2>&1 || {
	echo "line-coverage: jq is not installed" >&2
	exit 69
}
[ -d "$bundle" ] || {
	echo "line-coverage: no result bundle at $bundle" >&2
	exit 66
}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
xcrun xcresulttool export attachments --path "$bundle" --output-path "$work" >/dev/null
# The export names each file by an ID; its manifest keeps the name the scope gave it.
set --
for file in $(jq -r '.[].attachments[]
	| select(.suggestedHumanReadableName | test("^storybook-coverage-(test|launch)-.*\\.profraw$"))
	| .exportedFileName' "$work/manifest.json" 2>/dev/null); do
	set -- "$@" "$work/$file"
done
[ "$#" -gt 0 ] || {
	echo "line-coverage: $bundle holds no coverage scope profiles; run the tests with TEST_RUNNER_STORYBOOK_COVERAGE=1" >&2
	exit 65
}
count=$#
xcrun llvm-profdata merge -sparse -o "$work/merged.profdata" "$@"
# A universal binary needs its slice named, and the tests ran on this Mac's own.
if [ -n "$ignore" ]; then
	xcrun llvm-cov report -instr-profile="$work/merged.profdata" -arch "$(uname -m)" "$binary" \
		-ignore-filename-regex="$ignore" "$sources"
else
	xcrun llvm-cov report -instr-profile="$work/merged.profdata" -arch "$(uname -m)" "$binary" "$sources"
fi
echo "line-coverage: merged $count profiles from $bundle"
