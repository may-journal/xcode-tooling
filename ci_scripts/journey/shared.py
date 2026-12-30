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

import glob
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
# What each kind of thing in the config must hold, and as what.
KINDS = {str: "text", int: "a whole number", dict: "an object", list: "a list"}
CONFIG = {"app": str, "title": str, "says": str, "paths": dict, "devices": dict, "parts": list, "map": dict, "screens": dict}
WORDS = {"title": str, "says": str}
DEVICE = {"title": str, "frame": str, "width": int}
SCREEN = {**WORDS, "requirement": str, "leads": dict}
MAP = {"headline": str, "says": str, "parts": list}


class Journey(dict):
    """The config, the places it names, and every fault in it."""

    def __init__(self, config):
        self.config, self.faults = config, []
        if not os.path.exists(config):
            stop(f"no config at {config}; name it in JOURNEY_CONFIG", 66)
        try:
            told = self.filled("the config", json.loads(read(config)), CONFIG)
        except json.JSONDecodeError as error:
            stop(f"{config} is not JSON: {error}", 78)
        told = {"layouts": {}, "missing": {}, "labels": {}, **told}
        told["devices"] = {name: self.filled(name, about, DEVICE) for name, about in told["devices"].items()}
        told["layouts"] = {name: self.filled(name, about, WORDS) for name, about in told["layouts"].items()}
        told["screens"] = {name: self.filled(name, about, SCREEN) for name, about in told["screens"].items()}
        told["missing"] = {name: self.filled(name, about, {**WORDS, "requirement": str}) for name, about in told["missing"].items()}
        told["parts"] = self.filled_parts("part", told["parts"], "screens")
        shown = told["map"] = self.filled("map", told["map"], MAP)
        shown["parts"] = self.filled_parts("map part", shown["parts"], "branches")
        for key, kinds in (("ink", {"light": str, "dark": str}), ("outside", WORDS)):
            if key in shown:
                shown[key] = self.filled(key, shown[key], kinds)
        super().__init__(told)
        self.pictures = os.path.dirname(config)
        self.labels = {**LABELS, **self["labels"]}

    def filled(self, name, about, kinds):
        """One thing in the config, with a blank for each key it lacks, so the rest can still be read."""
        if not isinstance(about, dict):
            self.faults.append(f"{name} is not an object")
            return {key: kind() for key, kind in kinds.items()}
        blanks = {key: kind for key, kind in kinds.items() if not isinstance(about.get(key), kind)}
        for key, kind in blanks.items():
            self.faults.append(f"{name} has a {key} that is not {KINDS[kind]}" if key in about else f"{name} lacks {key}")
        return {**about, **{key: kind() for key, kind in blanks.items()}}

    def filled_parts(self, name, parts, holds):
        """Each part of the first page or of the map, by its place."""
        return [self.filled(f"{name} {place}", part, {**WORDS, holds: list}) for place, part in enumerate(parts, 1)]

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

    def requirement(self, number):
        """The doc and the name of a requirement such as 0101.2, or nothing when no doc numbers it."""
        docs = sorted(glob.glob(f"{self.path('requirements', 'docs/requirements')}/{number[:4]}-*.md"))
        name = docs and re.search(rf"^{re.escape(number[5:])}\. (?!Removed)(.+)$", read(docs[0]), re.MULTILINE)
        return (docs[0], name[1]) if name else None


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
    """The app's journey, from the config JOURNEY_CONFIG names. Any fault in it ends the run, after all are named."""
    found = Journey(os.environ.get("JOURNEY_CONFIG") or "marketing/journey/journey.json")
    faults = found.faults + empty(found)
    # With no screen or no device there is nothing more to read.
    if found["screens"] and found["devices"]:
        faults += lost_ways(found) + lost_names(found)
        for device in found["devices"]:
            faults += lost_on(found, device)
    if faults:
        # A fault every device shares is said once.
        stop("\n  ".join([f"{found.config} needs these fixes", *(says for place, says in enumerate(faults) if says not in faults[:place])]), 78)
    return found


def empty(found):
    """The lists that must hold something, and hold nothing."""
    held = {"screens": found["screens"], "devices": found["devices"], "parts": found["parts"], "map parts": found["map"]["parts"]}
    return [f"the config has no {name}" for name, about in held.items() if not about]


def lost_ways(found):
    """Each way, part or missing screen that names no screen, and each screen that no way or no part reaches."""
    screens = found["screens"]
    led_to = {to for screen in screens.values() for to in screen["leads"]}
    shown = {name for part in found["parts"] for name in part["screens"]}
    faults = [f"a screen leads to {name}, which does not exist" for name in sorted(led_to - screens.keys())]
    faults += [f"a part shows {name}, which does not exist" for name in sorted(shown - screens.keys())]
    faults += [f"nothing leads to {name}" for name in sorted(screens.keys() - led_to - {next(iter(screens))})]
    faults += [f"{name} is on no part of the first page" for name in sorted(screens.keys() - shown)]
    faults += [f"{name} leads nowhere" for name, screen in screens.items() if not screen["leads"]]
    for name, missing in found["missing"].items():
        if "from" in missing and missing["from"] not in screens:
            faults.append(f"{name} is from {missing['from']}, which does not exist")
        if "from" in missing and "tap" not in missing:
            faults.append(f"{name} is from {missing['from']}, but lacks tap")
    return faults


def lost_names(found):
    """Each frame, layout, stand in, branch and requirement that the config names, and that is not there."""
    screens, faults = found["screens"], []
    for name, about in found["devices"].items():
        if about["frame"] and about["frame"] not in FRAMES:
            faults.append(f"{name} has the frame {about['frame']}, which is none of {', '.join(FRAMES)}")
        if "layout" in about and about["layout"] not in found["layouts"]:
            faults.append(f"{name} has the layout {about['layout']}, which does not exist")
    for name, about in found["layouts"].items():
        for pair in about.get("instead", {}).items():
            faults += [f"{name} puts {one} for another, but it does not exist" for one in pair if one not in screens]
    for part in found["map"]["parts"]:
        faults += [f"the map part {part['title']} has {name}, which does not exist" for name in part["branches"] if name not in {**screens, **found["missing"]}]
    told = [*screens.values(), *found["missing"].values()]
    told += [screen for device in found["devices"] for screen in on_device(found, device).values()]
    numbers = {screen["requirement"] for screen in told if screen["requirement"]}
    return faults + [f"no requirement is numbered {number}" for number in sorted(numbers) if not found.requirement(number)]


def lost_on(found, device):
    """Each way and branch that one device's screens name, and that is not there, and each screen it can't reach."""
    there, faults = on_device(found, device), []
    if not there:
        return [f"{device} has no screens"]
    for name, screen in there.items():
        gone = [to for to in screen["leads"] if to not in there and to in found["screens"]]
        faults += [f"{name} leads to {to} on {device}, which is not there" for to in gone]
        faults += [f"{name} branches to {to} on {device}, but does not lead there" for to in screen.get("branches", []) if to not in screen["leads"]]
    first, children = tree(there)
    reached = {first, *(to for below in children.values() for to in below)}
    return faults + [f"no branch reaches {name} on {device}" for name in there if name not in reached]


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
            if to not in seen and to in screens:
                seen.add(to)
                children[name].append(to)
                line.append(to)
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
