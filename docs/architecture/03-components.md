# Components

```mermaid
C4Component
    title Cloud scripts and shared lanes

    Person(owner, "1 Owner")
    System_Ext(asc, "8 App Store Connect API", "REST")
    System_Ext(xcodegen, "7 XcodeGen 2.46.0", "Release zip")

    Container_Boundary(scripts, "2 Cloud scripts (ci_scripts)") {
        Component(clone, "3 Post clone", "sh", "ci_scripts/ci_post_clone.sh")
        Component(notes, "4 Tester notes", "sh", "ci_scripts/ci_post_xcodebuild.sh")
        Component(shots, "9 Screenshots", "sh, Swift", "ci_scripts/screenshots.sh ci_scripts/screenshots-frames.sh ci_scripts/screenshots-compose.sh ci_scripts/screenshots-compose.swift ci_scripts/screenshots-compose/main.swift ci_scripts/screenshots-compose/Config.swift ci_scripts/screenshots-compose/Brand.swift ci_scripts/screenshots-compose/Layout.swift ci_scripts/screenshots-agent.sh ci_scripts/screenshots-watch.sh ci_scripts/screenshots-release.sh")
        Component(coverage, "10 Line coverage", "sh", "ci_scripts/line-coverage.sh")
        Component(icon, "11 Icon build", "sh, Swift", "ci_scripts/icon.sh ci_scripts/build_icon.sh ci_scripts/build-icon/main.swift ci_scripts/build-icon/Usage.swift ci_scripts/build-icon/Arguments.swift ci_scripts/build-icon/Layers.swift ci_scripts/build-icon/Values.swift ci_scripts/build-icon/XML.swift ci_scripts/build-icon/Manifest.swift ci_scripts/build-icon/JSON.swift ci_scripts/build-icon/Compiler.swift ci_scripts/build-icon/Files.swift ci_scripts/build-icon/Text.swift")
        Component(journey, "14 Journey map", "Go, TypeScript", "cmd/journey internal/app internal/config internal/journey internal/picture internal/site")
        Component(capture, "15 Named captures", "Go", "ci_scripts/scripts.go cmd/capture internal/capture internal/release internal/swift")
    }

    Container_Boundary(lanes, "5 Shared lanes (fastlane)") {
        Component(fastfile, "6 Lanes", "fastlane", "fastlane/Fastfile fastlane/actions/store.rb fastlane/actions/store/connect.rb fastlane/actions/store/listing.rb fastlane/actions/store/status.rb fastlane/actions/store/upload.rb fastlane/actions/store/words.rb fastlane/actions/ship_release.rb fastlane/actions/ship/cloud.rb fastlane/actions/ship/listing.rb fastlane/actions/ship/release.rb fastlane/actions/ship/repo.rb fastlane/actions/ship/version.rb")
    }

    Container_Boundary(checks, "12 Repo checks (fitness)") {
        Component(rules, "13 Web checks", "Go", "fitness/*")
    }

    Rel(clone, xcodegen, "A")
    Rel(owner, fastfile, "B")
    Rel(fastfile, asc, "C")
    Rel(fastfile, clone, "D")
    Rel(fastfile, shots, "E")
    Rel(owner, coverage, "F")
    Rel(owner, icon, "G")
    Rel(owner, rules, "H")
    Rel(owner, journey, "I")
    Rel(owner, capture, "J")
    Rel(capture, shots, "K")
    Rel(capture, journey, "L")

    UpdateElementStyle(owner, $bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff")
    UpdateElementStyle(clone, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(notes, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(shots, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(coverage, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(icon, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(rules, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(journey, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(capture, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(fastfile, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(xcodegen, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
    UpdateElementStyle(asc, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
```

```mermaid
C4Component
    title Legend

    Person(human, "Person", "Owner who runs a lane")
    Container_Boundary(area, "Container boundary") {
        Component(part, "Component", "Tech", "One file of this repo")
    }
    System_Ext(remote, "External", "A download or API it calls")

    UpdateElementStyle(human, $bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff")
    UpdateElementStyle(part, $bgColor="#b45309", $borderColor="#92400e", $fontColor="#ffffff")
    UpdateElementStyle(remote, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
```

Numbers on nodes and letters on arrows match the callout table.

