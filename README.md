# xcode-tooling

Shared Xcode Cloud scripts and fastlane lanes for the may-journal Swift apps, released by tag. Each app follows the moving major tag `v1`, so it runs the newest 1.x release with no pull request.

## What it holds

| Path | Runs | Does |
| --- | --- | --- |
| `ci_scripts/ci_post_clone.sh` | After Xcode Cloud clones the app | Runs the app's `ci_scripts/app_post_clone.sh`, then generates the project with XcodeGen 2.46.0, checked by its SHA-256 |
| `ci_scripts/ci_post_xcodebuild.sh` | After each xcodebuild action | After an archive, writes the merge's changelog entry to `TestFlight/WhatToTest.en-US.txt` |
| `ci_scripts/screenshots.sh` | On a Mac, by `screenshots` lane | Captures each store frame at each size, and deletes every simulator it made |
| `ci_scripts/screenshots-frames.sh` | By `screenshots.sh` | Reads each frame's number, name and headline from the app's config, or from its requirement doc when the config has no `frames` |
| `ci_scripts/screenshots-compose.sh` | By `screenshots.sh` | Sets each headline above its screen at the exact store size, in the app's brand |
| `ci_scripts/screenshots-compose/` | By `screenshots-compose.sh` | The compose tool's Swift files, which that script joins and runs |
| `ci_scripts/screenshots-compose.swift` | By an app's own capture | The old name, which runs `screenshots-compose.sh` with the same arguments |
| `ci_scripts/screenshots-agent.sh` | On a Mac, from the app's main checkout | Installs a launchd agent that polls `main`; `SCREENSHOTS_REMOVE=1` takes it away |
| `ci_scripts/screenshots-watch.sh` | By that agent | Captures once per commit that changes the app, and refreshes one pull request when images change |
| `ci_scripts/screenshots-release.sh` | By `capture_for_release` | Captures from the release commit, and fails rather than let a release carry stale images |
| `fastlane/Fastfile` | On a Mac, through the app's lane file | The `status`, `cloud_status`, `cloud_build`, `archive`, `screenshots` and `capture_for_release` lanes. None uploads a build. |

Every script runs from the app's root.

## How an app uses a release

Xcode Cloud runs only scripts an app commits, so each app holds a small shim:

| App file | Holds |
| --- | --- |
| `ci_scripts/xcode-tooling.version` | One line: the major tag the app follows, such as `v1` |
| `ci_scripts/xcode-tooling.sh` | The shim. It clones that tag with `git clone --depth 1 --branch` and runs the hook script it is given. A missing tag fails the build, naming it. |
| `ci_scripts/ci_post_clone.sh`, `ci_scripts/ci_post_xcodebuild.sh` | Two-line hooks that run the shim with their own name |
| `fastlane/Fastfile` | `import_from_git` of this repo's `fastlane/Fastfile` at the same tag, then the app's own lanes |

Org tooling seeds these files in each app. Both the shim and the lane file clone afresh on each run, so a moved `v1` reaches the app on its next build. This repo is public because an Xcode Cloud script has no token to clone a private repo.

## App Store screenshots

An app runs `ci_scripts/xcode-tooling.sh screenshots.sh` or `fastlane ios screenshots`. Its config's `frames` list holds the scenes. A test per frame reaches the frame, leaves a `.wants` file named for the acceptance number in `SCREENSHOT_SHUTTER`, and waits for `.taken`. `SCREENSHOT_WINDOW`, such as `669x951`, asks for a window smaller than the simulator.

`fastlane/screenshots.json` names the rest:

