// The words the icon tool shows for -h, and above a wrong argument.

let usage = """
  usage: build_icon.sh [-h] [--sync BUNDLE.icon] [--layer FILE]
                       [--background SPEC] [--layer-fill COLOR] [--no-glass]
                       [--no-specular] [--translucency] [--platforms LIST]
                       [--no-validate]
                       [output]
  """

let help = #"""
  Build/sync an Apple Icon Composer (.icon / Liquid Glass) bundle from SVG/PNG layers.

  positional arguments:
    output              output bundle path for a fresh build, e.g. AppIcon.icon

  optional arguments:
    -h, --help          show this help message and exit
    --sync BUNDLE.icon  regenerate icon.json in place from the annotated SVGs
                        already in BUNDLE/Assets
    --layer FILE        SVG/PNG layer, bottom to top; repeat for multiple layers
    --background SPEC   auto:#hex | linear:#top,#bottom | solid:#hex (default
                        auto:#0A84FF; overrides an SVG directive)
    --layer-fill COLOR  tint all layers a solid color (e.g. white, #FFFFFF);
                        omit to keep SVG colors
    --no-glass          do not apply Liquid Glass to layers
    --no-specular       disable the group specular highlight
    --translucency      enable layer translucency (off by default)
    --platforms LIST    'shared' or comma list: ios,ipados,macos,watchos
                        (default shared)
    --no-validate       skip actool validation

  Build an Apple Icon Composer (.icon / Liquid Glass) bundle from SVG or PNG layers.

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
    build_icon.sh AppIcon.icon --layer mark.svg --background auto:#0A84FF --layer-fill white

    # Regenerate icon.json from the annotated SVG(s) already in the bundle:
    build_icon.sh --sync AppIcon.icon

  Requires macOS with Xcode 26+ for validation.
  """#
