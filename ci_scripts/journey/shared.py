"""An app's journey as its config tells it, for each device and as a tree, which the pages and the map share.

The config is a JSON file beside the app's pictures. These keys are read:

app            the app's name, on the map's bar and in its page titles
title          what the journey is called, which leads every breadcrumb
says           one line under the title of the first page
paths          where the app keeps things, from its root: pages, requirements and site
devices        each device by name, with its title, its frame and the width its pictures are saved at
               a frame is phone, fold-closed, fold-open, tablet or window
               a device can name a layout, a crop of its captures, words it says in place of others, and
               screens it changes
layouts        what a kind of device shows differently: its title and says, the screens another stands in
               for, and the ones it changes
parts          the first page's parts, each with a title, what it says and its screens
map            the map's headline and says, its ink for a light and a dark screen, its parts with the
               first screen's branches, and outside, for what no screen leads to
labels         any of the words in LABELS that the app says its own way
screens        each screen by name, with its title, says, requirement, the frame number of its capture,
               and leads, which is what to tap for each next screen; branches picks the ones on the map
missing        a screen with no picture yet, and the screen it is from with what to tap, if any
"""

import json
import os
import re
import subprocess
import sys

# Each word a reader sees that is not about one app.
LABELS = {
    "back": "Back to the map",
    "choose": "Choose a screen to look closer.",
    "missing": "No picture yet",
    "next": "Where to next",
    "others": "On other devices",
    "requirement": "Requirement",
    "where": "Where this is",
}
FRAMES = ("phone", "fold-closed", "fold-open", "tablet", "window")
NEEDS = ("app", "title", "says", "paths", "devices", "parts", "map", "screens")


class Journey(dict):
    """The config, and the places it names."""

    def __init__(self, config):
        self.config = config
        if not os.path.exists(config):
            stop(f"no config at {config}; name it in JOURNEY_CONFIG", 66)
        try:
            told = json.loads(read(config))
        except json.JSONDecodeError as error:
            stop(f"{config} is not JSON: {error}", 78)
        if lacks := [key for key in NEEDS if key not in told]:
            stop(f"{config} lacks {', '.join(lacks)}", 78)
        super().__init__({"layouts": {}, "missing": {}, **told})
        for name, about in self["devices"].items():
            if about.get("frame") not in FRAMES:
                stop(f"{name} needs a frame: {', '.join(FRAMES)}", 78)
        self.pictures = os.path.dirname(config)
        self.labels = {**LABELS, **self.get("labels", {})}

    def path(self, name, usual):
        """A place in the app, from its root."""
        return self["paths"].get(name, usual)

    def layout(self, device):
        """What a device's layout changes, or nothing."""
        return self["layouts"].get(self["devices"][device].get("layout"), {})

    def picture(self, device, name):
        """A screen's JPG. The first device's are beside the config, and each other one has a folder."""
        first = device == next(iter(self["devices"]))
        return os.path.join(self.pictures, "" if first else device, f"{name}.jpg")


def read(path):
    """The text of a file."""
    with open(path, encoding="utf-8") as file:
        return file.read()


def write(path, words):
    """Puts the text in a file."""
    with open(path, "w", encoding="utf-8") as file:
        file.write(words)


def stop(says, code=1):
    """Ends the run with what is wrong."""
    print(f"journey: {says}", file=sys.stderr)
    sys.exit(code)


def journey():
    """The app's journey, from the config JOURNEY_CONFIG names. A way to nowhere ends the run."""
    found = Journey(os.environ.get("JOURNEY_CONFIG") or "marketing/journey/journey.json")
    check(found)
    return found


def lacking(found):
    """What each screen, missing screen and way on the map does not say, or names wrongly."""
    screens, says = found["screens"], []
    for name, screen in screens.items():
        says += [f"{name} lacks {key}" for key in ("title", "says", "requirement", "leads") if key not in screen]
    for name, screen in found["missing"].items():
        says += [f"{name} lacks {key}" for key in ("title", "says", "requirement") if key not in screen]
        if "from" in screen and "tap" not in screen:
            says.append(f"{name} is from {screen['from']}, but lacks tap")
    if says:
        return says
    for device in found["devices"]:
        there = on_device(found, device)
        for name, screen in there.items():
            lost = [to for to in screen.get("branches", []) if to not in screen["leads"]]
            says += [f"{name} branches to {to} on {device}, but does not lead there" for to in lost]
    return says


