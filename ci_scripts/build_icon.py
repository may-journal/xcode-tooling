#!/usr/bin/env python3
"""Build an Apple Icon Composer (.icon / Liquid Glass) bundle from SVG or PNG layers.

An app runs it through icon.sh as `ci_scripts/xcode-tooling.sh icon.sh <bundle>`, which
syncs that bundle from the app's root. It can also run on its own, as the examples show.

A .icon bundle is a folder: an `icon.json` manifest plus an `Assets/` directory holding
the layer images. This script assembles both, then by default validates the result with
Apple's `actool`, so a clean run means the bundle compiles.

Layers stack back to front by file number: 01-back.svg sits behind 02-front.svg. icon.json
lists the frontmost group and layer first, as Icon Composer writes it. A fresh build takes
--layer files back to front and numbers each copy (01-name.svg, 02-name.svg, ...).

Self-describing SVGs: an SVG layer can carry its own config in an XML comment, so the
artwork is the single source of truth and no flags are needed to reproduce it:

    <!-- icon-composer
         background: auto:#0A84FF
         layer-fill: white
         glass: true
         specular: true
         platforms: shared
         group: mark
    -->

Neighboring layers that name the same `group:` share one Icon Composer group, and each
change of name starts a new group, so a layer with no `group:` between two named ones
forms an unnamed group of its own. A group takes its name from the directive and its
specular setting from its own layers first, else from the first layer that sets one.

A bad layer fails the run naming its file: an SVG that does not parse as XML, or a
directive with a bad color, background, platform list, opacity or true/false value.

`--sync BUNDLE.icon` regenerates BUNDLE/icon.json in place from the annotated SVGs
already in BUNDLE/Assets. Nothing is copied, so the SVG and the manifest never diverge.
The background, platforms, and each layer's fill, glass and opacity that neither a
directive nor a flag sets are kept from the existing icon.json, so a PNG layer, which
can't carry a directive, keeps them. Settings this script does not write, such as a
shadow made in Icon Composer, are dropped, so set them by directive or flag instead.

Precedence: CLI flag > SVG directive > existing icon.json (on --sync) > built-in default.
The --no-glass, --no-specular and --translucency flags force their one direction; use
directives for the opposite.

Examples:
  # Build from an external SVG (flags or its embedded directives):
  build_icon.py AppIcon.icon --layer mark.svg --background auto:#0A84FF --layer-fill white

  # Regenerate icon.json from the annotated SVG(s) already in the bundle:
  build_icon.py --sync AppIcon.icon

Requires macOS with Xcode 26+ for validation. Python 3.8+, standard library only.
"""

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import xml.etree.ElementTree as ElementTree

DEFAULT_BACKGROUND = "auto:#0A84FF"
DIRECTIVE_RE = re.compile(r"<!--\s*icon-composer\b(.*?)-->", re.DOTALL | re.IGNORECASE)
TRUE_WORDS = ("true", "yes", "on", "1")
BOOLEAN_WORDS = TRUE_WORDS + ("false", "no", "off", "0")


def to_srgb(spec):
    """'#RRGGBB', '#RRGGBBAA', 'white', 'black' -> 'extended-srgb:r,g,b,a' (0..1)."""
    named = {"white": "ffffff", "black": "000000"}
    s = spec.strip().lstrip("#").lower()
    s = named.get(s, s)
    if len(s) == 6:
        s += "ff"
    if len(s) != 8 or not re.fullmatch(r"[0-9a-f]{8}", s):
        raise ValueError(f"bad color {spec!r} (use #RRGGBB, #RRGGBBAA, white, or black)")
    vals = [int(s[i : i + 2], 16) / 255 for i in (0, 2, 4, 6)]
    return "extended-srgb:%.5f,%.5f,%.5f,%.5f" % tuple(vals)


