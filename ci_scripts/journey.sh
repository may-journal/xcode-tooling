#!/bin/sh
# Usage: journey.sh; an app runs it as ci_scripts/xcode-tooling.sh journey.sh from the app's root.

# It runs on a developer's Mac or in CI, and never on Xcode Cloud, which has neither Go nor Node.

# Inputs:  JOURNEY_CONFIG, the app's journey, marketing/journey/journey.json by default, beside its pictures.
#          internal/config/config.go lists what it holds. JOURNEY_CAPTURES, optional, a folder of captures to save first.

# Outputs: a Markdown page for each screen, and the map as a folder of static files, both where the config says.
#          JOURNEY_SITE names another folder for the map, and JOURNEY_PAGE a file to hold all of it as one page.

# It exits 66 without the config and 78 after naming every fault in it. It exits 69 without the Go and Node it needs.
set -eu

tools=$(cd "$(dirname "$0")/.." && pwd)
needs=$(sed -n 's/^go //p' "$tools/go.mod")
has=$(cd "$tools" && go env GOVERSION 2>/dev/null) || has="not there"
[ "$(printf 'go%s\n%s\n' "$needs" "$has" | sort -V | head -n 1)" = "go$needs" ] || {
	echo "journey: needs Go $needs or later, and this is $has; run brew install go" >&2
	exit 69
}
# Node takes the types out of the page's code, which it does from 22.18 on.
node -e 'process.exit(process.features.typescript ? 0 : 1)' >/dev/null 2>&1 || {
	echo "journey: needs Node 22.18 or later, and this is $(node --version 2>/dev/null || echo not there); run brew install node" >&2
	exit 69
}
made=$(mktemp -d)
trap 'rm -rf "$made"' EXIT
go -C "$tools" build -o "$made/journey" ./cmd/journey
"$made/journey" "$@"