def check(found):
    """Ends the run on a way to nowhere on any device, or on a screen that no way or no part reaches."""
    screens = found["screens"]
    if lacks := lacking(found):
        stop("; ".join(lacks), 78)
    led_to = {to for screen in screens.values() for to in screen["leads"]}
    shown = {name for part in found["parts"] for name in part["screens"]}
    first = next(iter(screens))
    problems = [f"a screen leads to {name}, which does not exist" for name in sorted(led_to - screens.keys())]
    problems += [f"a part shows {name}, which does not exist" for name in sorted(shown - screens.keys())]
    problems += [f"nothing leads to {name}" for name in sorted(screens.keys() - led_to - {first})]
    problems += [f"{name} is on no part of the first page" for name in sorted(screens.keys() - shown)]
    problems += [f"{name} leads nowhere" for name, screen in screens.items() if not screen["leads"]]
    for name, missing in found["missing"].items():
        if missing.get("from", first) not in screens:
            problems.append(f"{name} is from {missing['from']}, which does not exist")
    for device in found["devices"]:
        there = on_device(found, device)
        lost = sorted({to for screen in there.values() for to in screen["leads"]} - there.keys())
        problems += [f"a screen on {device} leads to {name}, which is not there" for name in lost]
    if problems:
        stop("; ".join(problems))
    # Every way now ends at a screen, so the tree can say which one no branch reaches.
    for device in found["devices"]:
        tree(on_device(found, device))


def on_device(found, device):
    """The screens of one device.

    A device names its layout, and a layout holds only what differs from the first device: the screens
    it has no use for, each with the one that stands in for it, and the words it changes. A device can
    change screens of its own after that, and name words it says in place of others.
    """
    layout = found.layout(device)
    instead = layout.get("instead", {})
    screens = {}
    for name, screen in found["screens"].items():
        if name in instead:
            continue
        leads = {}
        for to, says in screen["leads"].items():
            stands_in = instead.get(to, to)
            if stands_in != name:
                leads[stands_in] = leads.get(stands_in, says)
        screens[name] = screen | {"leads": leads}
        if "branches" in screen:
            ways = [instead.get(to, to) for to in screen["branches"]]
            screens[name]["branches"] = [to for place, to in enumerate(ways) if to != name and to not in ways[:place]]
        screens[name] = changed(screens[name], layout.get("screens", {}).get(name, {}))
        screens[name] = own(screens[name], name, found["devices"][device])
    return screens


def changed(screen, change):
    """A screen with what a layout or a device changes in it. New ways on join the ones it has."""
    return screen | change | {"leads": screen["leads"] | change.get("leads", {})}


def own(screen, name, about):
    """A screen with the device's own changes, in the device's own words, such as click for tap."""
    screen = changed(screen, about.get("screens", {}).get(name, {}))
    said = {key: spoken(screen[key], about) for key in ("says", "tap") if key in screen}
    return screen | said | {"leads": {to: spoken(says, about) for to, says in screen["leads"].items()}}


def spoken(text, about):
    """The text with each word the device says in place of another."""
    words = about.get("words", {})
    return re.sub(r"\w+", lambda word: words.get(word[0], word[0]), text)


def with_missing(found, device):
    """The device's screens and the ones with no picture yet, then the names no screen leads to."""
    instead = found.layout(device).get("instead", {})
    screens, outside = on_device(found, device), []
    for name, blank in found["missing"].items():
        missing = screens[name] = own(blank | {"leads": {}, "missing": True}, name, found["devices"][device])
        if "from" not in missing:
            outside.append(name)
            continue
        above = screens[instead.get(missing["from"], missing["from"])]
        above["leads"] = above["leads"] | {name: missing["tap"]}
        if "branches" in above:
            above["branches"] = [*above["branches"], name]
    return screens, outside


def tree(screens, outside=()):
    """Each screen's children: a way on that no shorter path reached first."""
    first = next(iter(screens))
    children, seen, line = {name: [] for name in screens if name not in outside}, {first}, [first]
    # The line grows as it is walked, so the nearest screens come first.
    for name in line:
        for to in screens[name].get("branches", screens[name]["leads"]):
            if to not in seen:
                seen.add(to)
                children[name].append(to)
                line.append(to)
    if lost := children.keys() - seen:
        stop(f"no branch reaches {', '.join(sorted(lost))}")
    return first, children


def trail(name, children):
    """The screens from the first one down to `name`, for its breadcrumb."""
    parents = {child: parent for parent, below in children.items() for child in below}
    way = [name]
    while way[0] in parents:
        way.insert(0, parents[way[0]])
    return way


def no_pictures(found):
    """The pictures the config asks for that are not there."""
    return [path for device in found["devices"] for name in on_device(found, device) if not os.path.exists(path := found.picture(device, name))]


def size(path):
    """A picture's width and height. Every Mac has sips."""
    if not os.path.exists(path):
        stop(f"no picture at {path}")
    told = subprocess.run(["sips", "-g", "pixelWidth", "-g", "pixelHeight", path], check=True, capture_output=True, text=True)
    return tuple(int(found[1]) for found in re.finditer(r"pixel\w+: (\d+)", told.stdout))


def sips(source, out, *options):
    """Runs sips on one picture."""
    command = ["sips", *map(str, options), source, "--out", out]
    subprocess.run(command, check=True, stdout=subprocess.DEVNULL)