def parse_background(spec):
    """auto:#hex | linear:#top,#bottom | solid:#hex -> a Fill dict."""
    kind, _, rest = spec.partition(":")
    kind = kind.strip().lower()
    if kind == "auto":  # system derives the top stop + dark/tinted variants (adaptive)
        return {"automatic-gradient": to_srgb(rest)}
    if kind == "solid":
        return {"solid": to_srgb(rest)}
    if kind == "linear":  # exactly two color stops, top then bottom (angle defaults to -45deg)
        parts = [p for p in rest.split(",") if p.strip()]
        if len(parts) != 2:
            raise ValueError("linear background needs exactly two colors: linear:#top,#bottom")
        return {"linear-gradient": [to_srgb(parts[0]), to_srgb(parts[1])]}
    raise ValueError(f"unknown background kind {kind!r} (use auto:, linear:, or solid:)")


def parse_platforms(spec):
    """'shared' | comma list of ios,ipados,macos,watchos -> supported-platforms dict."""
    spec = spec.strip().lower()
    if spec == "shared":
        return {"squares": "shared"}
    square_map = {"ios": "iOS", "ipados": "iOS", "macos": "macOS", "tvos": "tvOS"}
    squares, circles = [], []
    for p in [x.strip() for x in spec.split(",") if x.strip()]:
        if p == "watchos":
            circles.append("watchOS")
        elif p in square_map:
            v = square_map[p]
            if v not in squares:
                squares.append(v)
        else:
            raise ValueError(f"unknown platform {p!r}")
    out = {}
    if squares:
        out["squares"] = squares
    if circles:
        out["circles"] = circles
    return out or {"squares": "shared"}


def slug(name):
    return re.sub(r"[^a-z0-9]+", "-", os.path.splitext(name)[0].lower()).strip("-") or "layer"


def as_bool(val, default):
    """Directive/CLI truthiness; returns `default` when val is None/empty."""
    if val is None or str(val).strip() == "":
        return default
    return str(val).strip().lower() in TRUE_WORDS


def parse_directives(path):
    """Merge every `<!-- icon-composer key: value ... -->` block in an SVG into one dict."""
    if not path.lower().endswith(".svg"):
        return {}
    try:
        text = open(path, encoding="utf-8", errors="replace").read()
    except OSError:
        return {}
    cfg = {}
    for m in DIRECTIVE_RE.finditer(text):  # merge all blocks; later keys win
        for line in m.group(1).splitlines():
            line = line.strip()
            if line and ":" in line:
                key, _, val = line.partition(":")
                cfg[key.strip().lower()] = val.strip()
    return cfg


def directive(directives, *keys):
    """First non-empty value for any of `keys`, scanning layers in order. None if unset."""
    for d in directives:
        for k in keys:
            v = d.get(k)
            if v not in (None, ""):
                return v
    return None


def check_layer(path, d):
    """Fail naming the layer's file when its SVG does not parse or a directive value is bad."""
    name = os.path.basename(path)
    if path.lower().endswith(".svg"):
        try:
            ElementTree.parse(path)
        except (ElementTree.ParseError, OSError) as e:
            raise SystemExit(f"icon: layer {name} is not valid SVG: {e}")
    try:
        if d.get("background"):
            parse_background(d["background"])
        if d.get("platforms"):
            parse_platforms(d["platforms"])
        for key in ("layer-fill", "fill"):
            if d.get(key) and d[key].strip().lower() != "none":
                to_srgb(d[key])
        if d.get("opacity") and not 0 <= float(d["opacity"]) <= 1:
            raise ValueError(f"opacity {d['opacity']!r} is not between 0 and 1")
        for key in ("glass", "specular", "translucency"):
            if d.get(key) and d[key].strip().lower() not in BOOLEAN_WORDS:
                raise ValueError(f"{key} {d[key]!r} is not true or false")
    except ValueError as e:
        raise SystemExit(f"icon: layer {name} has a bad directive: {e}")


