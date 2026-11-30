#!/bin/sh
# Usage: screenshots-frames.sh <requirement doc>, as screenshots.sh or an app's own capture runs it.
# It prints one line per store frame the doc names: acceptance number, file name and headline, tab-separated.
set -u
doc=${1:?usage: screenshots-frames.sh <requirement doc>}
[ -f "$doc" ] || {
	echo "screenshots: no requirement doc at $doc" >&2
	exit 66
}
# A numbered requirement opens an acceptance, and so does the older dash form, "- 0001.2".
# The first quoted THEN under "WHEN I look at the <name>" is that frame's headline.
frames=$(awk '
	/^[0-9]+\. / { number = $1 + 0; name = "" }
	/^- [0-9]+\.[0-9]+$/ { split($2, id, "."); number = id[2] + 0; name = "" }
	/[Ww][Hh][Ee][Nn] I look at the / {
		name = $0
		sub(/.*[Ww][Hh][Ee][Nn] I look at the /, "", name)
		sub(/[ \t]+$/, "", name)
		name = tolower(name)
		gsub(/ /, "-", name)
	}
	/[Tt][Hh][Ee][Nn] .*".*"/ && name != "" {
		split($0, words, "\"")
		printf "%d\t%02d-%s\t%s\n", number, number, name, words[2]
		name = ""
	}
' "$doc")
[ -n "$frames" ] || {
	echo "screenshots: $doc names no frames" >&2
	exit 1
}
printf '%s\n' "$frames"
