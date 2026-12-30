"""Builds an app's map of its screens, as a folder of static files any site can serve from any path.

journey.sh runs it from the app's root, and shared.py lists what the app's config holds. Each picture is
there twice: small for the map, and as it was saved for the page of one screen. With a file named in
JOURNEY_PAGE it also writes the whole map as that one page, its pictures lighter, to attach to a pull request.
"""

import base64
import html
import json
import os
import re
import shutil
import tempfile

from shared import journey, on_device, read, sips, size, spoken, stop, tree, with_missing, write

PAGE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "page")
# How wide a picture is for each kind of frame: twice its width on the map, then in the one page.
WIDTHS = {"phone": (420, 640), "fold-closed": (460, 640), "fold-open": (640, 900), "tablet": (480, 900), "window": (720, 900)}


def save(path, out, device, name, width):
    """A screen's picture as it is, and a small one in its own proportions."""
    large, small = places(out, device, name)
    for place in (large, small):
        os.makedirs(os.path.dirname(place), exist_ok=True)
    shrink(path, small, width, 82)
    shutil.copyfile(path, large)
    return {large, small}


def shrink(path, out, width, quality):
    """A JPG of that quality, and no wider than that or than it was."""
    sips(path, out, "-s", "formatOptions", quality, "--resampleWidth", min(width, size(path)[0]))


def sections(found, device, branches):
    """The first screen's branches in the map's parts. A branch no part names joins the last one."""
    parts = found["map"]["parts"]
    named = {name for part in parts for name in part["branches"]}
    made, wide = [], found.layout(device).get("says")
    for part in parts:
        there = [name for name in branches if name in part["branches"]]
        if part is parts[-1]:
            there += [name for name in branches if name not in named]
        # A device can lack every screen of a part, and an empty part has nowhere for its line to go.
        if there:
            says = part["says"] if made or not wide else wide
            made.append({"title": part["title"], "says": spoken(says, found["devices"][device]), "branches": there})
    return made


def variant(found, device, out):
    """One device: its tree, its words and its pictures, and every picture it saved."""
    about = found["devices"][device]
    screens, outside = with_missing(found, device)
    first, children = tree(screens, outside)
    usual, saved, nodes = size(found.picture(device, first)), set(), {}
    for name, screen in screens.items():
        node = nodes[name] = {key: screen[key] for key in ("title", "says", "requirement")}
        node |= {"ways": list(screen["leads"].items()), "children": children.get(name, []), "picture": "missing" not in screen}
        if node["picture"]:
            path = found.picture(device, name)
            saved |= save(path, out, device, name, WIDTHS[about["frame"]][0])
            # A window of its own size, such as one of settings, keeps it.
            if size(path) != usual:
                node["size"] = size(path)
    made = {
        "title": about["title"],
        "frame": about["frame"],
        "size": usual,
        "says": spoken(found["map"]["says"], about),
        "first": first,
        "nodes": nodes,
        "labels": {key: spoken(words, about) for key, words in found.labels.items()},
        "elsewhere": {key: spoken(words, about) for key, words in found["map"].get("outside", {"title": found.labels["missing"], "says": ""}).items()},
        "sections": sections(found, device, children[first]),
        "outside": outside,
        "instead": found.layout(device).get("instead", {}),
    }
    return made, saved


def places(out, device, name):
    """Where a screen's large and small pictures go."""
    return [os.path.join(out, "img", device, scale, f"{name}.jpg") for scale in ("large", "small")]


def kept(out, head):
    """Every picture an earlier run saved in the folder. A file there that no run of this script made ends this one."""
    data = os.path.join(out, "data.js")
    if os.path.exists(data) and read(data).startswith(head):
        (before,) = json.loads(read(data)[len(head) :].replace("const MAPS = ", "", 1).strip().strip(";"))
        named = [(device, name) for device, made in before["variants"].items() for name, node in made["nodes"].items() if node["picture"]]
        return {place for device, name in named for place in places(out, device, name)}
    for name in ("index.html", "journey.css", "journey.js", "data.js"):
        if os.path.exists(os.path.join(out, name)):
            stop(f"{out} already has its own {name}; name an empty folder")
    return set()