def warn_svg_canvas(path):
    """Best-effort nudge: Icon Composer expects every layer on the same 1024x1024 canvas."""
    if not path.lower().endswith(".svg"):
        return
    try:
        head = open(path, encoding="utf-8", errors="replace").read(4000)
    except OSError:
        return
    m = re.search(r"viewBox\s*=\s*\"[\d.\-]+ [\d.\-]+ ([\d.]+) ([\d.]+)\"", head)
    if m and (abs(float(m.group(1)) - 1024) > 0.5 or abs(float(m.group(2)) - 1024) > 0.5):
        print(f"  note: {os.path.basename(path)} viewBox is {m.group(1)}x{m.group(2)}, "
              f"not 1024x1024: layers should share a 1024 canvas for alignment", file=sys.stderr)


def resolve_icon_config(args, directives, existing):
    """Icon-level fill/platforms/specular/translucency. CLI > directive > existing manifest > default."""
    existing_group = (existing.get("groups") or [{}])[0]

    bg = args.background or directive(directives, "background")
    fill = parse_background(bg) if bg else existing.get("fill") or parse_background(DEFAULT_BACKGROUND)

    plat = args.platforms or directive(directives, "platforms")
    platforms = parse_platforms(plat) if plat else existing.get("supported-platforms") or parse_platforms("shared")

    spec_dir = directive(directives, "specular")
    if spec_dir is not None:
        specular = as_bool(spec_dir, True)
    elif "specular" in existing_group:
        specular = bool(existing_group["specular"])
    else:
        specular = True
    specular = specular and not args.no_specular

    trans_dir = directive(directives, "translucency")
    if trans_dir is not None:
        translucency = as_bool(trans_dir, False)
    elif isinstance(existing_group.get("translucency"), dict):
        translucency = bool(existing_group["translucency"].get("enabled", False))
    else:
        translucency = False
    translucency = translucency or args.translucency
    return fill, platforms, specular, translucency


def resolve_layer_fill(args, d, existing_layer):
    """Per-layer fill JSON. CLI > directive > existing layer > keep the SVG's own colors."""
    spec = args.layer_fill if args.layer_fill is not None else (d.get("layer-fill") or d.get("fill"))
    if spec:
        return None if spec.strip().lower() == "none" else {"solid": to_srgb(spec)}
    return existing_layer.get("fill") if existing_layer else None


def resolve_layer_glass(args, d, existing_layer):
    """Per-layer glass flag. directive > existing layer > default on; --no-glass forces off."""
    g = d.get("glass")
    if g not in (None, ""):
        glass = as_bool(g, True)
    elif existing_layer and "glass" in existing_layer:
        glass = bool(existing_layer["glass"])
    else:
        glass = True
    return glass and not args.no_glass


def resolve_layer_opacity(d, existing_layer):
    """Per-layer opacity (0-1). directive > existing layer > omitted (fully opaque)."""
    o = d.get("opacity")
    if o not in (None, ""):
        return float(o)
    if existing_layer and "opacity" in existing_layer:
        return float(existing_layer["opacity"])
    return None


def group_layers(layers):
    """Split bottom-to-top layers into runs that share a `group:` directive, kept in order."""
    runs = []
    for spec in layers:
        name = spec["directive"].get("group") or None
        if runs and runs[-1]["name"] == name:
            runs[-1]["layers"].append(spec)
        else:
            runs.append({"name": name, "layers": [spec]})
    return runs


def make_icon(fill, platforms, specular, translucency_on, layers, no_specular=False):
    """Assemble the icon.json dict from resolved fragments and per-layer specs."""
    groups = []
    # icon.json lists the frontmost group and layer first, so write the bottom-to-top specs in reverse.
    for run in reversed(group_layers(layers)):
        out_layers = []
        for spec in reversed(run["layers"]):
            layer = {"image-name": spec["asset"], "name": spec["name"]}
            if spec.get("fill"):
                layer["fill"] = spec["fill"]
            layer["glass"] = bool(spec.get("glass", True))
            if spec.get("opacity") is not None:
                layer["opacity"] = spec["opacity"]
            out_layers.append(layer)
        group = {"layers": out_layers}
        if run["name"]:
            group["name"] = run["name"]
        own = directive([spec["directive"] for spec in run["layers"]], "specular")
        group["specular"] = specular if own is None else as_bool(own, True) and not no_specular
        if not translucency_on:  # guide: full-opacity glyphs; don't add translucency
            group["translucency"] = {"enabled": False, "value": 0.5}
        groups.append(group)
    return {"fill": fill, "groups": groups, "supported-platforms": platforms}


