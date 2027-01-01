#!/bin/sh
# Captures every App Store screenshot an app's fastlane/screenshots.json names, frames included.
# Exit 75 means a simulator is busy, so try again later.

# An app runs it as ci_scripts/xcode-tooling.sh screenshots.sh, or as fastlane ios screenshots, from the app's root.

# A test per frame reaches the frame, leaves a .wants file named for its acceptance number, and waits for .taken.
# The .wants file goes in the folder SCREENSHOT_SHUTTER names.

# SCREENSHOT_WINDOW, such as 669x951, asks for a window smaller than the simulator.

# Config keys label, project, scheme, bundle and test name the launchd label, which also names the lock and logs.
# They also name what to build and which test suite to run.

# Key secondTarget is another target for the simulator sizes, with its own scheme.
# The capture command adds its tests, and a run with none leaves it out.

# Config key grant lists privacy services to allow, so no system prompt covers a frame.
# Keys frames, output and background hold the scenes, the image folder and the color behind each headline.

# Key bare, when true, stops after the captures, so a run needs no frames and draws none.
# It goes on past a size that fails, and fails at its end.

# Test can hold several tests, one to a line, each of which runs.

# Config key requirement is optional, a doc of the scenes that is read only when there is no frames key.
# Key tokens is a design tokens stylesheet, by path or https URL, that colors and type steps can name.

# Config key brand holds the app's look on each frame, and the compose tool's Swift files read its parts.
# Key jobs is how many sizes run at once, a whole number from one, one by default.

# Config key watch lists the paths that count as an app change, beside the config and the requirement doc.
# Keys repo, branch, runsIssue, agent and trailer say where a watched capture publishes and notes each result.

# Config key sizes lists each folder, simulator device, final width and height, and optional window, capture, screen and datedStatusBar.
# Each size picks the newest runtime that supports its device.

# A size with a look, light or dark, shows the simulator in it and tells the test in SCREENSHOT_LOOK.

# A size with store false is a device for capture all alone, so a run with frames leaves it out.

# A size can shoot a window on a larger simulator, where capture is that simulator's pixels.
# Its screen is the corner the window fills.

# A size with platform mac has no simulator, so it shoots the Mac app's own window.
# That window stays behind every other one, at the size's window points.

# Its scheme, test and bundle win over the config's, and its skip lists the numbers of frames it leaves out.

# The Mac test makes the shutter folder, in the app's container, and each .wants file holds the window's number.
# The app that runs the capture needs Screen Recording, in System Settings under Privacy and Security.

# A Mac runs one copy of an app at a time, so its test waits for a lock that another checkout can share.
# It is /tmp/<bundle>.requirements.lock, held with lockf, or the file SCREENSHOTS_MAC_LOCK names.

# Two runs always differ by a few pixels, so a change under 0.02% of an image keeps the old file.

# Each device type boots once while the app builds, and the sizes then share one queue.
# Each size runs on its own clone, shutter and raw folder, and the next starts as a slot frees.

# The config's jobs, or SCREENSHOTS_JOBS, sets how many sizes run together.
# One is the default, since two at once stall a phone keyboard.

# A failed size fails the run after three tries, and no simulator outlives a run.
# A hung boot, clone or test times out, and SCREENSHOTS_CLONE_SECONDS bounds one clone, 120 by default.

# A run that cannot start names what is missing before it makes a simulator.
# It exits 69 without jq, 66 without the config, and 78 when the config is not JSON or lacks a needed setting.

# It also exits 75 while any simulator is booted, since one agent drives a simulator at a time.
set -u
config=${SCREENSHOTS_CONFIG:-fastlane/screenshots.json}
tools=$(cd "$(dirname "$0")" && pwd)
root=$(pwd)
prefix=screenshots-$$
data=.derivedData-screenshots
# A build takes the tests of any other scheme out of the app, so the second target has a folder of its own.
second_data=$data/second
raw=$root/.build/screenshots
value() { jq -r "$1" "$config"; }

