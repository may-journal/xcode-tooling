# User Journey

## Legend

```mermaid
flowchart TB
    subgraph types["Node types"]
        persona((1 Persona)):::persona
        screen[2 Screen]:::screen
        action(3 Action):::action
        system[(4 System)]:::system
    end

    classDef persona fill:#eef2ff,stroke:#6366f1,color:#312e81,stroke-width:2px
    classDef screen fill:#f8fafc,stroke:#64748b,color:#1e293b,stroke-width:2px
    classDef action fill:#fff7ed,stroke:#f97316,color:#9a3412,stroke-width:2px
    classDef system fill:#ecfdf5,stroke:#10b981,color:#064e3b,stroke-width:2px

```

Numbers match the callout table. A "screen" is a pull request page or TestFlight, since the tooling has no GUI.

| #   | Description | Why |
| --- | --- | --- |
| 1   | Persona | The owner or an agent; both use pull requests. |
| 2   | Screen | What the person reads. |
| 3   | Action | A merge the person performs. |
| 4   | System | A step that runs by itself. |

## Journey

```mermaid
flowchart TB
    owner((1 Owner or agent)):::persona
    clone[(2 Post clone generates the project<br/>Req 0001)]:::system
    mismatch[(3 A download failing its checksum stops the run<br/>Req 0001)]:::system
    notes[4 TestFlight notes hold the merge's entry<br/>Req 0002]:::screen
    shots(5 Capture App Store screenshots on each app change and release<br/>Req 0003, 0004, 0005, 0006, 0007, 0008, 0017):::action

    owner --> clone
    clone --> mismatch
    clone --> notes
    owner --> shots
    install(6 Install the screenshot agent on a Mac<br/>Req 0009):::action
    owner --> install
    install --> shots
    frames[7 Store frames in the app's brand<br/>Req 0010, 0011, 0012, 0013, 0014]:::screen
    shots --> frames
    coverage(8 Print line coverage from one test run<br/>Req 0015):::action
    owner --> coverage
    icon(9 Build the app icon from its layers<br/>Req 0016):::action
    owner --> icon
    checks[(10 A commit runs the web checks<br/>Req 0019, 0020, 0021, 0022, 0023, 0024, 0025)]:::system
    owner --> checks
    journey(11 Build a map of the app's screens<br/>Req 0018, 0027, 0028, 0035, 0036, 0037, 0038):::action
    owner --> journey
    look(16 Check every screen of the map<br/>Req 0026, 0048):::action
    journey --> look
    capture(12 Take a picture of each moment the tests name<br/>Req 0029, 0030, 0031, 0032, 0033, 0034, 0039, 0047):::action
    owner --> capture
    listing(13 Send the App Store listing from the repo<br/>Req 0041):::action
    owner --> listing
    ship(14 Ship a release from its file on main<br/>Req 0042, 0044, 0045, 0046):::action
    owner --> ship
    tag[(15 Tag the commit once Apple releases it<br/>Req 0043)]:::system
    ship --> tag

    classDef persona fill:#eef2ff,stroke:#6366f1,color:#312e81,stroke-width:2px
    classDef screen fill:#f8fafc,stroke:#64748b,color:#1e293b,stroke-width:2px
    classDef action fill:#fff7ed,stroke:#f97316,color:#9a3412,stroke-width:2px
    classDef system fill:#ecfdf5,stroke:#10b981,color:#064e3b,stroke-width:2px
```

Numbers match the callout table. Components: [03-components.md](03-components.md).

| #   | Description | Type | Why |
| --- | --- | --- | --- |
| 1   | Owner or agent. | Persona | Same path for both. |
| 2   | The app's shim runs this release's post-clone script from the app's root. | System | One XcodeGen version, per [0001](../requirements/0001-post-clone.md). |
| 3   | A download that fails its SHA-256 exits 1, naming the checksum. | System | No unverified binary runs, per 0001.1. |
| 4   | After the archive, the What to Test notes. | Screen | Written per [0002](../requirements/0002-tester-notes.md). |
| 5   | The `screenshots` lane captures each frame the app's config names, from simulators and the Mac app's window. | Action | One tool for every app, per [0003](../requirements/0003-screenshots.md) and [0017](../requirements/0017-mac-size.md). |
| 6   | `screenshots-agent.sh` loads a launchd job that polls `main` for app changes. | Action | One command per Mac, per [0009](../requirements/0009-screenshot-agent.md). |
| 7   | Each frame puts the screen in a bezel under the headline, stacked, in a fill row or bled off the bottom. | Screen | One look per app, per [0011](../requirements/0011-frame-layout.md), [0012](../requirements/0012-fill-layout.md) and [0013](../requirements/0013-bleed-template.md). |
| 8   | `line-coverage.sh` prints the coverage table from a result bundle the app's tests wrote. | Action | One coverage report for every app, per [0015](../requirements/0015-line-coverage.md). |
| 9   | `icon.sh` rewrites the icon bundle's `icon.json` from its numbered layers. | Action | One icon script for every app, per [0016](../requirements/0016-icon-build.md). |
| 10  | A commit fails with each line of a web page or script that breaks a rule. | System | Nobody reviews what a check can find, per [0019](../requirements/0019-local-checks.md), [0020](../requirements/0020-html-reader.md), [0021](../requirements/0021-html-page.md), [0022](../requirements/0022-html-elements.md), [0023](../requirements/0023-css-structure.md), [0024](../requirements/0024-css-values.md) and [0025](../requirements/0025-script-languages.md). |
| 11  | `journey open` builds a map of every screen a test took a picture of, in the order of the app's journey diagram, and opens it in the browser. | Action | One map design for every app, per [0018](../requirements/0018-journey-map.md), [0027](../requirements/0027-journey-safety.md), [0028](../requirements/0028-journey-command.md), [0035](../requirements/0035-journey-sources.md), [0036](../requirements/0036-journey-pictures.md), [0037](../requirements/0037-journey-devices.md) and [0038](../requirements/0038-journey-links.md). |
| 12  | `capture all` runs the tests that name a moment on every device, `capture release` frames what a release shows, and `capture tag` takes a past release's pictures again. | Action | The pictures are a byproduct of the tests, per [0029](../requirements/0029-named-captures.md), [0030](../requirements/0030-release-captures.md), [0031](../requirements/0031-map-devices.md), [0032](../requirements/0032-capture-safety.md), [0033](../requirements/0033-capture-list.md), [0034](../requirements/0034-moment-tests.md), [0039](../requirements/0039-tag-captures.md) and [0047](../requirements/0047-second-target.md). |
| 13  | A store lane sends one part of the listing, such as the words, the pictures or the build. | Action | The repo states the listing, per [0041](../requirements/0041-store-lanes.md). |
| 14  | `ship` sends the words, the pictures and the build of a release file, then submits it. | Action | The file's approval is the go, per [0042](../requirements/0042-ship-lane.md), [0044](../requirements/0044-ship-reruns.md), [0045](../requirements/0045-release-builds.md) and [0046](../requirements/0046-website-words.md). |
| 15  | A push to `main` after Apple's release tags the commit and raises the app's version. | System | The website shows what is out, per [0043](../requirements/0043-release-tag.md). |
| 16  | `journey check` opens every screen of the map in a browser, at each window size. | Action | A reader never meets a broken map, per [0026](../requirements/0026-journey-access.md) and [0048](../requirements/0048-journey-top.md). |
