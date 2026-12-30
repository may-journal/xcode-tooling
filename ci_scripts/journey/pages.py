"""Writes an app's clickable journey as Markdown, one page for each screen, for a reader on GitHub.

journey.sh runs it from the app's root, and shared.py lists what the app's config holds. With a folder in
JOURNEY_CAPTURES, whose captures are named <device>/<frame>.png, it first saves each screen's picture as a
JPG beside the config. Without one it writes the pages again over the pictures already there.
"""

import glob
import html
import os
import re
import tempfile

from shared import journey, no_pictures, on_device, read, sips, size, stop, trail, tree, write


class Pages:
    """The pages of one journey, and the links between them."""

    def __init__(self, found):
        self.found, self.screens = found, found["screens"]
        self.folder = found.path("pages", "docs/journey")
        self.requirements = found.path("requirements", "docs/requirements")
        self.made = f"<!-- Written by journey.sh from {found.config}. Edit that file. -->"

    def link(self, path):
        """An address on a page, for a file in the app."""
        here, there = self.folder.split("/"), path.split("/")
        while here and there and here[0] == there[0]:
            here, there = here[1:], there[1:]
        return "/".join([".."] * len(here) + there)

    def requirement(self, number):
        """A link to a requirement such as 0101.2, by its ID and the name its doc gives it."""
        docs = sorted(glob.glob(f"{self.requirements}/{number[:4]}-*.md"))
        name = docs and re.search(rf"^{re.escape(number[5:])}\. (?!Removed)(.+)$", read(docs[0]), re.MULTILINE)
        if not name:
            stop(f"no requirement is numbered {number}")
        return f"[{number} {name[1]}]({self.link(docs[0])})"

    def picture(self, name, width, to=None):
        """A picture of a screen, which opens the screen `to`, or its own page."""
        source = self.found.picture(next(iter(self.found["devices"])), name)
        return self.image(f"{to or name}.md", source, width, self.screens[name]["title"])

    def image(self, link, source, width, alt):
        """A picture of that width, which opens `link`."""
        return f'<a href="{link}"><img src="{self.link(source)}" width="{width}" alt="{html.escape(alt)}"></a>'

    def elsewhere(self, name):
        """The same screen on every other device that has it. Each picture opens at its full size."""
        cells = []
        for device, about in list(self.found["devices"].items())[1:]:
            if name in on_device(self.found, device):
                source = self.found.picture(device, name)
                cells.append((about["title"], self.image(self.link(source), source, 220, about["title"])))
        return [f"## {self.found.labels['others']}", table(cells)] if cells else []

    def screen(self, name):
        """One screen: its picture opens the first way on, and every way on stands beside or below it."""
        screen, screens = self.screens[name], self.screens
        ways = [(says, self.picture(to, 150)) for to, says in screen["leads"].items()]
        rows = [table([(screen["title"], self.picture(name, 300, next(iter(screen["leads"])))), *ways[:3]])]
        if ways[3:]:
            rows.append(tables(ways[3:], 5))
        above = [f"[{screens[step]['title']}]({step}.md)" for step in trail(name, tree(screens)[1])[:-1]]
        crumbs = " › ".join([f"[{self.found['title']}](README.md)", *above, screen["title"]])
        says = f"{screen['says']} {self.requirement(screen['requirement'])}"
        return "\n\n".join([self.made, f"# {screen['title']}", crumbs, says, *rows, *self.elsewhere(name)]) + "\n"

    def first(self):
        """Every use case by its screens, then the use cases with no picture yet."""
        parts = [self.made, f"# {self.found['title']}", self.found["says"]]
        for part in self.found["parts"]:
            cells = [(self.screens[name]["title"], self.picture(name, 170)) for name in part["screens"]]
            parts += [f"## {part['title']}", part["says"], tables(cells, 5)]
        for layout in self.found["layouts"].values():
            parts += [f"## {layout['title']}", layout["says"]]
        missing = [f"- {self.requirement(screen['requirement'])}: {screen['says']}" for screen in self.found["missing"].values()]
        if missing:
            parts += [f"## {self.found.labels['missing']}", "\n".join(missing)]
        return "\n\n".join(parts) + "\n"


def table(cells):
    """A table of (words, picture) cells: the words lead each column, with the picture under them."""
    # An upright bar in the app's words would start a cell of its own.
    words, pictures = zip(*([part.replace("|", "\\|") for part in cell] for cell in cells))
    return "\n".join("| " + " | ".join(row) + " |" for row in (words, [":-:"] * len(cells), pictures))


def tables(cells, across):
    """Tables of a few cells each, so no page scrolls sideways."""
    return "\n\n".join(table(cells[i : i + across]) for i in range(0, len(cells), across))


def save_pictures(captures, found):
    """Each device's captures as JPGs, for the devices that have some, once every capture is there."""
    ready = []
    for device, about in found["devices"].items():
        if os.path.isdir(os.path.join(captures, device)):
            for name, screen in on_device(found, device).items():
                ready.append((os.path.join(captures, device, f"{screen['frame']}.png"), found.picture(device, name), about))
    if lost := [capture for capture, _, _ in ready if not os.path.exists(capture)]:
        stop(f"no capture at {', '.join(lost)}")
    for capture, out, about in ready:
        os.makedirs(os.path.dirname(out), exist_ok=True)
        save_picture(capture, out, about)


def save_picture(capture, out, about):
    """One capture as a JPG as wide as its device asks, after a cut to the window it was taken in."""
    with tempfile.TemporaryDirectory() as folder:
        if "crop" in about:
            width, height = about["crop"]
            cut = os.path.join(folder, "cut.png")
            # The window fills the top left corner. An offset of 0 0 means the middle to sips, so this is a pixel down.
            sips(capture, cut, "--cropToHeightWidth", height, width, "--cropOffset", 0, 1)
            capture = cut
        sips(capture, out, "-s", "format", "jpeg", "-s", "formatOptions", 70, "--resampleWidth", min(about["width"], size(capture)[0]))


def main():
    found = journey()
    pages = Pages(found)
    # Every page is ready, and every picture is there, before anything old goes.
    ready = {name: pages.screen(name) for name in found["screens"]} | {"README": pages.first()}
    if captures := os.environ.get("JOURNEY_CAPTURES"):
        save_pictures(captures, found)
    if lost := no_pictures(found):
        stop(f"no picture at {', '.join(lost)}")
    os.makedirs(pages.folder, exist_ok=True)
    for old in glob.glob(f"{pages.folder}/*.md"):
        if read(old).startswith(pages.made):
            os.remove(old)
    for name, words in ready.items():
        write(os.path.join(pages.folder, f"{name}.md"), words)
    print(f"journey: wrote {len(found['screens'])} pages in {pages.folder}")


main()