# A run that cannot start says what is missing, before it takes the lock or makes a simulator.
stops() {
	echo "screenshots: $2" >&2
	exit "$1"
}
command -v jq >/dev/null 2>&1 || stops 69 "jq is not installed"
[ -f "$config" ] || stops 66 "no config at $config"
jq -e . "$config" >/dev/null 2>&1 || stops 78 "$config is not valid JSON"
# A run can ask for tests of the second target alone.
second_tests=$(value ".secondTarget.test // empty" 2>/dev/null)
second_scheme=$(value ".secondTarget.scheme // empty" 2>/dev/null)
needs="test"
[ -z "$second_tests" ] || needs=
for key in project scheme $needs output; do
	[ -n "$(value ".$key // empty" 2>/dev/null)" ] || stops 78 "$config sets no .$key"
done
[ "$(value '.sizes | length' 2>/dev/null)" -gt 0 ] 2>/dev/null || stops 78 "$config sets no .sizes"
bare=$(value ".bare // false")
[ "$bare" = true ] || [ "$(value 'has("frames") or ((.requirement // "") != "")' 2>/dev/null)" = true ] || stops 78 "$config sets no .frames"

jobs=${SCREENSHOTS_JOBS:-$(value '.jobs // 1')}
# How long one clone may take before that try gives up.
clone_seconds=${SCREENSHOTS_CLONE_SECONDS:-120}
# How long the tests of one size may take before that try gives up.
test_seconds=${SCREENSHOTS_TEST_SECONDS:-600}
# How long a Mac test waits for another checkout's to end.
lock_seconds=${SCREENSHOTS_MAC_LOCK_SECONDS:-1800}
# One lock for every app, since one agent drives a simulator at a time.
lock=${SCREENSHOTS_LOCK:-$HOME/Library/Caches/org.may-journal.screenshots.lock}

# A run with no slot would wait forever, so a bad jobs value stops it at once.
case $jobs in
"" | *[!0-9]* | 0)
	echo "screenshots: jobs must be a whole number above zero, not '$jobs'" >&2
	exit 64
	;;
esac

skip() {
	echo "screenshots: $1, skipping this run" >&2
	exit 75
}

# A lock held by a live run skips this one.
holds_lock() {
	mkdir "$lock" 2>/dev/null && return 0
	kill -0 "$(cat "$lock/pid" 2>/dev/null)" 2>/dev/null && skip "another capture holds the lock"
	return 0
}

# The newest runtime that can run a device type, since a new runtime can leave one out.
runtime_for() {
	xcrun simctl list -j runtimes | jq -r --arg type "$1" \
		'[.runtimes[] | select(.isAvailable and any(.supportedDeviceTypes[]; .identifier == $type))]
		 | last.identifier // error("no runtime runs \($type)")'
}