| #   | Description | Why |
| --- | --- | --- |
| 1   | Same actor as the other views. | Runs a lane on a Mac. |
| 2   | The cloud scripts, from `ci_scripts`. | Xcode Cloud runs them inside each app's build. |
| 3   | `ci_scripts/ci_post_clone.sh` runs the app's `app_post_clone.sh`, then generates the project when `project.yml` exists. | One XcodeGen version for every run, per [0001](../requirements/0001-post-clone.md). |
| 4   | `ci_scripts/ci_post_xcodebuild.sh` writes the merge's changelog entry after an archive. | Testers read what changed, per [0002](../requirements/0002-tester-notes.md). |
| 5   | The shared lanes, from `fastlane`. | Each app's fastlane imports them. |
| 6   | `fastlane/Fastfile` holds the shared lanes, `fastlane/actions/store` what the store lanes read and write, and `fastlane/actions/ship` the steps of a release. | The app's lane file imports them at the tag the app names, per [0041](../requirements/0041-store-lanes.md), [0042](../requirements/0042-ship-lane.md), [0043](../requirements/0043-release-tag.md) and [0044](../requirements/0044-ship-reruns.md). |
| 7   | The XcodeGen release zip on GitHub. | Checked by its SHA-256 before it runs. |
| 8   | The App Store Connect REST API. | Builds, groups and cloud runs live there. |
| 9   | `ci_scripts/screenshots.sh` and its frames, compose, agent, watch and release scripts capture store images. | One tool for every app, per [0003](../requirements/0003-screenshots.md) and [0010](../requirements/0010-branded-frames.md), [0011](../requirements/0011-frame-layout.md), [0012](../requirements/0012-fill-layout.md), [0013](../requirements/0013-bleed-template.md) and [0017](../requirements/0017-mac-size.md). |
| 10  | `ci_scripts/line-coverage.sh` merges the coverage scope's profiles from a result bundle and prints line coverage. | A sandboxed app's own profile is never read, per [0015](../requirements/0015-line-coverage.md). |
| 11  | `ci_scripts/icon.sh` runs `ci_scripts/build_icon.sh`, whose Swift files in `ci_scripts/build-icon` rewrite an Icon Composer bundle's `icon.json` from its layers. | One icon script for every app, per [0016](../requirements/0016-icon-build.md). |
| 12  | This repo's own checks, from `fitness`. | Fitness Runner builds them and runs them on each commit. |
| 13  | One folder for each check, and `fitness/internal` for what they share. | One rule for each check, per [0019](../requirements/0019-local-checks.md), [0020](../requirements/0020-html-reader.md), [0021](../requirements/0021-html-page.md), [0022](../requirements/0022-html-elements.md), [0023](../requirements/0023-css-structure.md), [0024](../requirements/0024-css-values.md) and [0025](../requirements/0025-script-languages.md). |
| 14  | `journey build` reads the app's docs and captures, keeps the changed pictures with a note of their links and writes the map, with the code in `internal`. With `-site`, the map tells nothing of a requirement with no picture. `journey open` shows it in the browser, and `journey check` opens every screen of it. | One map design for every app, per [0018](../requirements/0018-journey-map.md), [0026](../requirements/0026-journey-access.md), [0027](../requirements/0027-journey-safety.md), [0028](../requirements/0028-journey-command.md), [0035](../requirements/0035-journey-sources.md), [0036](../requirements/0036-journey-pictures.md) and [0038](../requirements/0038-journey-links.md). |
| 15  | `capture all` runs each requirement test that names a moment. `capture release` runs the ones a release file names, then frames the store's. `capture tag` runs a past release's tests in a checkout of its tag. | The test that proves a feature takes its picture, per [0029](../requirements/0029-named-captures.md), [0030](../requirements/0030-release-captures.md), [0031](../requirements/0031-map-devices.md), [0032](../requirements/0032-capture-safety.md), [0033](../requirements/0033-capture-list.md), [0034](../requirements/0034-moment-tests.md), [0039](../requirements/0039-tag-captures.md) and [0047](../requirements/0047-second-target.md). |
| A   | Downloads XcodeGen unless that version is installed. | A fresh cloud machine has none. |
| B   | Runs a lane through the app's lane file. | The app's Appfile and Gymfile name it. |
| C   | Reads, starts runs, sends the listing and submits a release with the team's key. | No lane uploads a build. |
| D   | `archive` runs the app's post-clone hook, which reaches this script. | Local and cloud projects match. |
| E   | `screenshots` runs the capture through the app's shim. | The tag the app names picks the script. |
| F   | Runs the script over a result bundle from the app's own test run. | The app keeps how it runs its tests. |
| G   | Runs `icon.sh` on the app's icon bundle through the app's shim. | The moved tag brings each fix to every app. |
| H   | `fitness` starts each program with the files that changed. | A mistake is named before review. |
| I   | Runs `journey` over the app's requirement docs and captures from the app's Makefile. | The app keeps only its pictures. |
| J   | Runs `capture` from the app's root. | The tests and the config are all it needs. |
| K   | Runs `screenshots.sh` over a config of its own, then `screenshots-compose.sh` for a release. | One script boots and shoots every simulator. |
| L   | Saves each framed picture with the map's `internal/picture`. | One way to save a JPG. |