| Key | Holds |
| --- | --- |
| `label` | The launchd label, also the name of the lock and the logs |
| `project`, `scheme`, `bundle`, `test` | What to build and which test suite to run |
| `grant` | Privacy services to allow, so no system prompt covers a frame |
| `frames`, `output`, `background` | The scenes, the image folder, and the color behind each headline; [the frames](#the-frames) lists each scene's parts |
| `requirement` | Optional. A doc of the scenes, read only when there is no `frames` key |
| `tokens` | A design tokens stylesheet, by path or https URL, that colors and type steps can name |
| `brand` | The app's look on each frame; [the brand](#the-brand) lists its parts |
| `jobs` | How many sizes run at once, a whole number from one, one by default |
| `watch` | Paths that count as an app change, beside the config and the requirement doc |
| `repo`, `branch`, `runsIssue`, `agent`, `trailer` | Where a watched capture publishes and notes each result |
| `sizes` | Each `folder`, simulator `device`, final `width` and `height`, and optional `window`, `capture`, `screen` and `datedStatusBar` |

A capture exits 75 while any simulator is booted, since one agent drives a simulator at a time. Sizes pick the newest runtime that supports their device. A size can shoot a window on a larger simulator: `capture` is that simulator's pixels, and `screen` is the corner the window fills. Two runs always differ by a few pixels, so a change under 0.02% of an image keeps the old file.

## The frames

`frames` is a list, one entry per store frame, in the order the store shows them:

```json
"frames": [
  {"number": 1, "name": "day-view", "headline": "Every photo has a story."},
  {"number": 2, "name": "editor", "headline": "Your words stay with the photo."}
]
```

`number` is a whole number from one, the acceptance number of the test that reaches the frame. `name` is lowercase words joined by dashes, and the file is `NN-name`. `headline` is one line with no tab and no comma, and two frames never share a number. `screenshots-frames.sh <config>` prints `number`, `NN-name` and headline, tab-separated, and exits 78 naming the config at a bad entry.

A config with no `frames` key still reads the requirement doc its `requirement` key names. One numbered requirement is one frame, whose step reads `WHEN I look at the <name>` and whose first quoted `THEN` is the headline. The doc is a fallback for an app that has not moved its frames; `frames` wins when both are set.

## The brand

A config with no `brand` keeps the plain frame: a white headline on the background color. The tool draws the name and each headline exactly as written, and adds no word or mark. A `brand` holds any of these parts:

| Key | Holds |
| --- | --- |
| `glow` | The color the background fades to at the bottom |
| `ink`, `quiet` | The color of the headline, white unless set, and of the name |
| `tile`, `bezel` | The tile behind the icon, and the device bezel around the screen |
| `icon`, `name` | The app icon, a PNG, an SVG or an Icon Composer `.icon`, and the app's name beside it |
| `headline`, `heading` | The type steps, from the tokens, that set the headline and the name |
| `fonts` | The font file for each weight a step names: a `path`, or an https `url` with its `sha256` |
| `design` | The system font's design, `monospaced`, `serif` or `rounded`, for a weight with no font file |
| `layout` | The layout of every size that names none, such as `"bleed"` |
| `keyword`, `keywords` | The color of each frame's keyword, and the words it marks, by frame name such as `"01-day-view"` |
| `caret` | The color of a block caret after each headline's last word |
| `slugline` | The words beside the icon on a bleed set's first frame, in place of the name |
| `rhythm` | Each frame's colors in turn, which repeat: `background`, `ink`, `quiet`, `keyword` and `caret` |

A color is `[red, green, blue]` from 0 to 1, `"#0A9CC4"`, a color set or a token. `{"colorset": "src/Assets.xcassets/AccentColor.colorset", "appearance": "dark"}` reads an asset catalog. `{"token": "paper", "appearance": "dark"}` reads `--paper` from the tokens, under `[data-theme='dark']`. A type step is a `.type-<step>` rule there, with its size, weight and tracking.

Every frame of one size shares one layout and margin, and each device starts at the same height. The headline takes two even lines at most, or one beside the lockup when a size sets `"layout": "fill"`. Icon Composer's `ictool`, inside Xcode, draws a `.icon`; `SCREENSHOTS_ICTOOL` names another copy. An app with its own capture, such as a Mac one, runs `screenshots-frames.sh fastlane/screenshots.json` and `screenshots-compose.sh` from the same release.

## The bleed layout

A `"bleed"` layout sets the headline at the top left, in up to three lines that end one gap above the device. Its device is 84% as wide as the frame and runs off the bottom edge. Only its first frame shows the lockup.

A search result shows a frame 120 px wide, and there the capitals must stay at least 2.5% of its height. A set whose type would fall under that fails by name.

## How the sizes run

It boots each device type once while it builds. The sizes then share one queue, each on its own clone, shutter and raw folder, and the next starts as a slot frees. `jobs` in the config, or `SCREENSHOTS_JOBS`, sets how many run together. One is the default, since two at once stall a phone keyboard.

A failed size fails the run after three tries. No simulator outlives a run, and a hung boot, clone or test times out. `SCREENSHOTS_CLONE_SECONDS` bounds one clone, 120 by default.

A capture that can't start names what is missing before it makes a simulator. It exits 69 without `jq`, 66 without the config, and 78 when the config isn't JSON or lacks a needed setting.

## When a capture runs

The agent polls `origin/main` every five minutes and exits at once unless a commit changed a watched path. It records the last captured commit, so each change is captured once and a skipped run retries on the next poll. A failed commit isn't retried until the next change or tooling release. A release lane calls `capture_for_release` first; a busy simulator or an unclean tree stops the release.

## Releases

Release Please keeps a release pull request open from the conventional commits on main. Merging it tags `vX.Y.Z`, and [release-please.yml](.github/workflows/release-please.yml) calls the [reusable release workflow](https://github.com/may-journal/fitness-runner/blob/main/.github/workflows/release-please-reusable.yml). Its `Move the major version tag` step points `vX` at the same commit, so `v1` always names the newest 1.x release. A `fix` makes a patch, a `feat` a minor release, and a breaking change a major one.

A major release makes a new tag such as `v2`, which no app follows until its version line names it. To undo a bad release, point `v1` back at the release before it. Each hook clones the tag on its own, so a release that lands mid-build can split one build across two releases.

A moved `v1` changes no app file, so the screenshot agent also records the commit the tag named at its last capture. A release that moves the tag is captured once on the next poll. A failed lookup captures nothing.

## Development

Run `go test -count=1 ./requirements`. Each test runs a script with `sh` from a temporary app's root, as the shim does. The [requirements](docs/requirements) say what each script promises, and the [architecture docs](docs/architecture) show how the parts fit.

Use the shared hooks with `git config --local core.hooksPath .fitness-hooks`; [fitness setup](.github/fitness-setup.md) installs them.

## License

[MIT](LICENSE)
