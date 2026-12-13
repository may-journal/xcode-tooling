#!/bin/sh
# Usage: screenshots-frames.sh <config>; it prints each store frame's number, file name and headline, tab-separated.
# The config's "frames" list holds them, else the doc its "requirement" names; a path not ending in .json is that doc.

# A frames entry has a number, a name and a headline, in the order the store shows them.
# An example is {"number": 1, "name": "day-view", "headline": "Every photo has a story."}.

# The number is a whole number from one, the acceptance number of the test that reaches the frame.
# Two frames never share a number.

# The name is lowercase words joined by dashes, and the file is NN-name.
# The headline is one line with no tab and no comma.

# A bad entry exits 78 naming the config.

# A config with no frames key still reads the requirement doc its requirement key names.
# One numbered requirement is one frame, whose step reads WHEN I look at the <name>.

# The first quoted THEN step of that requirement is the headline.
# The doc is a fallback for an app that has not moved its frames, and frames wins when both are set.
set -u
source=${1:?usage: screenshots-frames.sh <screenshots config>}
[ -f "$source" ] || {
	echo "screenshots: no config at $source" >&2
	exit 66
}
doc=$source
case $source in
*.json)
	command -v jq >/dev/null 2>&1 || {
		echo "screenshots: jq is not installed" >&2
		exit 69
	}
	jq -e . "$source" >/dev/null 2>&1 || {
		echo "screenshots: $source is not valid JSON" >&2
		exit 78
	}
	if [ "$(jq 'has("frames")' "$source")" = true ]; then
		# Each frame needs a whole number from one, a lowercase dashed name and a headline.
		# Two frames never share a number, since each test leaves one capture named for its number.
		frames=$(jq -r --arg config "$source" '
			def bad($why): ("screenshots: \($config) frames " + $why + "\n") | halt_error(78);
			.frames as $list
			| if ($list | type) != "array" or ($list | length) == 0 then bad("must be a list with at least one frame") else . end
			| ($list | to_entries[]) as $entry | $entry.value as $frame
			| if ($frame | type) != "object" then bad("entry \($entry.key + 1) is not an object") else . end
			| if ($frame.number | type) != "number" or $frame.number < 1 or $frame.number != ($frame.number | floor) then bad("entry \($entry.key + 1) needs a whole number from one") else . end
			| if ($frame.name | type) != "string" or ($frame.name | test("^[a-z0-9]+(-[a-z0-9]+)*$") | not) then bad("entry \($entry.key + 1) needs a lowercase dashed name") else . end
			| if ($frame.headline | type) != "string" or ($frame.headline | test("^\\s*$|[\\t\\r\\n,]")) then bad("entry \($entry.key + 1) needs a one-line headline with no comma") else . end
			| if ([$list[].number] | map(select(. == $frame.number)) | length) > 1 then bad("name two frames numbered \($frame.number)") else . end
			| "\($frame.number)\t\(if $frame.number < 10 then "0" else "" end)\($frame.number)-\($frame.name)\t\($frame.headline)"
		' "$source") || exit 78
		printf '%s\n' "$frames"
		exit 0
	fi
	doc=$(jq -r '.requirement // empty' "$source")
	[ -n "$doc" ] || {
		echo "screenshots: $source names no frames and no requirement doc" >&2
		exit 78
	}
	;;
esac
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