def write_icon_json(bundle, icon):
    with open(os.path.join(bundle, "icon.json"), "w") as fh:
        json.dump(icon, fh, indent=2)
        fh.write("\n")


def load_icon_json(bundle):
    path = os.path.join(bundle, "icon.json")
    if os.path.isfile(path):
        try:
            with open(path) as fh:
                icon = json.load(fh)
            if isinstance(icon, dict):
                return icon
        except (OSError, ValueError):
            pass
    return {}


def assemble(args, layers, existing):
    """Resolve icon-level + per-layer config (using `existing` as fallback) into icon.json."""
    existing_layers = {ly.get("image-name"): ly
                       for group in existing.get("groups") or [] for ly in group.get("layers", [])}
    directives = [ly["directive"] for ly in layers]
    for ly in layers:
        el = existing_layers.get(ly["asset"])
        ly["fill"] = resolve_layer_fill(args, ly["directive"], el)
        ly["glass"] = resolve_layer_glass(args, ly["directive"], el)
        ly["opacity"] = resolve_layer_opacity(ly["directive"], el)
    fill, platforms, specular, translucency = resolve_icon_config(args, directives, existing)
    return make_icon(fill, platforms, specular, translucency, layers, args.no_specular)


def build(args):
    """Assemble a fresh bundle from external --layer files (copying them into Assets)."""
    out = args.output
    if not out.endswith(".icon"):
        raise SystemExit("output bundle must end in .icon")
    assets = os.path.join(out, "Assets")

    layers = []
    for i, src in enumerate(args.layer, start=1):
        if not os.path.isfile(src):
            raise SystemExit(f"layer not found: {src}")
        ext = os.path.splitext(src)[1].lower()
        if ext not in (".svg", ".png"):
            raise SystemExit(f"layer must be .svg or .png: {src}")
        d = parse_directives(src)
        check_layer(src, d)
        warn_svg_canvas(src)
        base = re.sub(r"^\d{1,2}-", "", slug(os.path.basename(src)))  # avoid 01-01- double prefix
        name = f"{i:02d}-{base}"
        with open(src, "rb") as fh:  # read first: a source may sit in the Assets/ cleared below
            data = fh.read()
        layers.append({"asset": name + ext, "name": name, "directive": d, "data": data})

    os.makedirs(assets, exist_ok=True)
    for f in os.listdir(assets):  # clear stale assets so re-runs are deterministic
        path = os.path.join(assets, f)
        if os.path.isfile(path):
            os.remove(path)
    for ly in layers:  # image-name MUST include the extension
        with open(os.path.join(assets, ly["asset"]), "wb") as fh:
            fh.write(ly.pop("data"))

    write_icon_json(out, assemble(args, layers, existing={}))
    print(f"Wrote {out} ({len(layers)} layer(s))")
    return out


def file_number(name):
    """Sort key: the leading number, so 2-mid.svg sits behind 10-front.svg; unnumbered files go last."""
    m = re.match(r"\d+", name)
    return (int(m.group()) if m else float("inf"), name.lower())


def sync(args):
    """Regenerate BUNDLE/icon.json in place from the annotated SVGs already in BUNDLE/Assets."""
    bundle = args.sync
    if not bundle.endswith(".icon"):
        raise SystemExit("--sync target must be a .icon bundle")
    assets = os.path.join(bundle, "Assets")
    if not os.path.isdir(assets):
        raise SystemExit(f"no Assets/ directory in {bundle}")
    files = sorted((f for f in os.listdir(assets) if f.lower().endswith((".svg", ".png"))), key=file_number)
    if not files:
        raise SystemExit(f"no .svg/.png layers in {assets}")

    layers = []
    for f in files:  # numbered filenames set the stacking order, bottom to top
        path = os.path.join(assets, f)
        d = parse_directives(path)
        check_layer(path, d)
        warn_svg_canvas(path)
        layers.append({"asset": f, "name": os.path.splitext(f)[0], "directive": d})

    write_icon_json(bundle, assemble(args, layers, existing=load_icon_json(bundle)))
    print(f"Synced {bundle}/icon.json from {len(files)} layer(s)")
    return bundle