# Shoots the simulator each time the test leaves a .wants file; it stops with the lock.
# Display 1 is the lit screen on a device with two.
watches_shutter() {
	while [ -d "$lock" ]; do
		for wants in "$2"/*.wants; do
			[ -e "$wants" ] || continue
			xcrun simctl io "$1" screenshot --display=1 "${wants%.wants}.png" 2>/dev/null
			mv "$wants" "${wants%.wants}.taken"
		done
		sleep 0.05
	done
}

# Deletes the simulators whose names match a pattern; the lock's holder may reap dead runs'.
delete_simulators() {
	xcrun simctl list -j devices | jq -r --arg names "$1" \
		'.devices[][] | select(.name | test($names)) | .udid' | while read -r udid; do
		xcrun simctl shutdown "$udid" 2>/dev/null
		xcrun simctl delete "$udid"
	done
}

# Runs a command, stopping it after a number of seconds, so a hung simulator can't hold the lock.
within() {
	seconds=$1
	shift
	"$@" &
	task=$!
	# Stopping the timer stops its sleep too, so no timer outlives the step it bounds.
	# A sleep that has only just started can miss a plain stop, so it gets one that nothing misses.
	(
		nap=
		stopped=
		trap 'stopped=1; [ -z "$nap" ] || { kill -KILL "$nap" 2>/dev/null; wait "$nap"; exit; }' TERM
		sleep "$seconds" &
		nap=$!
		# A stop that came before the sleep had a name is honored here.
		[ -z "$stopped" ] || { kill -KILL "$nap" 2>/dev/null; exit; }
		wait "$nap"
		kill "$task" 2>/dev/null
	) >/dev/null 2>&1 &
	timer=$!
	wait "$task"
	finished=$?
	kill "$timer" 2>/dev/null
	wait "$timer" 2>/dev/null
	return $finished
}

# A shutdown can cut a file write short, and no clone can copy the unreadable file it leaves.
clears_cut_writes() {
	xcrun simctl list -j devices | jq -r --arg udid "$1" \
		'.devices[][] | select(.udid == $udid) | .dataPath' | while read -r path; do
		find "$path" -name '*.sb-*' -delete 2>/dev/null
	done
	# A folder find cannot read holds no cut write, so it never costs a good first boot.
	return 0
}

# Boots a device type once and leaves it shut down, since a clone skips the first boot's setup.
# A first boot can crash too, so it gets three tries.
makes_template() {
	type=com.apple.CoreSimulator.SimDeviceType.$1
	for attempt in 1 2 3; do
		udid=$(xcrun simctl create "$prefix-template-$1" "$type" "$(runtime_for "$type")")
		if within 180 xcrun simctl bootstatus "$udid" -b >/dev/null && xcrun simctl shutdown "$udid" &&
			clears_cut_writes "$udid"; then
			echo "$udid" >"$raw/$1.template"
			return 0
		fi
		xcrun simctl shutdown "$udid" 2>/dev/null
		xcrun simctl delete "$udid"
	done
	echo "screenshots: $1 never finished its first boot" >&2
	return 1
}

# One template per device type, one first boot at a time, so they stay light beside the build.
makes_templates() {
	for device in $(cut -f 2 "$raw/sizes.tsv" | sort -u); do
		makes_template "$device" || goes_on || return 1
	done
}

# clones_for <device type> <name> <log>: prints a new simulator's id, one clone at a time.
# A clone that hangs gives up after $clone_seconds, so it never holds the others back.
clones_for() {
	until mkdir "$raw/cloning" 2>/dev/null; do
		sleep 0.1
	done
	cloned=0
	within "$clone_seconds" xcrun simctl clone "$(cat "$raw/$1.template")" "$2" 2>>"$3" || cloned=$?
	rmdir "$raw/cloning"
	return $cloned
}

# runs_tests <tests, one to a line> <command and its words>: runs each test of the list, in bounded time.
# A target's name can have a space in it.
runs_tests() {
	tests=$1
	shift
	while IFS= read -r one; do
		set -- "$@" "-only-testing:$one"
	done <<-END
		$tests
	END
	within "$test_seconds" "$@"
}

# A bare run goes on past what failed, and fails at its end. A run with frames stops there.
goes_on() {
	missed=1
	[ "$bare" = true ]
}

# tests_simulator <scheme> <tests, one to a line> <result bundle> <build folder>: runs one target's tests, if it has any.
# It reads what shoots_once set for the size.
tests_simulator() {
	[ -n "$2" ] || return 0
	# SwiftUI's render thread can run a test library's main-actor closure.
	# These two settings stop Swift trapping on that during a capture.
	runs_tests "$2" env TEST_RUNNER_SWIFT_IS_CURRENT_EXECUTOR_LEGACY_MODE_OVERRIDE=legacy \
		TEST_RUNNER_SWIFT_UNEXPECTED_EXECUTOR_LOG_LEVEL=0 \
		TEST_RUNNER_SCREENSHOT_SHUTTER="$folder" TEST_RUNNER_SCREENSHOT_WINDOW="$window" \
		TEST_RUNNER_SCREENSHOT_LOOK="${look:-${TEST_RUNNER_SCREENSHOT_LOOK:-light}}" xcodebuild \
		test-without-building -scheme "$1" -project "$(value .project)" \
		-destination "id=$udid" -derivedDataPath "$4" -collect-test-diagnostics never \
		-resultBundlePath "$raw/$3.xcresult" >>"$log" 2>&1
}

# shoots_once <folder> <device type> <window size or nothing> <look or nothing>, in the size's own child.
# It starts with an empty folder, so a failed last try leaves the pictures it took.
shoots_once() {
	folder=$raw/$1
	rm -rf "$raw/$1.xcresult" "$raw/$1.second.xcresult" "${raw:?}/$1"
	mkdir -p "$folder"
	udid=$(clones_for "$2" "$prefix-$1" "$raw/$1.log") || return 1
	within 180 xcrun simctl bootstatus "$udid" -b >/dev/null
	xcrun simctl status_bar "$udid" override --time 9:41 --dataNetwork wifi --wifiMode active \
		--wifiBars 3 --cellularMode active --cellularBars 4 --batteryState charged --batteryLevel 100
	xcrun simctl ui "$udid" appearance "${4:-light}"
	for service in $(value '.grant[]?'); do
		xcrun simctl privacy "$udid" grant "$service" "$(value .bundle)"
	done
	watches_shutter "$udid" "$folder" &
	watcher=$!
	window=$3 look=$4 log=$raw/$1.log
	result=0
	tests_simulator "$(value .scheme)" "$(value .test)" "$1" "$data" || result=$?
	tests_simulator "$second_scheme" "$second_tests" "$1.second" "$second_data" || result=$?
	kill "$watcher" 2>/dev/null
	xcrun simctl shutdown "$udid" 2>/dev/null
	xcrun simctl delete "$udid"
	return $result
}

# A simulator run can crash, so each size gets three tries. A device that never booted gets none.
shoot() {
	[ -e "$raw/$2.template" ] || return 1
	for attempt in 1 2 3; do
		shoots_once "$@" && return 0
	done
	tail -n 20 "$raw/$1.log" >&2
	return 1
}

# shoots_still <window> <picture> <folder>: shoots the window until three pictures in a row are the same.
# A picture taken while photos still load would differ from run to run.
shoots_still() {
	same=0
	tries=0
	while [ "$same" -lt 2 ]; do
		tries=$((tries + 1))
		if [ "$tries" -gt 40 ]; then
			touch "$3.moving"
			return 1
		fi
		if ! screencapture -x -o -l "$1" "$2.next" 2>/dev/null || [ ! -s "$2.next" ]; then
			touch "$3.refused"
			return 0
		fi
		if cmp -s "$2.next" "$2"; then same=$((same + 1)); else same=0; fi
		mv "$2.next" "$2"
		sleep 0.2
	done
}

# Shoots the window whose number each .wants file holds, and notes a Mac that allows no picture of it.
watches_windows() {
	while [ -d "$lock" ]; do
		for wants in "$1"/*.wants; do
			[ -e "$wants" ] || continue
			number=$(basename "$wants" .wants)
			shoots_still "$(cat "$wants")" "$2/$number.png" "$2" || continue
			mv "$wants" "${wants%.wants}.taken"
		done
		sleep 0.05
	done
}

# sandbox_of <bundle>: the folder of a Mac app's sandbox. macOS can name it by a UUID, and notes the bundle in it.
sandbox_of() {
	sandboxes=$HOME/Library/Containers
	if [ ! -d "$sandboxes/$1" ]; then
		for sandbox in "$sandboxes"/*-*-*-*-*; do
			[ "$(plutil -extract MCMMetadataIdentifier raw "$sandbox/.com.apple.containermanagerd.metadata.plist" 2>/dev/null)" = "$1" ] || continue
			echo "$sandbox"
			return
		done
	fi
	echo "$sandboxes/$1"
}

# shoots_mac_once <folder> <window size or nothing> <scheme> <test> <bundle> <look or nothing>, which runs the Mac app's test.
shoots_mac_once() {
	# A sandboxed app writes only inside its own container.
	shutter=$(sandbox_of "$5")/Data/tmp/screenshots
	rm -rf "$raw/$1.xcresult" "$raw/$1.moving" "${raw:?}/$1" "$shutter"
	mkdir -p "$raw/$1"
	watches_windows "$shutter" "$raw/$1" &
	watcher=$!
	runs_tests "$4" env TEST_RUNNER_SCREENSHOT_SHUTTER="$shutter" TEST_RUNNER_SCREENSHOT_WINDOW="$2" \
		TEST_RUNNER_SCREENSHOT_LOOK="${6:-${TEST_RUNNER_SCREENSHOT_LOOK:-light}}" xcodebuild \
		test-without-building -scheme "$3" -project "$(value .project)" -destination 'platform=macOS' \
		-derivedDataPath $data -collect-test-diagnostics never -resultBundlePath "$raw/$1.xcresult" \
		>>"$raw/$1.log" 2>&1
	result=$?
	kill "$watcher" 2>/dev/null
	wait "$watcher" 2>/dev/null
	# The places a test saves beside its pictures come out of the container too.
	cp "$shutter"/*.json "$raw/$1" 2>/dev/null
	rm -rf "$shutter"
	return $result
}

# with_mac_lock <bundle> <command and its words>: runs a command while no other checkout tests that Mac app.
# The wait has a bound, and a Mac whose lockf takes no open file goes on without the lock.
with_mac_lock() {
	held=${SCREENSHOTS_MAC_LOCK:-/tmp/$1.requirements.lock}
	shift
	touch "$held" 2>/dev/null
	[ -r "$held" ] && command -v lockf >/dev/null || {
		"$@"
		return
	}
	waited=0
	locked=0
	exec 8<"$held"
	lockf -s -t "$lock_seconds" 8 || waited=$?
	if [ "$waited" = 75 ]; then
		echo "screenshots: another checkout still tests this Mac app, and holds $held" >&2
		locked=1
	else
		# What the command starts holds no part of the lock, so none of it can keep the lock.
		"$@" 8<&- || locked=$?
	fi
	exec 8<&-
	return "$locked"
}

# Builds the Mac app and shoots it.
shoot_mac() {
	xcodebuild build-for-testing -scheme "$3" -project "$(value .project)" -destination 'platform=macOS' \
		-derivedDataPath $data -quiet || return 1
	with_mac_lock "$5" tries_mac "$@"
}

# Shoots the Mac app in three tries at most. A Mac that allows no picture of a window refuses every try alike.
tries_mac() {
	for attempt in 1 2 3; do
		shot=0
		shoots_mac_once "$@" || shot=1
		if [ -e "$raw/$1.refused" ]; then
			echo "screenshots: this Mac refused a picture of the app's window; allow Screen Recording for the app that runs this" >&2
			return 1
		fi
		[ "$shot" = 1 ] || return 0
	done
	tail -n 20 "$raw/$1.log" >&2
	[ ! -e "$raw/$1.moving" ] || echo "screenshots: the app's window never held still for a picture" >&2
	return 1
}

# The Mac sizes go one at a time, since they share this Mac's screen.
shoot_macs() {
	while IFS="$(printf '\t')" read -r folder window scheme tests bundle look; do
		[ "$window" != "-" ] || window=
		# The list is one line of the file, where jq wrote each new line as \n.
		shoot_mac "$folder" "$window" "$scheme" "$(printf %b "$tests")" "$bundle" "$look" </dev/null || goes_on || return 1
	done <"$raw/macs.tsv"
}

# Runs the sizes on one queue, at most $jobs together, each on its own simulator.
# Each size starts as soon as another hands back its slot on the slots pipe.
shoot_sizes() {
	mkfifo "$raw/slots" || return 1
	exec 3<>"$raw/slots"
	slot=0
	while [ "$slot" -lt "$jobs" ]; do
		echo >&3
		slot=$((slot + 1))
	done
	running=
	while IFS="$(printf '\t')" read -r folder device window look; do
		[ "$window" != "-" ] || window=
		read -r _ <&3
		(
			shot=0
			shoot "$folder" "$device" "$window" "$look" || shot=1
			echo >&3
			exit "$shot"
		) &
		running="$running $!"
	done <"$raw/sizes.tsv"
	failed=0
	for pid in $running; do
		wait "$pid" || failed=1
	done
	return $failed
}

# builds_simulators <scheme> <tests> <build folder>: builds one target's tests for simulators, if it has any to run.
builds_simulators() {
	[ -n "$2" ] || return 0
	xcodebuild build-for-testing -scheme "$1" -project "$(value .project)" \
		-destination 'generic/platform=iOS Simulator' -derivedDataPath "$3" -quiet \
		ARCHS="$(uname -m)"
}

# Builds the app for simulators beside the first boots, then shoots every simulator size.
shoot_simulators() {
	# The first boots run beside the build, so a fresh build pays for them.
	makes_templates &
	templates=$!
	builds_simulators "$(value .scheme)" "$(value .test)" "$data" || {
		stop_tree "$templates"
		return 1
	}
	# A second target that does not build costs the first one no picture.
	builds_simulators "$second_scheme" "$second_tests" "$second_data" || {
		goes_on || {
			stop_tree "$templates"
			return 1
		}
		second_tests=
	}
	wait "$templates" || return 1
	shoot_sizes
}

capture() {
	set -e
	rm -rf "$raw"
	mkdir -p "$raw"
	# No raw picture is ever a file that git would add.
	echo '*' >"$raw/.gitignore"
	missed=0
	if [ "$bare" != true ]; then
		sh "$tools/screenshots-frames.sh" "$config" >"$raw/frames.tsv"
		jq '.sizes |= map(select(.store != false))' "$config" >"$raw/store.json"
		config=$raw/store.json
	fi
	sh "$tools/ci_post_clone.sh"
	jq -r '.sizes[] | select(.platform != "mac") | [.folder, .device, .window // "-", .look // ""] | @tsv' "$config" >"$raw/sizes.tsv"
	jq -r '. as $app | .sizes[] | select(.platform == "mac")
		| [.folder, .window // "-", .scheme // $app.scheme, .test // $app.test, .bundle // $app.bundle, .look // ""] | @tsv' \
		"$config" >"$raw/macs.tsv"
	if [ -s "$raw/sizes.tsv" ]; then
		shoot_simulators || goes_on
	fi
	shoot_macs
	[ "$missed" = 0 ]
	[ "$bare" = true ] || sh "$tools/screenshots-compose.sh" "$config" "$raw/frames.tsv" "$raw" "$(value .output)"
}

holds_lock
echo $$ >"$lock/pid"
delete_simulators '^screenshots-[0-9]+-'
booted=$(xcrun simctl list devices booted | grep -c '(Booted)')
if [ "$booted" != 0 ]; then
	rm -rf "$lock"
	skip "$booted simulators are booted"
fi

# The capture runs in a child, so this shell cleans up however it ended.
stop_tree() {
	for child in $(pgrep -P "$1"); do
		(stop_tree "$child")
	done
	kill "$1" 2>/dev/null
}
(capture) &
job=$!
trap 'stop_tree $job' INT TERM
wait $job
result=$?
delete_simulators "^$prefix-"
rm -rf "$lock"
exit $result