def light_pictures(found, variants):
    """One light copy of each picture, by its device and screen, as an address that holds it."""
    inside = {}
    with tempfile.TemporaryDirectory() as folder:
        copy = os.path.join(folder, "light.jpg")
        for device, made in variants.items():
            for name in (name for name, node in made["nodes"].items() if node["picture"]):
                shrink(found.picture(device, name), copy, WIDTHS[made["frame"]][1], 40)
                with open(copy, "rb") as file:
                    inside[f"{device}/{name}"] = "data:image/jpeg;base64," + base64.b64encode(file.read()).decode()
    return inside


def one_page(found, variants, folder, page):
    """The built map as a single file, which holds its style, its code and its pictures."""
    style, data, code = (read(os.path.join(folder, name)) for name in ("journey.css", "data.js", "journey.js"))
    pictures = f"const INSIDE = {json.dumps(light_pictures(found, variants))};"
    whole = read(os.path.join(folder, "index.html"))
    for tag, words in (
        ('<link rel="stylesheet" href="journey.css" />', f"<style>{style}</style>"),
        ('<script src="data.js"></script>', f"<script>{pictures}</script>\n<script>{data}</script>"),
        ('<script src="journey.js"></script>', f"<script>{code}</script>"),
    ):
        if tag not in whole:
            stop(f"the page no longer has {tag}")
        whole = whole.replace(tag, words)
    os.makedirs(os.path.dirname(page) or ".", exist_ok=True)
    write(page, whole)


def save_page(found, out):
    """The page, its style and its code, with the app's name, words and ink in them."""
    # The headline's own full stop has no place in a window's title.
    title = re.sub(r"\.$", "", found["map"]["headline"])
    words = {"app": found["app"], "title": title, "says": found["map"]["says"]}
    whole = read(os.path.join(PAGE, "index.html"))
    write(os.path.join(out, "index.html"), re.sub(r"\{\{(\w+)\}\}", lambda word: html.escape(words[word[1]]), whole))
    style = read(os.path.join(PAGE, "journey.css"))
    if ink := found["map"].get("ink"):
        style += f":root {{ --ink: {ink['light']}; }}\n@media (prefers-color-scheme: dark) {{ :root {{ --ink: {ink['dark']}; }} }}\n"
    write(os.path.join(out, "journey.css"), style)
    shutil.copyfile(os.path.join(PAGE, "journey.js"), os.path.join(out, "journey.js"))


def main():
    found = journey()
    out = os.environ.get("JOURNEY_SITE") or found.path("site", ".build/journey")
    data, head = os.path.join(out, "data.js"), f"// Written by journey.sh from {found.config}. Edit that file."
    before = kept(out, head)
    # A site's own picture may stand where one of these would go.
    asked = {place for device in found["devices"] for name in on_device(found, device) for place in places(out, device, name)}
    if own := sorted(place for place in asked - before if os.path.exists(place)):
        stop(f"{out} already has its own {', '.join(own)}; name an empty folder")
    os.makedirs(out, exist_ok=True)
    variants, saved = {}, set()
    for device in found["devices"]:
        variants[device], pictures = variant(found, device, out)
        saved |= pictures
    # A screen that has left the journey takes its pictures with it.
    for old in before - saved:
        if os.path.exists(old):
            os.remove(old)
    save_page(found, out)
    whole = {
        "app": found["app"],
        "title": found["title"],
        "headline": found["map"]["headline"],
        "variants": variants,
    }
    # A closing tag in the app's words must not end the script they are in.
    told = json.dumps([whole], indent=1).replace("</", "<\\/")
    write(data, f"{head}\nconst MAPS = {told};\n")
    if page := os.environ.get("JOURNEY_PAGE"):
        one_page(found, variants, out, page)
    print(f"journey: wrote {len(saved) // 2} screens on {len(variants)} devices in {out}")


main()
