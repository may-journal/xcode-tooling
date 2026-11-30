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
# The first quoted THEN step under "WHEN I look at the <name>" is that frame's headline.
frames=$(awk '
	/^[0-9]+\. / { number = $1 + 0; name = "" }
	/^- [0-9]+\.[0-9]+$/ { split($2, id, "."); number = id[2] + 0; name = "" }
	# Another GIVEN or WHEN ends the steps of that frame, so no later quote becomes its headline.
	/^[ \t]*([0-9]+\.|-)[ \t]+([Gg][Ii][Vv][Ee][Nn]|[Ww][Hh][Ee][Nn]) / { name = "" }
	/^[ \t]*([0-9]+\.|-)[ \t]+[Ww][Hh][Ee][Nn] I look at the / {
		name = $0
		sub(/.*[Ww][Hh][Ee][Nn] I look at the /, "", name)
		sub(/[ \t]+$/, "", name)
		name = tolower(name)
		gsub(/ /, "-", name)
		# Each test leaves one capture named for its requirement, so a second frame has none.
		if (number in framed) {
			printf "screenshots: requirement %d names two frames\n", number >"/dev/stderr"
			exit 1
		}
		framed[number] = 1
	}
	/^[ \t]*([0-9]+\.|-)[ \t]+[Tt][Hh][Ee][Nn] .*"[^"]+"/ && name != "" {
		split($0, words, "\"")
		printf "%d\t%02d-%s\t%s\n", number, number, name, words[2]
		name = ""
	}
' "$doc") || exit 1
[ -n "$frames" ] || {
	echo "screenshots: $doc names no frames" >&2
	exit 1
}
printf '%s\n' "$frames"