def validate(bundle):
    """Compile with actool; a clean compile proves the schema and asset refs are valid.

    Uses --platform macosx: unlike iphoneos it needs no simulator runtime, so it's
    reliable across machines and still renders the icon (catching malformed layers).
    """
    if shutil.which("xcrun") is None or subprocess.run(["xcrun", "--find", "actool"],
                                                       capture_output=True).returncode != 0:
        print("  skip validation: actool not found (build on macOS with Xcode 26+)", file=sys.stderr)
        return True
    name = os.path.splitext(os.path.basename(bundle))[0]
    tmp = tempfile.mkdtemp()
    plist = os.path.join(tmp, "partial.plist")
    # Pass an absolute path: actool's helper resolves relative paths against an
    # unpredictable working directory.
    cmd = ["xcrun", "actool", os.path.abspath(bundle), "--compile", tmp, "--app-icon", name,
           "--platform", "macosx", "--minimum-deployment-target", "26.0", "--target-device", "mac",
           "--output-partial-info-plist", plist,
           "--errors", "--warnings", "--notices", "--output-format", "human-readable-text"]
    res = subprocess.run(cmd, capture_output=True, text=True)
    ok = res.returncode == 0 and os.path.exists(plist)
    shutil.rmtree(tmp, ignore_errors=True)
    if ok:
        print("  actool validation passed")
        return True
    print("  actool validation FAILED:", file=sys.stderr)
    for line in (res.stdout + res.stderr).splitlines():
        ls = line.strip()
        if ls and not ls.startswith("/*") and "Icon export exited with status" not in ls:
            print("    " + ls, file=sys.stderr)
    return False


def main():
    ap = argparse.ArgumentParser(
        description="Build/sync an Apple Icon Composer (.icon / Liquid Glass) bundle from SVG/PNG layers.",
        formatter_class=argparse.RawDescriptionHelpFormatter, epilog=__doc__)
    ap.add_argument("output", nargs="?", help="output bundle path for a fresh build, e.g. AppIcon.icon")
    ap.add_argument("--sync", metavar="BUNDLE.icon",
                    help="regenerate icon.json in place from the annotated SVGs already in BUNDLE/Assets")
    ap.add_argument("--layer", action="append", default=[], metavar="FILE",
                    help="SVG/PNG layer, bottom to top; repeat for multiple layers")
    ap.add_argument("--background", default=None, metavar="SPEC",
                    help=f"auto:#hex | linear:#top,#bottom | solid:#hex (default {DEFAULT_BACKGROUND}; "
                         "overrides an SVG directive)")
    ap.add_argument("--layer-fill", default=None, metavar="COLOR",
                    help="tint all layers a solid color (e.g. white, #FFFFFF); omit to keep SVG colors")
    ap.add_argument("--no-glass", action="store_true", help="do not apply Liquid Glass to layers")
    ap.add_argument("--no-specular", action="store_true", help="disable the group specular highlight")
    ap.add_argument("--translucency", action="store_true", help="enable layer translucency (off by default)")
    ap.add_argument("--platforms", default=None, metavar="LIST",
                    help="'shared' or comma list: ios,ipados,macos,watchos (default shared)")
    ap.add_argument("--no-validate", action="store_true", help="skip actool validation")
    args = ap.parse_args()

    try:
        if args.sync:
            bundle = sync(args)
        elif args.output and args.layer:
            bundle = build(args)
        else:
            ap.error("provide OUTPUT.icon with at least one --layer, or use --sync BUNDLE.icon")
    except ValueError as e:
        ap.error(str(e))
    if not args.no_validate and not validate(bundle):
        sys.exit(1)


if __name__ == "__main__":
    main()
